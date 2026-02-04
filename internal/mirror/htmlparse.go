package mirror

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

type Extracted struct {
	PageLinks  []*url.URL
	AssetLinks []*url.URL
	Rewritten  []byte
}

func ParseAndRewriteHTML(base *url.URL, htmlBytes []byte, urlToLocal func(abs *url.URL, assumeHTML bool) (local string, ok bool)) (Extracted, error) {
	doc, err := html.Parse(bytes.NewReader(htmlBytes))
	if err != nil {
		return Extracted{}, err
	}

	var pages []*url.URL
	var assets []*url.URL

	visit := func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}

		getAttr := func(key string) (string, int) {
			for i := range n.Attr {
				if strings.EqualFold(n.Attr[i].Key, key) {
					return n.Attr[i].Val, i
				}
			}
			return "", -1
		}
		setAttr := func(idx int, val string) {
			n.Attr[idx].Val = val
		}

		switch strings.ToLower(n.Data) {
		case "a":
			href, idx := getAttr("href")
			if idx < 0 || href == "" {
				return
			}
			abs := resolveURL(base, href)
			if abs == nil || abs.Scheme == "mailto" || abs.Scheme == "javascript" {
				return
			}
			pages = append(pages, abs)
			if local, ok := urlToLocal(abs, true); ok {
				setAttr(idx, local)
			}

		case "img", "script", "source":
			key := "src"
			src, idx := getAttr(key)
			if idx < 0 || src == "" {
				return
			}
			abs := resolveURL(base, src)
			if abs == nil {
				return
			}
			assets = append(assets, abs)
			if local, ok := urlToLocal(abs, false); ok {
				setAttr(idx, local)
			}

		case "link":
			href, idx := getAttr("href")
			if idx < 0 || href == "" {
				return
			}
			abs := resolveURL(base, href)
			if abs == nil {
				return
			}
			assets = append(assets, abs)
			if local, ok := urlToLocal(abs, false); ok {
				setAttr(idx, local)
			}
		}
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		visit(n)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err != nil {
		return Extracted{}, err
	}

	return Extracted{
		PageLinks:  dedupeURLs(pages),
		AssetLinks: dedupeURLs(assets),
		Rewritten:  buf.Bytes(),
	}, nil
}

func resolveURL(base *url.URL, raw string) *url.URL {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	return base.ResolveReference(u)
}

func dedupeURLs(in []*url.URL) []*url.URL {
	seen := make(map[string]struct{}, len(in))
	out := make([]*url.URL, 0, len(in))
	for _, u := range in {
		if u == nil {
			continue
		}
		s := CanonicalizeURL(u).String()
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, CanonicalizeURL(u))
	}
	return out
}
