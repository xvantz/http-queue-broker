# HTTP Queue Broker (Go)

A simple in-memory HTTP queue service with FIFO semantics and long-polling support.

## Features

- Named queues
- FIFO message delivery
- FIFO order for waiting consumers
- Optional timeout for GET requests
- Safe concurrent access

## API

**Enqueue**
`PUT /{queue}?v=message`

**Dequeue**
`GET /{queue}`

**Dequeue with timeout**
`GET /{queue}?timeout=5`

## Run

Using Go:

```bash
go run main.go -p 8080
```

Or build binary:

```bash
go build -o queue main.go
./queue -p 8080
```

Optional (with Make):

```bash
make run
```

## Notes

- In-memory only (no persistence)
- At-most-once delivery
