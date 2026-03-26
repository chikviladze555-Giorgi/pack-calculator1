package handler

import (
	"encoding/json"
	"net/http"

	"github.com/re-partners/pack-calculator/internal/calculator"
	"github.com/re-partners/pack-calculator/internal/store"
)

type Handler struct {
	store *store.PackStore
	mux   *http.ServeMux
}

func New(s *store.PackStore) *Handler {
	h := &Handler{store: s}
	h.mux = http.NewServeMux()
	h.registerRoutes()
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("/api/packs", h.handlePacks)
	h.mux.HandleFunc("/api/calculate", h.handleCalculate)
}

type packsRequest struct {
	Sizes []int `json:"sizes"`
}

type calculateRequest struct {
	Items int `json:"items"`
}

type calculateResponse struct {
	Packs map[int]int `json:"packs"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) handlePacks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getPacks(w, r)
	case http.MethodPut:
		h.setPacks(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
	}
}

func (h *Handler) getPacks(w http.ResponseWriter, _ *http.Request) {
	sizes := h.store.GetSizes()
	writeJSON(w, http.StatusOK, packsRequest{Sizes: sizes})
}

func (h *Handler) setPacks(w http.ResponseWriter, r *http.Request) {
	var req packsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if len(req.Sizes) == 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "sizes cannot be empty"})
		return
	}

	for _, s := range req.Sizes {
		if s <= 0 {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "all sizes must be positive"})
			return
		}
	}

	h.store.SetSizes(req.Sizes)
	writeJSON(w, http.StatusOK, packsRequest{Sizes: req.Sizes})
}

func (h *Handler) handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var req calculateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.Items <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "items must be positive"})
		return
	}

	sizes := h.store.GetSizes()
	result := calculator.Calculate(req.Items, sizes)
	writeJSON(w, http.StatusOK, calculateResponse{Packs: result.Packs})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
