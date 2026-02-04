package mirror

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
)

func handleHTML(
	ctx context.Context,
	client *http.Client,
	store *Store,
	enqueue func(job),
	u *url.URL,
	domain string,
	depth int,
	maxDepth int,
) error {
	store.Logf("[HTML] depth=%d %s", depth, u.String())
	store.Logf("[ASSET] %s", u.String())

	res, err := Fetch(ctx, client, u.String())
	if err != nil {
		return err
	}

	localRel := LocalPathForURL(u, true)

	ex, err := ParseAndRewriteHTML(u, res.Body, func(abs *url.URL, assumeHTML bool) (string, bool) {
		abs = CanonicalizeURL(abs)
		if abs.Hostname() != domain {
			return "", false
		}
		targetRel := LocalPathForURL(abs, assumeHTML)
		fromDir := filepath.Dir(localRel)
		rel, rerr := filepath.Rel(fromDir, targetRel)
		if rerr != nil {
			return "", false
		}
		return filepath.ToSlash(rel), true
	})
	if err != nil {
		return err
	}

	if err := store.WriteFile(localRel, ex.Rewritten); err != nil {
		return err
	}

	if depth < maxDepth {
		for _, p := range ex.PageLinks {
			enqueue(job{u: p, depth: depth + 1, kind: KindHTML})
		}
	}

	for _, a := range ex.AssetLinks {
		enqueue(job{u: a, depth: depth, kind: KindAsset})
	}

	return nil
}

func handleAsset(ctx context.Context, client *http.Client, store *Store, u *url.URL) error {
	res, err := Fetch(ctx, client, u.String())
	if err != nil {
		return err
	}
	localRel := LocalPathForURL(u, false)
	return store.WriteFile(localRel, res.Body)
}
