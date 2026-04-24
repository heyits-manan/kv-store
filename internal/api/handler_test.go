package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kvstore/internal/store"
)

func TestHandlerPutGetDeleteFlow(t *testing.T) {
	handler := NewHandler(store.New())

	putReq := httptest.NewRequest(http.MethodPut, "/v1/keys/name", strings.NewReader("manan"))
	putRes := httptest.NewRecorder()
	handler.ServeHTTP(putRes, putReq)

	if putRes.Code != http.StatusNoContent {
		t.Fatalf("PUT status = %d, want %d", putRes.Code, http.StatusNoContent)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/v1/keys/name", nil)
	getRes := httptest.NewRecorder()
	handler.ServeHTTP(getRes, getReq)

	if getRes.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", getRes.Code, http.StatusOK)
	}

	body, err := io.ReadAll(getRes.Body)
	if err != nil {
		t.Fatalf("reading GET body: %v", err)
	}

	if string(body) != "manan" {
		t.Fatalf("GET body = %q, want %q", string(body), "manan")
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/v1/keys/name", nil)
	deleteRes := httptest.NewRecorder()
	handler.ServeHTTP(deleteRes, deleteReq)

	if deleteRes.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, want %d", deleteRes.Code, http.StatusNoContent)
	}

	missingReq := httptest.NewRequest(http.MethodGet, "/v1/keys/name", nil)
	missingRes := httptest.NewRecorder()
	handler.ServeHTTP(missingRes, missingReq)

	if missingRes.Code != http.StatusNotFound {
		t.Fatalf("GET after delete status = %d, want %d", missingRes.Code, http.StatusNotFound)
	}
}

func TestHandlerReturnsNotFoundForMissingKey(t *testing.T) {
	handler := NewHandler(store.New())

	req := httptest.NewRequest(http.MethodGet, "/v1/keys/missing", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusNotFound)
	}
}

func TestHandlerRejectsUnsupportedMethod(t *testing.T) {
	handler := NewHandler(store.New())

	req := httptest.NewRequest(http.MethodPost, "/v1/keys/name", strings.NewReader("value"))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusMethodNotAllowed)
	}

	if got := res.Header().Get("Allow"); got != "PUT, GET, DELETE" {
		t.Fatalf("Allow header = %q, want %q", got, "PUT, GET, DELETE")
	}
}

func TestHandlerRejectsMissingKey(t *testing.T) {
	handler := NewHandler(store.New())

	req := httptest.NewRequest(http.MethodGet, "/v1/keys/", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}
