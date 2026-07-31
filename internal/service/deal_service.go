package service

import (
	"errors"

	"gta5-rp-exchange/internal/models"
	"gta5-rp-exchange/internal/repository"
)

type DealService struct {
	dealRepo  *repository.DealRepository
	offerRepo *repository.OfferRepository
}

func NewDealService(dealRepo *repository.DealRepository, offerRepo *repository.OfferRepository) *DealService {
	return &DealService{
		dealRepo:  dealRepo,
		offerRepo: offerRepo,
	}
}

func (s *DealService) CreateDeal(buyerID int, req *models.CreateDealRequest) (*models.Deal, error) {
	offer, err := s.offerRepo.GetByID(req.OfferID)
	if err != nil {
		return nil, err
	}

	if offer.Status != "active" {
		return nil, errors.New("offer is not active")
	}

	if offer.Type != "sell" {
		return nil, errors.New("can only create deals for sell offers")
	}

	if req.Amount <= 0 || req.Amount > offer.Amount {
		return nil, errors.New("invalid amount")
	}

	totalPrice := req.Amount * offer.PricePerUnit

	deal := &models.Deal{
		BuyerID:    buyerID,
		SellerID:   offer.UserID,
		OfferID:    offer.ID,
		Amount:     req.Amount,
		TotalPrice: totalPrice,
		Status:     "pending",
	}

	err = s.dealRepo.Create(deal)
	if err != nil {
		return nil, err
	}

	return deal, nil
}

func (s *DealService) UpdateDealStatus(userID int, dealID int, status string) error {
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return err
	}

	if deal.BuyerID != userID && deal.SellerID != userID {
		return errors.New("you are not part of this deal")
	}

	validStatuses := map[string]bool{
		"pending":      true,
		"payment_sent": true,
		"completed":    true,
		"cancelled":    true,
		"disputed":     true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status")
	}

	err = s.dealRepo.UpdateStatus(dealID, status)
	if err != nil {
		return err
	}

	if status == "completed" {
		err = s.offerRepo.UpdateStatus(deal.OfferID, "completed")
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *DealService) GetUserDeals(userID int) ([]*models.Deal, error) {
	return s.dealRepo.GetUserDeals(userID)
}
