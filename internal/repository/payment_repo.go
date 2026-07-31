package repository

import (
	"database/sql"
	"errors"

	"gta5-rp-exchange/internal/models"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *models.Payment) error {
	query := `
		INSERT INTO payments (deal_id, amount, status, method)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		payment.DealID,
		payment.Amount,
		payment.Status,
		payment.Method,
	).Scan(&payment.ID, &payment.CreatedAt, &payment.UpdatedAt)

	if err != nil {
		return err
	}
	return nil
}

func (r *PaymentRepository) GetByID(id int) (*models.Payment, error) {
	payment := &models.Payment{}
	query := `
		SELECT id, deal_id, amount, status, method, created_at, updated_at
		FROM payments
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&payment.ID,
		&payment.DealID,
		&payment.Amount,
		&payment.Status,
		&payment.Method,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return payment, nil
}

func (r *PaymentRepository) UpdateStatus(id int, status string) error {
	query := `UPDATE payments SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("payment not found")
	}
	return nil
}
