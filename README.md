# kv-store

A small key-value store written in Go for learning backend and distributed systems.

Right now it is a single-node HTTP server with an in-memory store.

## Run

```bash
go run ./cmd/server
```

The server starts on `:8080`.

## API

```bash
curl -X PUT localhost:8080/v1/keys/name -d "manan"
curl localhost:8080/v1/keys/name
curl -X DELETE localhost:8080/v1/keys/name
curl -X PUT "localhost:8080/v1/keys/session?ttl=30s" -d "token"
```
