package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func TestHandlerReturnsInternalServerErrorWhenSetFails(t *testing.T) {
	handler := NewHandler(failingKV{setErr: errKV})

	req := httptest.NewRequest(http.MethodPut, "/v1/keys/name", strings.NewReader("manan"))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestHandlerReturnsInternalServerErrorWhenDeleteFails(t *testing.T) {
	handler := NewHandler(failingKV{deleteErr: errKV})

	req := httptest.NewRequest(http.MethodDelete, "/v1/keys/name", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

type failingKV struct {
	setErr    error
	deleteErr error
}

func (f failingKV) Get(key string) (string, bool) {
	return "", false
}

func (f failingKV) Set(key, value string, ttl time.Duration) error {
	return f.setErr
}

func (f failingKV) Delete(key string) error {
	return f.deleteErr
}

type kvError string

func (e kvError) Error() string {
	return string(e)
}

const errKV = kvError("kv failed")

func TestHandlerTTLExpiresKey(t *testing.T) {
	handler := NewHandler(store.New())

	putReq := httptest.NewRequest(http.MethodPut, "/v1/keys/session?ttl=20ms", strings.NewReader("token"))
	putRes := httptest.NewRecorder()
	handler.ServeHTTP(putRes, putReq)

	if putRes.Code != http.StatusNoContent {
		t.Fatalf("PUT status = %d, want %d", putRes.Code, http.StatusNoContent)
	}

	time.Sleep(30 * time.Millisecond)

	getReq := httptest.NewRequest(http.MethodGet, "/v1/keys/session", nil)
	getRes := httptest.NewRecorder()
	handler.ServeHTTP(getRes, getReq)

	if getRes.Code != http.StatusNotFound {
		t.Fatalf("GET after ttl status = %d, want %d", getRes.Code, http.StatusNotFound)
	}
}

func TestHandlerRejectsInvalidTTL(t *testing.T) {
	handler := NewHandler(store.New())

	req := httptest.NewRequest(http.MethodPut, "/v1/keys/name?ttl=nope", strings.NewReader("manan"))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}
