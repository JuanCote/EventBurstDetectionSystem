# Event Burst Detection System (Training Project)

## Project goal

A learning project that is still engineered correctly. It demonstrates:
- where Go is a good fit
- how Go handles streams, state, and concurrency
- how Go talks to a Python downstream service

This is not a production or business project; it is for learning Go only.

## System architecture

The system runs as three containers via Docker Compose.

```
Event Generator (Go)  -->  Event Processor (Go)  -->  Python Analyzer (FastAPI)
       HTTP                     HTTP                        HTTP
```

## Container 1: Event Generator (Go)

**Purpose:** Simulate an external event source (users / bots / noise). It is a test harness, not part of business logic.

**Behaviour:**
- Generates events in an infinite loop
- Uses multiple `user_id` values
- Can create burst load
- Sends events to the Go Event Processor over HTTP

**Event format (HTTP POST)**

Endpoint:
`POST http://processor:8080/event`

Example:
```json
{
  "user_id": "user_1",
  "event_type": "action",
  "timestamp": 1710000000
}
```

**Requirements:**
- Language: Go
- No external dependencies (standard library only)
- Configuration via env:
  - `TARGET_URL`
  - `EVENTS_PER_SECOND`
- Stateless

## Container 2: Event Processor (Go) — CORE

**Purpose:** Main learning component of the project.

Responsibilities:
- Ingest a high-volume event stream
- Keep state in memory
- Aggregate per user
- Sliding window
- Apply rules
- Send aggregates to the Python Analyzer

**HTTP API**

1) Ingest event  
`POST /event`

```json
{
  "user_id": "user_1",
  "event_type": "action",
  "timestamp": 1710000000
}
```

Response: `200 OK`

**Internal logic**

State:
- Store events by `user_id`
- Use an in-memory structure
- Sliding window: 2 seconds

Example structure:
```
map[userID][]timestamp
```

Aggregation rule (infra rule):
If, for a given `user_id`, the number of events in the last 2 seconds exceeds 120 → treat as a burst.

On burst:
- Build an aggregated payload
- POST it to the Python Analyzer
- Do not block accepting new events

**Aggregate format (POST → Python)**

Endpoint:
`POST http://analyzer:8000/analyze`

```json
{
  "user_id": "user_1",
  "window_seconds": 2,
  "events_count": 128,
  "detected_at": 1710000002
}
```

**Technical requirements**

Concurrency:
- Use goroutines
- Use channels or mutex
- Keep everything thread-safe

Performance:
- Event ingestion must not block
- Burst handling is asynchronous

Graceful shutdown:
- Stop goroutines cleanly
- Do not drop already-accepted events

**Out of scope (for this project):**
- No database
- No message queues (RabbitMQ — optional later)
- HTTP only

## Container 3: Python Analyzer (Dummy)

**Purpose:** Dummy downstream service.

**Behaviour:**
- Accepts `POST /analyze`
- Logs incoming payload
- Returns `200 OK`

**Implementation:**
- Language: Python
- Framework: FastAPI
- Minimal code

## Docker & Docker Compose

**Run:**
```bash
docker compose up --build
```

**Services:**
- `generator` — emits events
- `processor` — ingests and aggregates events
- `analyzer` — receives aggregates and returns 200 OK

## Project scope (fixed)

**In scope:**
- Go concurrency
- In-memory state
- Sliding window
- Threshold-based detection
- HTTP between services
- Docker

**Out of scope:**
- Database
- Kafka / RabbitMQ
- Auth
- Business logic
- ML
- UI
- Metrics (Prometheus — optional later)
