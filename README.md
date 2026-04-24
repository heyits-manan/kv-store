# kv-store

Minimal Go scaffold for a distributed key-value store built for learning.

## Structure

```text
.
├── cmd/
│   └── server/        # binary entrypoint
├── internal/
│   ├── cluster/       # node membership / replication / consensus later
│   └── store/         # local key-value storage
└── go.mod
```

## Why this layout

- `cmd/server`: keeps the runnable binary separate from core logic.
- `internal/store`: your single-node storage engine lives here first.
- `internal/cluster`: all distributed-system concerns go here later.

This is enough to grow into:

1. In-memory KV store
2. HTTP or TCP API
3. WAL / persistence
4. Replication between nodes
5. Leader election or consensus

## Run

```bash
go run ./cmd/server
```
