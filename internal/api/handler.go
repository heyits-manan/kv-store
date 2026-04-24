package api

import (
	"io"
	"net/http"
	"strings"

	"kvstore/internal/store"
)

type Handler struct {
	store *store.Store
}

func NewHandler(s *store.Store) *Handler {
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

	h.store.Set(key, string(body))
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
	h.store.Delete(key)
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
