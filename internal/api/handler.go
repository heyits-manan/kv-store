package api

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

type KV interface {
	Get(key string) (string, bool)
	Set(key, value string, ttl time.Duration) error
	Delete(key string) error
}

type Handler struct {
	store KV
}

func NewHandler(s KV) *Handler {
	return &Handler{store: s}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("/v1/keys/", h)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key, ok := parseKey(r.URL.Path)
	if !ok {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		h.handlePut(w, r, key)
	case http.MethodGet:
		h.handleGet(w, key)
	case http.MethodDelete:
		h.handleDelete(w, key)
	default:
		w.Header().Set("Allow", "PUT, GET, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handlePut(w http.ResponseWriter, r *http.Request, key string) {
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	ttl, err := parseTTL(r)
	if err != nil {
		http.Error(w, "invalid ttl", http.StatusBadRequest)
		return
	}

	if err := h.store.Set(key, string(body), ttl); err != nil {
		http.Error(w, "failed to persist key", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleGet(w http.ResponseWriter, key string) {
	value, ok := h.store.Get(key)
	if !ok {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(value))
}

func (h *Handler) handleDelete(w http.ResponseWriter, key string) {
	if err := h.store.Delete(key); err != nil {
		http.Error(w, "failed to persist delete", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseKey(path string) (string, bool) {
	const prefix = "/v1/keys/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}

	key := strings.TrimPrefix(path, prefix)
	if key == "" {
		return "", false
	}

	return key, true
}

func parseTTL(r *http.Request) (time.Duration, error) {
	raw := r.URL.Query().Get("ttl")
	if raw == "" {
		return 0, nil
	}

	ttl, err := time.ParseDuration(raw)
	if err != nil {
		return 0, err
	}

	if ttl <= 0 {
		return 0, errors.New("ttl must be positive")
	}

	return ttl, nil
}
