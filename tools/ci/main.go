// Command ci delegates release metadata checks, thin NSIS installer builds,
// and artifact collection to github.com/11ximi/lite-kit/packaging.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/11ximi/lite-kit/packaging"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: go run ./tools/ci <version|installer|collect> [args]")
	}
	root, err := packaging.FindRepoRoot()
	if err != nil {
		return err
	}
	cfg, err := packaging.LoadMetadata(root, os.Getenv, packaging.MetadataOptions{RequireChangelog: false})
	if err != nil {
		return err
	}
	switch args[0] {
	case "version":
		fmt.Println(cfg.Version)
		return nil
	case "installer":
		if len(args) < 3 {
			return fmt.Errorf("usage: go run ./tools/ci installer <build-dir> <goarch>")
		}
		out, err := packaging.BuildWindowsInstaller(context.Background(), cfg, args[1], args[2])
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	case "collect":
		if len(args) != 2 {
			return fmt.Errorf("usage: go run ./tools/ci collect <os/arch>")
		}
		names, err := packaging.Collect(root, cfg, args[1])
		if err != nil {
			return err
		}
		for _, n := range names {
			fmt.Println(n)
		}
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}
