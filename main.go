package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"example.com/go-trader-pos-cli/repository"
	"example.com/go-trader-pos-cli/service"
)

func main() {
	filePath := flag.String("file", "testdata/sample_transactions.csv", "path to the transaction CSV file")
	flag.Parse()
	if strings.TrimSpace(*filePath) == "" {
		fmt.Fprintln(os.Stderr, "transaction CSV file path cannot be empty")
		os.Exit(2)
	}

	fileRepository := repository.NewFileTransactionRepository(*filePath)
	fileService := service.NewTransactionService(fileRepository)

	data, err := fileService.ListTransactions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "list transactions: %v\n", err)
		os.Exit(1)
	}

	for _, transaction := range data {
		fmt.Printf("Transaction ID: %s, Receipt Number: %s, Timestamp: %s, Store Name: %s, Amount: %.2f %s, Status: %s\n",
			transaction.TransactionID,
			transaction.ReceiptNumber,
			transaction.Timestamp.Format("2006-01-02 15:04:05"),
			transaction.StoreName,
			transaction.Amount,
			transaction.Currency,
			transaction.Status)
	}
}
