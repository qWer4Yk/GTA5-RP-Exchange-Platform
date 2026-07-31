package models

import "time"

type Payment struct {
	ID        int       `json:"id"`
	DealID    int       `json:"deal_id"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	Method    string    `json:"method"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreatePaymentRequest struct {
	DealID int    `json:"deal_id"`
	Method string `json:"method"`
}

type PaymentWebhookRequest struct {
	PaymentID int    `json:"payment_id"`
	Status    string `json:"status"`
}
