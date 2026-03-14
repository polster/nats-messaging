# Requirements

This document defines the requirements for a small PoC that explores NATS JetStream pub-sub using native NATS client libraries, where a producer sends the same JSON message to one or more consumers.

## Scope

- Local-only PoC using Docker Compose for NATS.
- Go-based publisher and subscriber clients.
- Fan-out delivery: every subscriber receives every message.

## Functional Requirements

1) NATS server
   - MUST run locally via Docker Compose.
   - MUST enable JetStream.
   - MUST expose the standard NATS TCP listener for clients (port 4222).

2) Stream and subject
   - MUST use a single stream dedicated to the PoC.
   - MUST publish to a single subject under that stream.

3) Publisher
   - MUST connect to NATS using a native NATS client library.
   - MUST publish JSON messages on a timer by default.
   - MUST support manual input from stdin (CLI mode).
   - MUST print each sent message to stdout.

4) Subscriber
   - MUST connect to NATS using a native NATS client library.
   - MUST receive all messages published to the subject.
   - MUST allow multiple instances to run concurrently.
   - MUST print each received message to stdout.

5) Fan-out delivery
   - Each subscriber MUST use its own durable consumer name so all subscribers receive all messages.

6) Message format
   - Message MUST be JSON.
   - Fields:
     - `id`: unique message ID.
     - `timestamp`: RFC3339 timestamp.
     - `payload`: string payload.

## Non-Functional Requirements

- MUST run on macOS locally.
- MUST use plain stdout logging (no structured logging required).
- SHOULD keep code minimal and easy to understand.

## Operational Requirements

- A user MUST be able to start NATS with a single Docker Compose command.
- A user MUST be able to run multiple subscriber processes simultaneously.
- A user MUST be able to verify fan-out by observing identical message IDs across subscribers.

## Out of Scope

- Authentication and TLS.
- Scaling beyond a local machine.
- High availability or clustering.
