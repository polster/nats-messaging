# NATS JetStream PoC

## Intro

### What's this?

Small Go PoC for JetStream pub-sub using native NATS clients. One publisher sends JSON and multiple subscribers receive every message.

### Prerequisites

- Go 1.22+
- Docker + Docker Compose
- Make

## Get started

```
# Go dependencies
make tidy

# Fire up nats infra
make nats-up

# Run consumers
go run ./cmd/subscriber --durable s1
go run ./cmd/subscriber --durable s2

# Run publisher (timer)
go run ./cmd/publisher --interval 2s

# Run publisher (manual)
go run ./cmd/publisher --manual
```

## Hints

### Flags (common)

- `--nats-url` (default `nats://localhost:4222`)
- `--subject` (default `poc.events`)
- `--stream` (default `POC_EVENTS`)

### Notes

- Each subscriber uses its own durable name, so all subscribers receive all messages (fan-out).
- JetStream stream is created automatically on first run.

### Pre-commit

Install pre-commit, then register hooks:

```
brew install pre-commit
make pre-commit-install
```

Run hooks against all files:

```
make pre-commit-run
```
