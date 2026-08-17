package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type createWebhookRequest struct {
	URL     string          `json:"url"`
	Payload json.RawMessage `json:"payload"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/webhooks":
		h.createWebhook(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/webhooks/"):
		h.getWebhook(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) createWebhook(w http.ResponseWriter, r *http.Request) {
	var req createWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.URL == "" || len(req.Payload) == 0 {
		http.Error(w, "url and payload are required", http.StatusBadRequest)
		return
	}

	webhook := Webhook{
		ID:      newID(),
		URL:     req.URL,
		Payload: req.Payload,
		Status:  StatusQueued,
	}

	h.service.Enqueue(webhook)
	writeJSON(w, http.StatusAccepted, webhook)
}

func (h *Handler) getWebhook(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/webhooks/")
	if id == "" {
		http.NotFound(w, r)
		return
	}

	webhook, err := h.service.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, webhook)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "webhook"
	}
	return hex.EncodeToString(b[:])
}
