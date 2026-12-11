package service

import (
	"errors"
	"strings"

	"example.com/go-trader-pos-cli/model"
)

type TransactionService struct {
	transactionRepository model.TransactionRepository
}

func NewTransactionService(transactionRepository model.TransactionRepository) *TransactionService {
	if transactionRepository == nil {
		panic("transactionRepository cannot be nil")
	}
	return &TransactionService{
		transactionRepository: transactionRepository,
	}
}

func (ts *TransactionService) ListTransactions() ([]model.TransactionModel, error) {
	listOfTransaction, err := ts.transactionRepository.ListTransactions()
	if err != nil {
		return nil, err
	}

	if len(listOfTransaction) == 0 {
		return []model.TransactionModel{}, nil
	}
	return listOfTransaction, nil
}

func (ts *TransactionService) NumberOfTransactionsByStatus(status model.Status) (int, error) {
	if !status.IsValid() {
		return 0, errors.New("invalid status provided")
	}
	return ts.transactionRepository.NumberOfTransactionsByStatus(status)
}

func (ts *TransactionService) GetDetailsByTransactionID(transactionID string) (*model.TransactionModel, error) {
	transactionId := strings.TrimSpace(transactionID)
	if transactionId == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}
	return ts.transactionRepository.GetDetailsByTransactionID(transactionId)
}
