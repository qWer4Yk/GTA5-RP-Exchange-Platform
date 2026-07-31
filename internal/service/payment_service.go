package service

import (
	"errors"

	"gta5-rp-exchange/internal/models"
	"gta5-rp-exchange/internal/repository"
)

type PaymentService struct {
	paymentRepo *repository.PaymentRepository
	dealRepo    *repository.DealRepository
}

func NewPaymentService(paymentRepo *repository.PaymentRepository, dealRepo *repository.DealRepository) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		dealRepo:    dealRepo,
	}
}

func (s *PaymentService) CreatePayment(dealID int, method string) (*models.Payment, error) {
	deal, err := s.dealRepo.GetByID(dealID)
	if err != nil {
		return nil, err
	}

	if deal.Status != "pending" {
		return nil, errors.New("deal is not in pending status")
	}

	payment := &models.Payment{
		DealID: dealID,
		Amount: deal.TotalPrice,
		Status: "pending",
		Method: method,
	}

	err = s.paymentRepo.Create(payment)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) ProcessWebhook(paymentID int, status string) error {
	payment, err := s.paymentRepo.GetByID(paymentID)
	if err != nil {
		return err
	}

	if payment.Status != "pending" && payment.Status != "processing" {
		return errors.New("payment is not in processable status")
	}

	err = s.paymentRepo.UpdateStatus(paymentID, status)
	if err != nil {
		return err
	}

	if status == "completed" {
		err = s.dealRepo.UpdateStatus(payment.DealID, "payment_sent")
		if err != nil {
			return err
		}
	} else if status == "failed" {
		err = s.dealRepo.UpdateStatus(payment.DealID, "cancelled")
		if err != nil {
			return err
		}
	}

	return nil
}
