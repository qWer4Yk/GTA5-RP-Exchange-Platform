package repository

import (
	"database/sql"
	"errors"

	"gta5-rp-exchange/internal/models"
)

type OfferRepository struct {
	db *sql.DB
}

func NewOfferRepository(db *sql.DB) *OfferRepository {
	return &OfferRepository{db: db}
}

func (r *OfferRepository) Create(offer *models.Offer) error {
	query := `
		INSERT INTO offers (user_id, type, amount, price_per_unit, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		offer.UserID,
		offer.Type,
		offer.Amount,
		offer.PricePerUnit,
		offer.Status,
	).Scan(&offer.ID, &offer.CreatedAt, &offer.UpdatedAt)

	if err != nil {
		return err
	}
	return nil
}

func (r *OfferRepository) GetByID(id int) (*models.Offer, error) {
	offer := &models.Offer{}
	query := `
		SELECT id, user_id, type, amount, price_per_unit, status, created_at, updated_at
		FROM offers
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&offer.ID,
		&offer.UserID,
		&offer.Type,
		&offer.Amount,
		&offer.PricePerUnit,
		&offer.Status,
		&offer.CreatedAt,
		&offer.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("offer not found")
		}
		return nil, err
	}
	return offer, nil
}

func (r *OfferRepository) GetActiveOffers(offerType string) ([]*models.Offer, error) {
	query := `
		SELECT id, user_id, type, amount, price_per_unit, status, created_at, updated_at
		FROM offers
		WHERE type = $1 AND status = 'active'
		ORDER BY price_per_unit ASC, created_at ASC
	`
	rows, err := r.db.Query(query, offerType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var offers []*models.Offer
	for rows.Next() {
		offer := &models.Offer{}
		err := rows.Scan(
			&offer.ID,
			&offer.UserID,
			&offer.Type,
			&offer.Amount,
			&offer.PricePerUnit,
			&offer.Status,
			&offer.CreatedAt,
			&offer.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		offers = append(offers, offer)
	}
	return offers, nil
}

func (r *OfferRepository) UpdateStatus(id int, status string) error {
	query := `UPDATE offers SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("offer not found")
	}
	return nil
}
