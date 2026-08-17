package main

import "encoding/json"

// Webhook represents a webhook delivery request and its current status.
type Webhook struct {
	ID       string          `json:"id"`
	URL      string          `json:"url"`
	Payload  json.RawMessage `json:"payload"`
	Status   string          `json:"status"`
	Attempts int             `json:"attempts"`
}

const (
	StatusQueued    = "queued"
	StatusDelivered = "delivered"
	StatusFailed    = "failed"
)
