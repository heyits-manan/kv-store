package main

import (
	"log"
	"net/http"

	"kvstore/internal/api"
	"kvstore/internal/cluster"
	"kvstore/internal/store"
	"kvstore/internal/wal"
)

func main() {
	logPath := "data/kvstore.wal"
	walLog, err := wal.Open(logPath)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := walLog.Close(); err != nil {
			log.Printf("closing wal: %v", err)
		}
	}()

	kv := store.NewWithLogger(walLog)
	if err := walLog.Replay(func(record wal.Record) error {
		switch record.Op {
		case wal.OpSet:
			kv.RestoreSet(record.Key, record.Value, record.ExpiresAt)
		case wal.OpDelete:
			kv.RestoreDelete(record.Key)
		}
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	node := cluster.NewNode("node-1")
	handler := api.NewHandler(kv)
	mux := http.NewServeMux()

	handler.Register(mux)

	addr := ":8080"

	log.Printf("server starting: node=%s addr=%s keys=%d wal=%s", node.ID(), addr, kv.Len(), logPath)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
