package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/re-partners/pack-calculator/internal/store"
)

func newTestHandler() *Handler {
	s := store.New([]int{250, 500, 1000, 2000, 5000})
	return New(s)
}

func TestGetPacks(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/packs", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp packsRequest
	json.NewDecoder(w.Body).Decode(&resp)

	if len(resp.Sizes) != 5 {
		t.Errorf("expected 5 sizes, got %d", len(resp.Sizes))
	}
}

func TestSetPacks(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(packsRequest{Sizes: []int{100, 200, 300}})
	req := httptest.NewRequest(http.MethodPut, "/api/packs", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/packs", nil)
	getW := httptest.NewRecorder()
	h.ServeHTTP(getW, getReq)

	var resp packsRequest
	json.NewDecoder(getW.Body).Decode(&resp)

	if len(resp.Sizes) != 3 {
		t.Errorf("expected 3 sizes, got %d", len(resp.Sizes))
	}
}

func TestSetPacksEmptySizes(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(packsRequest{Sizes: []int{}})
	req := httptest.NewRequest(http.MethodPut, "/api/packs", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestSetPacksNegativeSize(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(packsRequest{Sizes: []int{100, -50}})
	req := httptest.NewRequest(http.MethodPut, "/api/packs", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestCalculate(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(calculateRequest{Items: 501})
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp calculateResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Packs[500] != 1 || resp.Packs[250] != 1 {
		t.Errorf("expected {500:1, 250:1}, got %v", resp.Packs)
	}
}

func TestCalculateInvalidMethod(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/calculate", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

func TestCalculateZeroItems(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(calculateRequest{Items: 0})
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestCalculateInvalidBody(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
