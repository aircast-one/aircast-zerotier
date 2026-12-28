package live

import "sync"

type Hub struct {
	mu   sync.Mutex
	next chan struct{}
}

func NewHub() *Hub { return &Hub{next: make(chan struct{})} }

func (h *Hub) Announce() {
	h.mu.Lock()
	defer h.mu.Unlock()
	close(h.next)
	h.next = make(chan struct{})
}

func (h *Hub) Next() <-chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.next
}
