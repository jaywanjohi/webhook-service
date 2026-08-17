package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCreateAndDeliverWebhook(t *testing.T) {
	destinationCalled := make(chan struct{}, 1)
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationCalled <- struct{}{}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer destination.Close()

	store := NewStore()
	service := NewService(store, &http.Client{Timeout: time.Second}, 10)
	handler := NewHandler(service)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go service.Run(ctx)

	body := `{"url":"` + destination.URL + `","payload":{"event":"user.created"}}`
	req := httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, rec.Code)
	}

	select {
	case <-destinationCalled:
	case <-time.After(time.Second):
		t.Fatal("expected destination to receive webhook")
	}
}

func TestGetWebhookNotFound(t *testing.T) {
	store := NewStore()
	service := NewService(store, &http.Client{Timeout: time.Second}, 10)
	handler := NewHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/webhooks/missing", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
