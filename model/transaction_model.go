package model

import "time"

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
	StatusVoided    Status = "VOIDED"
	StatusRefunded  Status = "REFUNDED"
)

type TransactionModel struct {
	TransactionID string    `json:"transaction_id"`
	ReceiptNumber string    `json:"receipt_number"`
	Timestamp     time.Time `json:"timestamp"`
	StoreName     string    `json:"store_name"`
	Currency      string    `json:"currency"`
	Amount        float64   `json:"amount"`
	Status        Status    `json:"status"`
}

type TransactionRepository interface {
	ListTransactions() ([]TransactionModel, error)
	NumberOfTransactionsByStatus(status Status) (int, error)
	GetDetailsByTransactionID(transactionID string) (*TransactionModel, error)
}

func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusCompleted, StatusFailed, StatusVoided, StatusRefunded:
		return true
	default:
		return false
	}
}
