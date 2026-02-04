package mirror

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"sync"
	"time"
)

type Config struct {
	StartURL  string
	OutDir    string
	MaxDepth  int
	Workers   int
	Timeout   time.Duration
	MaxPages  int
	MaxAssets int
}

type job struct {
	u     *url.URL
	depth int
	kind  ResourceKind
}

type ResourceKind int

const (
	KindHTML ResourceKind = iota
	KindAsset
)

func Run(cfg Config) error {
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.MaxDepth < 0 {
		cfg.MaxDepth = 0
	}

	start, err := url.Parse(cfg.StartURL)
	if err != nil {
		return fmt.Errorf("parse start url: %w", err)
	}
	if start.Scheme == "" {
		start.Scheme = "https"
	}
	start = CanonicalizeURL(start)

	if err := EnsureDir(cfg.OutDir); err != nil {
		return err
	}

	ctx := context.Background()
	client := NewHTTPClient(cfg.Timeout)
	store := NewStore(filepath.Clean(cfg.OutDir))
	vis := NewVisited()

	domain := start.Hostname()

	q := NewWorkQueue()

	var tasks sync.WaitGroup
	var workers sync.WaitGroup

	var mu sync.Mutex
	pages := 0
	assets := 0

	enqueue := func(j job) {
		cu := CanonicalizeURL(j.u)

		if cu.Hostname() != domain {
			return
		}

		if j.kind == KindHTML && j.depth > cfg.MaxDepth {
			return
		}

		if !vis.TryMark(cu.String()) {
			return
		}

		mu.Lock()
		if j.kind == KindHTML {
			if cfg.MaxPages > 0 && pages >= cfg.MaxPages {
				mu.Unlock()
				return
			}
			pages++
		} else {
			if cfg.MaxAssets > 0 && assets >= cfg.MaxAssets {
				mu.Unlock()
				return
			}
			assets++
		}
		mu.Unlock()

		tasks.Add(1)
		q.Push(job{u: cu, depth: j.depth, kind: j.kind})
	}

	enqueue(job{u: start, depth: 0, kind: KindHTML})

	go func() {
		tasks.Wait()
		q.Close()
	}()

	worker := func() {
		defer workers.Done()
		for {
			j, ok := q.Pop()
			if !ok {
				return
			}

			switch j.kind {
			case KindHTML:
				if err := handleHTML(ctx, client, store, enqueue, j.u, domain, j.depth, cfg.MaxDepth); err != nil {
					store.Logf("html error %s: %v", j.u, err)
				}
			case KindAsset:
				if err := handleAsset(ctx, client, store, j.u); err != nil {
					store.Logf("asset error %s: %v", j.u, err)
				}
			}

			tasks.Done()
		}
	}

	workers.Add(cfg.Workers)
	for i := 0; i < cfg.Workers; i++ {
		go worker()
	}
	workers.Wait()
	return nil
}
