// Package update checks the project's stable GitHub releases and stages verified NSIS installers.
package update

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
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	repository                = "11ximi/Lite-wsl"
	releasePageURL            = "https://github.com/" + repository + "/releases/latest"
	releaseDownloadBase       = "https://github.com/" + repository + "/releases/download/"
	MaxPackageBytes     int64 = 256 << 20
	maxMetadataBytes    int64 = 64 << 10
	DownloadAttempts          = 3
)

type Release struct {
	Version, Tag, Notes, PageURL string
	Name, URL, SHA256            string
	Size                         int64
}

type Package struct {
	Path, SHA256 string
	Size         int64
}

type Client struct {
	HTTP                    *http.Client
	Current, Arch, CacheDir string
	// RetryDelay is the base pause between interrupted downloads; tests set it to zero.
	RetryDelay time.Duration
	// StallTimeout aborts a transfer that receives no bytes for this long.
	StallTimeout time.Duration
}

func New(current, arch, cacheDir string) *Client {
	// Keep Go's default HTTP/2 negotiation: forcing HTTP/1.1 broke some local proxy paths.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// 部分代理/网络到 GitHub 的冷握手可达数十秒；过短的握手超时会触发重试并在总检查超时前耗尽预算。
	transport.TLSHandshakeTimeout = 30 * time.Second
	transport.ResponseHeaderTimeout = 30 * time.Second
	transport.IdleConnTimeout = 90 * time.Second
	return &Client{Current: current, Arch: arch, CacheDir: cacheDir, RetryDelay: 600 * time.Millisecond, StallTimeout: 45 * time.Second, HTTP: &http.Client{
		Transport: transport,
		Timeout:   30 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many update redirects")
			}
			host := req.URL.Hostname()
			if req.URL.Scheme != "https" || req.URL.User != nil || (host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
				return errors.New("untrusted update redirect")
			}
			return nil
		},
	}}
}

// version accepts stable numeric release tags only; preview versions never become updates.
func version(s string) ([3]uint64, error) {
	var v [3]uint64
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, fmt.Errorf("invalid stable version %q", s)
	}
	for i, p := range parts {
		if p == "" || (len(p) > 1 && p[0] == '0') {
			return v, fmt.Errorf("invalid stable version %q", s)
		}
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				return v, fmt.Errorf("invalid stable version %q", s)
			}
		}
		n, err := strconv.ParseUint(p, 10, 32)
		if err != nil {
			return v, err
		}
		v[i] = n
	}
	return v, nil
}

