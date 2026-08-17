package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
)

// Service owns the in-memory queue and background delivery worker.
type Service struct {
	store  *Store
	queue  chan Webhook
	client *http.Client
}

func NewService(store *Store, client *http.Client, queueSize int) *Service {
	return &Service{
		store:  store,
		queue:  make(chan Webhook, queueSize),
		client: client,
	}
}

// Enqueue stores the webhook and places it onto the delivery queue.
func (s *Service) Enqueue(webhook Webhook) {
	s.store.Save(webhook)
	s.queue <- webhook
}

// Run processes webhook deliveries until the context is cancelled.
func (s *Service) Run(ctx context.Context) {
	for {
		select {
		case webhook := <-s.queue:
			s.deliver(ctx, webhook)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) deliver(ctx context.Context, webhook Webhook) {
	webhook.Attempts++

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.URL, bytes.NewReader(webhook.Payload))
	if err != nil {
		webhook.Status = StatusFailed
		s.store.Update(webhook)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		webhook.Status = StatusFailed
		s.store.Update(webhook)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		webhook.Status = StatusDelivered
	} else {
		webhook.Status = StatusFailed
	}

	s.store.Update(webhook)
}

func (s *Service) Get(id string) (Webhook, error) {
	webhook, ok := s.store.Get(id)
	if !ok {
		return Webhook{}, fmt.Errorf("webhook not found")
	}
	return webhook, nil
}
