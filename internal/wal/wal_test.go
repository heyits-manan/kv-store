package wal

import (
	"path/filepath"
	"testing"

	"kvstore/internal/store"
)

func TestReplayRestoresLatestState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kvstore.wal")

	log, err := Open(path)
	if err != nil {
		t.Fatalf("Open error = %v", err)
	}

	if err := log.AppendSet("name", "manan"); err != nil {
		t.Fatalf("AppendSet error = %v", err)
	}
	if err := log.AppendSet("name", "updated"); err != nil {
		t.Fatalf("AppendSet error = %v", err)
	}
	if err := log.AppendSet("city", "delhi"); err != nil {
		t.Fatalf("AppendSet error = %v", err)
	}
	if err := log.AppendDelete("city"); err != nil {
		t.Fatalf("AppendDelete error = %v", err)
	}

	recovered := store.New()
	if err := log.Replay(func(record Record) error {
		switch record.Op {
		case OpSet:
			recovered.RestoreSet(record.Key, record.Value)
		case OpDelete:
			recovered.RestoreDelete(record.Key)
		}
		return nil
	}); err != nil {
		t.Fatalf("Replay error = %v", err)
	}

	value, ok := recovered.Get("name")
	if !ok || value != "updated" {
		t.Fatalf("Get(name) = (%q, %v), want (%q, true)", value, ok, "updated")
	}

	if _, ok := recovered.Get("city"); ok {
		t.Fatal("Get(city) found key after replayed delete, want missing")
	}
}

func TestAppendFailsAfterClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kvstore.wal")

	log, err := Open(path)
	if err != nil {
		t.Fatalf("Open error = %v", err)
	}

	if err := log.Close(); err != nil {
		t.Fatalf("Close error = %v", err)
	}

	if err := log.AppendSet("name", "manan"); err == nil {
		t.Fatal("AppendSet error = nil, want error")
	}
}
