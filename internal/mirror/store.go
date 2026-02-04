package mirror

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	root string
	mu   sync.Mutex
}

func NewStore(root string) *Store {
	return &Store{root: root}
}

func (s *Store) FullPath(rel string) string {
	return filepath.Join(s.root, rel)
}

func (s *Store) WriteFile(rel string, data []byte) error {
	full := s.FullPath(rel)
	if err := ensureDir(filepath.Dir(full)); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

func (s *Store) Logf(format string, a ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(os.Stderr, format+"\n", a...)
}
