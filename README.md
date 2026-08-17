# Webhook Delivery Service

This is a small webhook delivery service written in Go. It accepts a destination URL and a JSON payload, queues the delivery, and sends the webhook asynchronously from a background worker.

## What it does

The service exposes two endpoints:

- `POST /webhooks` creates and queues a webhook delivery.
- `GET /webhooks/{id}` returns the current state of a delivery.

A newly created webhook starts with a `queued` status. The background worker picks it up, sends an HTTP `POST` to the destination, and changes the status to either `delivered` or `failed`.

## Requirements

- Go 1.26.0 or later
- `curl`
- Python 3 to run the webhook receiver (`receiver.py`)

## Running the service

First, run the tests:

```bash
go test ./...
```

Then start the service:

```bash
go run .
```

The API listens on `http://localhost:8080`.

## Run locally

In order to see a successful delivery, we have a Python server (`receiver.py`) that is listening for webhook requests. 

Run it in a second terminal:

```bash
python3 receiver.py
```

With the Go service running on port `8080` and the receiver running on port `9000`, submit a webhook:

```bash
curl -X POST http://localhost:8080/webhooks \
  -H 'Content-Type: application/json' \
  -d '{
    "url": "http://localhost:9000/events",
    "payload": {
      "event": "user.created",
      "user_id": "123"
    }
  }'
```

The API responds immediately with the delivery it has queued. For example:

```json
{
  "id": "9c73e522cfa0535b",
  "url": "http://localhost:9000/events",
  "payload": {
    "event": "user.created",
    "user_id": "123"
  },
  "status": "queued",
  "attempts": 0
}
```

The Python receiver should then print the payload it received. Use the `id` from the response to check the final delivery status:

```bash
curl http://localhost:8080/webhooks/9c73e522cfa0535b
```

After the worker has processed it, the status should be `delivered` and `attempts` should be `1`.
