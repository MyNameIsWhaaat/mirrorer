package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/MyNameIsWhaaat/mirrorer/internal/mirror"
)

func main() {
	var (
		rawURL  string
		outDir  string
		depth   int
		workers int
		timeout time.Duration
	)

	var maxPages, maxAssets int

	flag.IntVar(&maxPages, "max-pages", 200, "max html pages to download")
	flag.IntVar(&maxAssets, "max-assets", 500, "max assets to download")
	flag.StringVar(&rawURL, "url", "", "start URL (required)")
	flag.StringVar(&outDir, "out", "mirror_out", "output directory")
	flag.IntVar(&depth, "depth", 2, "max recursion depth for HTML pages")
	flag.IntVar(&workers, "workers", 8, "max concurrent downloads")
	flag.DurationVar(&timeout, "timeout", 15*time.Second, "http timeout")
	flag.Parse()

	if rawURL == "" {
		fmt.Fprintln(os.Stderr, "error: -url is required")
		os.Exit(2)
	}

	cfg := mirror.Config{
		StartURL:  rawURL,
		OutDir:    outDir,
		MaxDepth:  depth,
		Workers:   workers,
		Timeout:   timeout,
		MaxPages:  maxPages,
		MaxAssets: maxAssets,
	}

	if err := mirror.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("done:", outDir)
}
