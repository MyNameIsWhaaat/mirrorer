package mirror

import (
	"crypto/sha1"
	"encoding/hex"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

func CanonicalizeURL(u *url.URL) *url.URL {
	c := *u
	c.Fragment = ""
	if c.Path == "" {
		c.Path = "/"
	}

	c.Path = path.Clean(c.Path)
	if !strings.HasPrefix(c.Path, "/") {
		c.Path = "/" + c.Path
	}

	return &c
}

func LocalPathForURL(u *url.URL, assumeHTML bool) string {
	host := u.Hostname()

	p := u.Path
	if p == "" || p == "/" {
		return filepath.Join(host, "index.html")
	}
	if strings.HasSuffix(p, "/") {
		return filepath.Join(host, filepath.FromSlash(p), "index.html")
	}

	ext := path.Ext(p)
	if ext == "" && assumeHTML {
		return filepath.Join(host, filepath.FromSlash(p), "index.html")
	}

	if u.RawQuery != "" {
		sum := sha1.Sum([]byte(u.RawQuery))
		h := hex.EncodeToString(sum[:6])
		if ext == "" {
			return filepath.Join(host, filepath.FromSlash(p)+"_"+h)
		}
		base := strings.TrimSuffix(filepath.FromSlash(p), ext)
		return filepath.Join(host, base+"_"+h+ext)
	}

	return filepath.Join(host, filepath.FromSlash(p))
}

func EnsureDir(dir string) error {
	return ensureDir(dir)
}
