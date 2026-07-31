package handlers

import (
	"encoding/json"
	"net/http"

	"gta5-rp-exchange/internal/middleware"
	"gta5-rp-exchange/internal/models"
	"gta5-rp-exchange/internal/repository"
)

type OfferHandler struct {
	repo *repository.OfferRepository
}

func NewOfferHandler(repo *repository.OfferRepository) *OfferHandler {
	return &OfferHandler{repo: repo}
}

func (h *OfferHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.CreateOfferRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Type != "sell" && req.Type != "buy" {
		http.Error(w, "Type must be 'sell' or 'buy'", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 || req.PricePerUnit <= 0 {
		http.Error(w, "Amount and price must be positive", http.StatusBadRequest)
		return
	}

	offer := &models.Offer{
		UserID:       userID,
		Type:         req.Type,
		Amount:       req.Amount,
		PricePerUnit: req.PricePerUnit,
		Status:       "active",
	}

	err = h.repo.Create(offer)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(offer)
}

func (h *OfferHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	offerType := r.URL.Query().Get("type")
	if offerType != "sell" && offerType != "buy" {
		http.Error(w, "Type parameter must be 'sell' or 'buy'", http.StatusBadRequest)
		return
	}

	offers, err := h.repo.GetActiveOffers(offerType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json