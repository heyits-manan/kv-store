package store

import (
	"testing"
	"time"
)

type stubLogger struct {
	appendSetErr    error
	appendDeleteErr error
}

func (s stubLogger) AppendSet(key, value string, expiresAt *time.Time) error {
	return s.appendSetErr
}

func (s stubLogger) AppendDelete(key string) error {
	return s.appendDeleteErr
}

func TestSetDoesNotMutateStateWhenLoggingFails(t *testing.T) {
	kv := NewWithLogger(stubLogger{appendSetErr: errStub})

	if err := kv.Set("name", "manan", 0); err == nil {
		t.Fatal("Set error = nil, want error")
	}

	if _, ok := kv.Get("name"); ok {
		t.Fatal("key exists after failed Set, want missing")
	}
}

func TestDeleteDoesNotMutateStateWhenLoggingFails(t *testing.T) {
	kv := NewWithLogger(stubLogger{appendDeleteErr: errStub})
	kv.RestoreSet("name", "manan", nil)

	if err := kv.Delete("name"); err == nil {
		t.Fatal("Delete error = nil, want error")
	}

	value, ok := kv.Get("name")
	if !ok || value != "manan" {
		t.Fatalf("Get after failed Delete = (%q, %v), want (%q, true)", value, ok, "manan")
	}
}

type stubError string

func (e stubError) Error() string {
	return string(e)
}

const errStub = stubError("logger failed")

func TestGetReturnsMissingAfterTTLExpires(t *testing.T) {
	kv := New()

	if err := kv.Set("name", "manan", 20*time.Millisecond); err != nil {
		t.Fatalf("Set error = %v", err)
	}

	time.Sleep(30 * time.Millisecond)

	if _, ok := kv.Get("name"); ok {
		t.Fatal("Get(name) found expired key, want missing")
	}
}
