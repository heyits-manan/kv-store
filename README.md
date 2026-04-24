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


## Run

```bash
go run ./cmd/server
```
