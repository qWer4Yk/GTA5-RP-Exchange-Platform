package models

import "time"

type Offer struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	Type         string    `json:"type"`
	Amount       float64   `json:"amount"`
	PricePerUnit float64   `json:"price_per_unit"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateOfferRequest struct {
	Type         string  `json:"type"`
	Amount       float64 `json:"amount"`
	PricePerUnit float64 `json:"price_per_unit"`
}

type OfferResponse struct {
	Offer Offer   `json:"offer"`
	Total float64 `json:"total"`
}
