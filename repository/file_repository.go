package repository

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/go-trader-pos-cli/model"
)

type FileTransactionRepository struct {
	// You can add fields here if needed, e.g., a file path or a logger
	filePath string
}

func parseTimestamp(timestampStr string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, strings.TrimSpace(timestampStr))
}

func parseAmount(amountStr string) (float64, error) {
	amount, err := strconv.ParseFloat(strings.TrimSpace(amountStr), 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, errors.New("amount must be finite")
	}
	return amount, nil
}

// read CSV file and parse transactions
func readCSVFile(filePath string) ([]model.TransactionModel, error) {
	trimmedFilePath := strings.TrimSpace(filePath)
	if trimmedFilePath == "" {
		return nil, errors.New("file path cannot be empty")
	}
	file, err := os.Open(trimmedFilePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	columns := make(map[string]int, len(headers))
	for i, header := range headers {
		columns[strings.TrimSpace(header)] = i
	}

	required := []string{
		"Transaction ID", "Receipt Number", "Timestamp",
		"Store", "Currency", "Amount", "Status",
	}

	for _, req := range required {
		if _, ok := columns[req]; !ok {
			return nil, fmt.Errorf("missing required CSV column %q", req)
		}
	}

	transactions := make([]model.TransactionModel, 0)
	rowNumber := 2

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read CSV row %d: %w", rowNumber, err)
		}

		timestamp, err := parseTimestamp(record[columns["Timestamp"]])
		if err != nil {
			return nil, fmt.Errorf("CSV row %d: invalid timestamp: %w", rowNumber, err)
		}

		amount, err := parseAmount(record[columns["Amount"]])
		if err != nil {
			return nil, fmt.Errorf("CSV row %d: invalid amount: %w", rowNumber, err)
		}

		transaction := model.TransactionModel{
			TransactionID: strings.TrimSpace(record[columns["Transaction ID"]]),
			ReceiptNumber: strings.TrimSpace(record[columns["Receipt Number"]]),
			Timestamp:     timestamp,
			StoreName:     strings.TrimSpace(record[columns["Store"]]),
			Currency:      strings.TrimSpace(record[columns["Currency"]]),
			Amount:        amount,
			Status:        model.Status(strings.TrimSpace(record[columns["Status"]])),
		}

		if !transaction.Status.IsValid() {
			return nil, fmt.Errorf("CSV row %d: invalid status %q", rowNumber, transaction.Status)
		}

		transactions = append(transactions, transaction)
		rowNumber++
	}

	return transactions, nil
}

func NewFileTransactionRepository(filePath string) *FileTransactionRepository {
	if filePath == "" {
		panic("filePath cannot be empty")
	}
	return &FileTransactionRepository{
		filePath: filePath,
	}
}

func (ftr *FileTransactionRepository) ListTransactions() ([]model.TransactionModel, error) {
	return readCSVFile(ftr.filePath)
}

func (ftr *FileTransactionRepository) NumberOfTransactionsByStatus(status model.Status) (int, error) {
	transactions, err := readCSVFile(ftr.filePath)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, tx := range transactions {
		if tx.Status == status {
			count++
		}
	}
	return count, nil
}

func (ftr *FileTransactionRepository) GetDetailsByTransactionID(transactionID string) (*model.TransactionModel, error) {
	transactions, err := readCSVFile(ftr.filePath)
	if err != nil {
		return nil, err
	}

	for _, tx := range transactions {
		if tx.TransactionID == transactionID {
			return &tx, nil
		}
	}

	return nil, errors.New("transaction not found")
}
