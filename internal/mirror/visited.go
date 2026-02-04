package mirror

import (
	"sync"
)

type Visited struct {
	mu  sync.Mutex
	set map[string]struct{}

	enqueue func(job)
	done    func()
}

func NewVisited() *Visited {
	return &Visited{set: make(map[string]struct{})}
}

func (v *Visited) TryMark(url string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, ok := v.set[url]; ok {
		return false
	}
	v.set[url] = struct{}{}
	return true
}

func (v *Visited) SetEnqueue(fn func(job)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.enqueue = fn
}

func (v *Visited) Enqueue(j job) {
	v.mu.Lock()
	fn := v.enqueue
	v.mu.Unlock()
	if fn != nil {
		fn(j)
	}
}

func (v *Visited) SetDone(fn func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.done = fn
}

func (v *Visited) Done() {
	v.mu.Lock()
	fn := v.done
	v.mu.Unlock()
	if fn != nil {
		fn()
	}
}
