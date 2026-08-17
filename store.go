package main

import "sync"

// Store keeps webhook deliveries in memory.
// A mutex protects the map because HTTP handlers and the worker access it concurrently.
type Store struct {
	mu       sync.RWMutex
	webhooks map[string]Webhook
}

func NewStore() *Store {
	return &Store{webhooks: make(map[string]Webhook)}
}

func (s *Store) Save(webhook Webhook) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.webhooks[webhook.ID] = webhook
}

func (s *Store) Get(id string) (Webhook, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	webhook, ok := s.webhooks[id]
	return webhook, ok
}

func (s *Store) Update(webhook Webhook) {
	s.Save(webhook)
}
