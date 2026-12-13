package mirror

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Source         Source
	Latency        time.Duration
	BytesPerSecond float64
	Size           int64
	Error          string
}

func (r Result) score() float64 {
	size := r.Size
	if size <= 0 {
		size = 32 << 20
	}
	if r.BytesPerSecond <= 0 {
		return 1e30
	}
	return r.Latency.Seconds() + float64(size)/r.BytesPerSecond
}

func Rank(results []Result) []Result {
	var out []Result
	for _, r := range results {
		if r.Error == "" && r.BytesPerSecond > 0 {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score() < out[j].score() })
	return out
}

type Progress struct {
	Phase, Source, Message string
	Attempt                int
	Done, Total            int64
}

type Downloader struct {
	Client       *http.Client
	ProbeTimeout time.Duration
	ProbeBytes   int64
	MaxBytes     int64
}

func New(client *http.Client) *Downloader {
	if client == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 20 * time.Second
		transport.TLSHandshakeTimeout = 10 * time.Second
		client = &http.Client{Transport: transport}
	}
	return &Downloader{Client: client, ProbeTimeout: 5 * time.Second, ProbeBytes: 256 << 10, MaxBytes: 8 << 30}
}

func request(ctx context.Context, client *http.Client, source Source, sample int64) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LiteWSL/0.2.2")
	req.Header.Set("Accept-Encoding", "identity")
	if sample > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", sample-1))
	}
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			return nil, ue.Err // keep the cause without leaking query credentials
		}
		return nil, err
	}
	if resp.StatusCode != http.StatusOK && !(sample > 0 && resp.StatusCode == http.StatusPartialContent) {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		resp.Body.Close()
		return nil, errors.New("HTML page returned instead of a rootfs image")
	}
	return resp, nil
}

func (d *Downloader) Probe(ctx context.Context, sources []Source, report func(Result)) []Result {
	var results []Result
	var mu sync.Mutex
	var wg sync.WaitGroup
	limit := make(chan struct{}, 4)
	for _, source := range sources {
		if !source.Enabled {
			continue
		}
		wg.Add(1)
		go func(s Source) {
			defer wg.Done()
			select {
			case limit <- struct{}{}:
				defer func() { <-limit }()
			case <-ctx.Done():
				return
			}
			result := d.probe(ctx, s)
			mu.Lock()
			results = append(results, result)
			if report != nil {
				report(result)
			}
			mu.Unlock()
		}(source)
	}
	wg.Wait()
	return results
}

func (d *Downloader) probe(ctx context.Context, source Source) Result {
	result := Result{Source: source}
	ctx, cancel := context.WithTimeout(ctx, d.ProbeTimeout)
	defer cancel()
	start := time.Now()
	resp, err := request(ctx, d.Client, source, d.ProbeBytes)
	result.Latency = time.Since(start)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()
	result.Size = resp.ContentLength
	if resp.StatusCode == http.StatusPartialContent {
		var first, last, total int64
		if _, err = fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &first, &last, &total); err != nil || first != 0 || last < first || total <= last {
			result.Error = "invalid Content-Range"
			return result
		}
		result.Size = total
	}
	bodyStart := time.Now()
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, d.ProbeBytes))
	if err != nil {
		result.Error = err.Error()
		return result
	}
	if n == 0 {
		result.Error = "empty response"
		return result
	}
	result.BytesPerSecond = float64(n) / max(time.Since(bodyStart).Seconds(), 0.001)
	return result
}

type progressWriter struct {
	out      io.Writer
	progress Progress
	report   func(Progress)
	last     time.Time
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n, err := w.out.Write(p)
	w.progress.Done += int64(n)
	if w.report != nil && time.Since(w.last) >= 100*time.Millisecond {
		w.report(w.progress)
		w.last = time.Now()
	}
	return n, err
}

// Download falls back only before import. Every attempt owns a fresh file.
// The caller owns the successful artifact and its temporary directory.
func (d *Downloader) Download(ctx context.Context, results []Result, expected, dir string, report func(Progress)) (string, error) {
	decoded, err := hex.DecodeString(expected)
	if err != nil || len(decoded) != sha256.Size {
		return "", errors.New("a valid SHA-256 digest is required")
	}
	candidates := Rank(results)
	if len(candidates) == 0 {
		return "", errors.New("no reachable mirror; check probe results")
	}
	var failures []error
	for i, result := range candidates {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		progress := Progress{Phase: "downloading", Source: result.Source.Name, Attempt: i + 1}
		if report != nil {
			report(progress)
		}
		path := filepath.Join(dir, fmt.Sprintf("rootfs-%d.tar.gz", i+1))
		err := d.download(ctx, result.Source, expected, path, progress, report)
		if err == nil {
			return path, nil
		}
		_ = os.Remove(path)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		var local *os.PathError
		if errors.As(err, &local) {
			return "", err
		}
		failure := fmt.Errorf("%s: %w", result.Source.Name, err)
		failures = append(failures, failure)
		if report != nil {
			report(Progress{Phase: "fallback", Source: result.Source.Name, Attempt: i + 1, Message: failure.Error()})
		}
	}
	return "", fmt.Errorf("all mirror downloads failed: %w", errors.Join(failures...))
}

func (d *Downloader) download(ctx context.Context, source Source, expected, path string, progress Progress, report func(Progress)) error {
	resp, err := request(ctx, d.Client, source, 0)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.ContentLength > d.MaxBytes {
		return errors.New("image exceeds maximum download size")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	progress.Total = resp.ContentLength
	writer := &progressWriter{out: io.MultiWriter(f, hash), progress: progress, report: report}
	n, copyErr := io.CopyBuffer(writer, io.LimitReader(resp.Body, d.MaxBytes+1), make([]byte, 64<<10))
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n > d.MaxBytes {
		return errors.New("image exceeds maximum download size")
	}
	if n == 0 {
		return errors.New("empty image")
	}
	if report != nil {
		report(writer.progress)
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("SHA-256 mismatch: expected %s, got %s", expected, actual)
	}
	if report != nil {
		report(Progress{Phase: "verified", Source: source.Name, Attempt: progress.Attempt, Done: n, Total: n})
	}
	return nil
}
