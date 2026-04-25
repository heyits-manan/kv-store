package wal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	OpSet    = "set"
	OpDelete = "delete"
)

type Record struct {
	Op        string     `json:"op"`
	Key       string     `json:"key"`
	Value     string     `json:"value,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type Log struct {
	mu   sync.Mutex
	file *os.File
	path string
}

func Open(path string) (*Log, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	return &Log{
		file: file,
		path: path,
	}, nil
}

func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return nil
	}

	err := l.file.Close()
	l.file = nil
	return err
}

func (l *Log) AppendSet(key, value string, expiresAt *time.Time) error {
	return l.append(Record{
		Op:        OpSet,
		Key:       key,
		Value:     value,
		ExpiresAt: expiresAt,
	})
}

func (l *Log) AppendDelete(key string) error {
	return l.append(Record{
		Op:  OpDelete,
		Key: key,
	})
}

func (l *Log) Replay(apply func(Record) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, err := l.file.Seek(0, 0); err != nil {
		return err
	}

	scanner := bufio.NewScanner(l.file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var record Record
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			return err
		}

		if err := validateRecord(record); err != nil {
			return err
		}

		if err := apply(record); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	_, err := l.file.Seek(0, 2)
	return err
}

func (l *Log) append(record Record) error {
	if err := validateRecord(record); err != nil {
		return err
	}

	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return errors.New("wal is closed")
	}

	if _, err := l.file.Write(append(payload, '\n')); err != nil {
		return err
	}

	return l.file.Sync()
}

func validateRecord(record Record) error {
	if record.Key == "" {
		return errors.New("record key is required")
	}

	switch record.Op {
	case OpSet, OpDelete:
		return nil
	default:
		return errors.New("invalid wal operation")
	}
}