func newer(candidate, current string) (bool, error) {
	a, err := version(candidate)
	if err != nil {
		return false, err
	}
	b, err := version(current)
	if err != nil {
		return false, err
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return false, nil
}

func (c *Client) get(ctx context.Context, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Lite-WSL/"+c.Current)
	if address != releasePageURL {
		req.Header.Set("Accept", "application/octet-stream")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, &httpStatusError{code: resp.StatusCode, status: resp.Status}
	}
	return resp, nil
}

func (c *Client) read(ctx context.Context, address string, limit int64) ([]byte, error) {
	for attempt := 1; attempt <= DownloadAttempts; attempt++ {
		b, err := c.readOnce(ctx, address, limit)
		if err == nil {
			return b, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !retryableDownloadError(err) || attempt == DownloadAttempts {
			if retryableDownloadError(err) {
				return nil, fmt.Errorf("update metadata request failed after %d attempts: %w", attempt, err)
			}
			return nil, err
		}
		if c.RetryDelay > 0 {
			timer := time.NewTimer(time.Duration(attempt) * c.RetryDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
	}
	return nil, errors.New("update metadata request failed")
}

func (c *Client) readOnce(ctx context.Context, address string, limit int64) ([]byte, error) {
	resp, err := c.get(ctx, address)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = permanentError{errors.New("update metadata exceeds size limit")}
	}
	return b, err
}

type httpStatusError struct {
	code   int
	status string
}

func (e *httpStatusError) Error() string { return "update request: " + e.status }

type permanentError struct{ err error }

func (e permanentError) Error() string { return e.err.Error() }
func (e permanentError) Unwrap() error { return e.err }

func retryableDownloadError(err error) bool {
	if err == nil {
		return false
	}
	var permanent permanentError
	if errors.As(err, &permanent) {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var status *httpStatusError
	if errors.As(err, &status) {
		return status.code == http.StatusTooManyRequests || status.code >= 500
	}
	return true
}

// progressWriter emits real transferred bytes at most every 256 KiB and resets its
// idle timer whenever the server makes progress.
type progressWriter struct {
	w           io.Writer
	done, total int64
	attempt     int
	last        int64
	report      func(done, total int64, attempt int)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	n, err := p.w.Write(b)
	p.done += int64(n)
	if p.report != nil && (p.done-p.last >= 256<<10 || (p.total > 0 && p.done >= p.total)) {
		p.last = p.done
		p.report(p.done, p.total, p.attempt)
	}
	return n, err
}

type stallBody struct {
	r       io.ReadCloser
	timer   *time.Timer
	timeout time.Duration
	fired   atomic.Bool
}

func newStallBody(r io.ReadCloser, timeout time.Duration, cancel context.CancelFunc) *stallBody {
	b := &stallBody{r: r, timeout: timeout}
	b.timer = time.AfterFunc(timeout, func() { b.fired.Store(true); cancel() })
	return b
}

func (b *stallBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if n > 0 && !b.fired.Load() {
		b.timer.Reset(b.timeout)
	}
	return n, err
}

func (b *stallBody) Close() error {
	b.timer.Stop()
	return b.r.Close()
}

func validAssetURL(address, tag, name string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Scheme == "https" && u.Host == "github.com" && u.User == nil && u.RawQuery == "" && u.Fragment == "" &&
		u.EscapedPath() == "/"+repository+"/releases/download/"+url.PathEscape(tag)+"/"+url.PathEscape(name)
}

func digest(s string) (string, error) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != sha256.Size {
		return "", errors.New("missing or invalid SHA-256 checksum")
	}
	return strings.ToLower(s), nil
}

func checksum(b []byte, name string) (string, error) {
	found := ""
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != name {
			continue
		}
		if found != "" {
			return "", errors.New("duplicate installer checksum")
		}
		var err error
		found, err = digest(fields[0])
		if err != nil {
			return "", err
		}
	}
	return digest(found)
}

// Check reads the public releases/latest redirect and SHA256SUMS.txt, avoiding GitHub API
// rate limits entirely. Release bodies are not displayed or returned.
func (c *Client) Check(ctx context.Context) (*Release, error) {
	tag, err := c.latestTag(ctx)
	if err != nil {
		return nil, err
	}
	isNew, err := newer(tag, c.Current)
	if err != nil || !isNew {
		return nil, err
	}
	v := strings.TrimPrefix(tag, "v")
	name := "LiteWSL-Setup-" + v
	switch c.Arch {
	case "amd64":
	case "arm64":
		name += "-arm64"
	default:
		return nil, fmt.Errorf("unsupported update architecture %q", c.Arch)
	}
	name += ".exe"
	assetURL := releaseDownloadBase + url.PathEscape(tag) + "/" + url.PathEscape(name)
	if !validAssetURL(assetURL, tag, name) {
		return nil, errors.New("invalid installer URL")
	}
	sumsURL := releaseDownloadBase + url.PathEscape(tag) + "/SHA256SUMS.txt"
	sums, err := c.read(ctx, sumsURL, maxMetadataBytes)
	if err != nil {
		return nil, fmt.Errorf("release checksums unavailable: %w", err)
	}
	hash, err := checksum(sums, name)
	if err != nil {
		return nil, err
	}
	size, err := c.assetSize(ctx, assetURL)
	if err != nil {
		return nil, err
	}
	return &Release{
		Tag: tag, Version: v, PageURL: "https://github.com/" + repository + "/releases/tag/" + url.PathEscape(tag),
		Name: name, URL: assetURL, SHA256: hash, Size: size,
	}, nil
}

func (c *Client) latestTag(ctx context.Context) (string, error) {
	for attempt := 1; attempt <= DownloadAttempts; attempt++ {
		tag, err := c.latestTagOnce(ctx)
		if err == nil {
			return tag, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if !retryableDownloadError(err) || attempt == DownloadAttempts {
			if retryableDownloadError(err) {
				return "", fmt.Errorf("latest release request failed after %d attempts: %w", attempt, err)
			}
			return "", err
		}
		if err := c.retryPause(ctx, attempt); err != nil {
			return "", err
		}
	}
	return "", errors.New("latest release lookup failed")
}

func (c *Client) latestTagOnce(ctx context.Context) (string, error) {
	resp, err := c.get(ctx, releasePageURL)
	if err != nil {
		return "", err
	}
	final := resp.Request.URL
	resp.Body.Close()
	prefix := "/" + repository + "/releases/tag/"
	if final.Host != "github.com" || final.RawQuery != "" || final.Fragment != "" || !strings.HasPrefix(final.EscapedPath(), prefix) {
		return "", errors.New("latest release page did not redirect to a stable tag")
	}
	tag, err := url.PathUnescape(strings.TrimPrefix(final.EscapedPath(), prefix))
	if err != nil || tag == "" || strings.Contains(tag, "/") {
		return "", errors.New("invalid latest release tag")
	}
	if _, err := version(tag); err != nil {
		return "", err
	}
	return tag, nil
}

func (c *Client) retryPause(ctx context.Context, attempt int) error {
	if c.RetryDelay <= 0 {
		return nil
	}
	timer := time.NewTimer(time.Duration(attempt) * c.RetryDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) assetSize(ctx context.Context, address string) (int64, error) {
	for attempt := 1; attempt <= DownloadAttempts; attempt++ {
		size, err := c.assetSizeOnce(ctx, address)
		if err == nil {
			return size, nil
		}
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if !retryableDownloadError(err) || attempt == DownloadAttempts {
			if retryableDownloadError(err) {
				return 0, fmt.Errorf("installer size request failed after %d attempts: %w", attempt, err)
			}
			return 0, err
		}
		if err := c.retryPause(ctx, attempt); err != nil {
			return 0, err
		}
	}
	return 0, errors.New("installer size request failed")
}

func (c *Client) assetSizeOnce(ctx context.Context, address string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, address, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "Lite-WSL/"+c.Current)
	req.Header.Set("Accept", "application/octet-stream")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, &httpStatusError{code: resp.StatusCode, status: resp.Status}
	}
	if resp.ContentLength <= 0 || resp.ContentLength > MaxPackageBytes {
		return 0, errors.New("invalid installer size")
	}
	return resp.ContentLength, nil
}

// Download removes only its own staging directory on failure, never the installed app.
func (c *Client) Download(ctx context.Context, r Release) (Package, error) {
	return c.DownloadWithProgress(ctx, r, nil)
}

// DownloadWithProgress retries interrupted transfers with fresh staging directories. Each
// attempt verifies size and SHA-256; checksum mismatches are permanent and are never retried.
func (c *Client) DownloadWithProgress(ctx context.Context, r Release, progress func(done, total int64, attempt int)) (pkg Package, err error) {
	if r.Size <= 0 || r.Size > MaxPackageBytes || !validAssetURL(r.URL, r.Tag, r.Name) {
		return pkg, errors.New("invalid update package")
	}
	if _, err := digest(r.SHA256); err != nil {
		return pkg, err
	}
	if filepath.Base(r.Name) != r.Name || !strings.HasSuffix(r.Name, ".exe") {
		return pkg, errors.New("invalid installer name")
	}
	for attempt := 1; attempt <= DownloadAttempts; attempt++ {
		if progress != nil {
			progress(0, r.Size, attempt)
		}
		pkg, err = c.downloadOnce(ctx, r, progress, attempt)
		if err == nil {
			return pkg, nil
		}
		if ctx.Err() != nil {
			return Package{}, ctx.Err()
		}
		if !retryableDownloadError(err) || attempt == DownloadAttempts {
			if retryableDownloadError(err) {
				return Package{}, fmt.Errorf("installer download failed after %d attempts: %w", attempt, err)
			}
			return Package{}, err
		}
		if c.RetryDelay > 0 {
			timer := time.NewTimer(time.Duration(attempt) * c.RetryDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return Package{}, ctx.Err()
			case <-timer.C:
			}
		}
	}
	return Package{}, err
}

func (c *Client) downloadOnce(ctx context.Context, r Release, progress func(done, total int64, attempt int), attempt int) (pkg Package, err error) {
	if err := os.MkdirAll(c.CacheDir, 0700); err != nil {
		return pkg, err
	}
	dir, err := os.MkdirTemp(c.CacheDir, "update-")
	if err != nil {
		return pkg, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	attemptCtx, cancelAttempt := context.WithCancel(ctx)
	defer cancelAttempt()
	stall := c.StallTimeout
	if stall <= 0 {
		stall = 45 * time.Second
	}
	resp, err := c.get(attemptCtx, r.URL)
	if err != nil {
		return pkg, err
	}
	body := newStallBody(resp.Body, stall, cancelAttempt)
	defer body.Close()
	if resp.ContentLength >= 0 && resp.ContentLength != r.Size {
		return pkg, fmt.Errorf("installer Content-Length differs from release size")
	}
	path := filepath.Join(dir, r.Name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return pkg, err
	}
	h := sha256.New()
	writer := &progressWriter{w: io.MultiWriter(f, h), total: r.Size, attempt: attempt, report: progress}
	n, copyErr := io.Copy(writer, io.LimitReader(body, r.Size+1))
	if copyErr == nil {
		copyErr = f.Sync()
	}
	closeErr := f.Close()
	if copyErr != nil {
		if body.fired.Load() {
			return pkg, fmt.Errorf("update download stalled for %s: %s", stall, copyErr)
		}
		return pkg, copyErr
	}
	if closeErr != nil {
		return pkg, closeErr
	}
	if n != r.Size {
		return pkg, fmt.Errorf("installer size mismatch: got %d, expected %d", n, r.Size)
	}
	if hex.EncodeToString(h.Sum(nil)) != r.SHA256 {
		return pkg, permanentError{errors.New("installer SHA-256 mismatch")}
	}
	return Package{Path: path, SHA256: r.SHA256, Size: r.Size}, nil
}

// Verify rechecks a staged installer immediately before handing it to the OS.
func (p Package) Verify() error {
	if _, err := digest(p.SHA256); err != nil {
		return err
	}
	info, err := os.Lstat(p.Path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != p.Size || p.Size <= 0 || p.Size > MaxPackageBytes {
		return errors.New("invalid staged installer")
	}
	f, err := os.Open(p.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, p.Size+1)); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != p.SHA256 {
		return errors.New("staged installer SHA-256 mismatch")
	}
	return nil
}
