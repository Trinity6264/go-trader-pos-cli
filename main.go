package main

import (
	"fmt"

	"example.com/go-trader-pos-cli/repository"
	"example.com/go-trader-pos-cli/service"
)

func main() {

	fileRepository := repository.NewFileTransactionRepository("trader_pos_transactions_2026-12-08.csv")

	fileService := service.NewTransactionService(fileRepository)

	data, err := fileService.ListTransactions()
	if err != nil {
		panic(err)
	}

	for _, transaction := range data {
		fmt.Printf("Transaction ID: %s, Receipt Number: %s, Timestamp: %s, Store Name: %s, Amount: %.2f, Status: %s\n",
			transaction.TransactionID,
			transaction.ReceiptNumber,
			transaction.Timestamp.Format("2006-01-02 15:04:05"),
			transaction.StoreName,
			transaction.Amount,
			transaction.Status)
	}
}
