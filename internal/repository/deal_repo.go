package repository

import (
	"database/sql"
	"errors"

	"gta5-rp-exchange/internal/models"
)

type DealRepository struct {
	db *sql.DB
}

func NewDealRepository(db *sql.DB) *DealRepository {
	return &DealRepository{db: db}
}

func (r *DealRepository) Create(deal *models.Deal) error {
	query := `
		INSERT INTO deals (buyer_id, seller_id, offer_id, amount, total_price, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		deal.BuyerID,
		deal.SellerID,
		deal.OfferID,
		deal.Amount,
		deal.TotalPrice,
		deal.Status,
	).Scan(&deal.ID, &deal.CreatedAt, &deal.UpdatedAt)

	if err != nil {
		return err
	}
	return nil
}

func (r *DealRepository) GetByID(id int) (*models.Deal, error) {
	deal := &models.Deal{}
	query := `
		SELECT id, buyer_id, seller_id, offer_id, amount, total_price, status, created_at, updated_at
		FROM deals
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&deal.ID,
		&deal.BuyerID,
		&deal.SellerID,
		&deal.OfferID,
		&deal.Amount,
		&deal.TotalPrice,
		&deal.Status,
		&deal.CreatedAt,
		&deal.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("deal not found")
		}
		return nil, err
	}
	return deal, nil
}

func (r *DealRepository) GetUserDeals(userID int) ([]*models.Deal, error) {
	query := `
		SELECT id, buyer_id, seller_id, offer_id, amount, total_price, status, created_at, updated_at
		FROM deals
		WHERE buyer_id = $1 OR seller_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deals []*models.Deal
	for rows.Next() {
		deal := &models.Deal{}
		err := rows.Scan(
			&deal.ID,
			&deal.BuyerID,
			&deal.SellerID,
			&deal.OfferID,
			&deal.Amount,
			&deal.TotalPrice,
			&deal.Status,
			&deal.CreatedAt,
			&deal.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		deals = append(deals, deal)
	}
	return deals, nil
}

func (r *DealRepository) UpdateStatus(id int, status string) error {
	query := `UPDATE deals SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("deal not found")
	}
	return nil
}
