package models

import "time"

type Deal struct {
	ID         int       `json:"id"`
	BuyerID    int       `json:"buyer_id"`
	SellerID   int       `json:"seller_id"`
	OfferID    int       `json:"offer_id"`
	Amount     float64   `json:"amount"`
	TotalPrice float64   `json:"total_price"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateDealRequest struct {
	OfferID int     `json:"offer_id"`
	Amount  float64 `json:"amount"`
}

type UpdateDealStatusRequest struct {
	Status string `json:"status"`
}
