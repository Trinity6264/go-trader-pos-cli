package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const csvHeader = "Transaction ID,Receipt Number,Timestamp,Store,Amount,Status\n"

func writeCSVFixture(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "transactions.csv")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write CSV fixture: %v", err)
	}
	return path
}

func TestReadCSVFileReturnsErrorsForInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		row  string
	}{
		{
			name: "invalid timestamp",
			row:  "id-1,receipt-1,not-a-timestamp,store,35.00,COMPLETED\n",
		},
		{
			name: "invalid amount",
			row:  "id-1,receipt-1,2026-12-08T00:41:13.287Z,store,not-a-number,COMPLETED\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeCSVFixture(t, csvHeader+tt.row)

			transactions, err := readCSVFile(path)
			if err == nil {
				t.Fatal("expected an error")
			}
			if transactions != nil {
				t.Fatalf("expected no transactions on error, got %d", len(transactions))
			}
		})
	}
}

func TestReadCSVFileDoesNotReturnPartialResultsForMalformedRow(t *testing.T) {
	contents := csvHeader +
		"id-1,receipt-1,2026-12-08T00:41:13.287Z,store,35.00,COMPLETED\n" +
		"\"unterminated,receipt-2,2026-12-08T00:42:13.287Z,store,10.00,COMPLETED\n"
	path := writeCSVFixture(t, contents)

	transactions, err := readCSVFile(path)
	if err == nil {
		t.Fatal("expected an error for malformed CSV")
	}
	if transactions != nil {
		t.Fatalf("expected no transactions on error, got %d", len(transactions))
	}
	if !strings.Contains(err.Error(), "row 3") {
		t.Fatalf("expected row number in error, got %v", err)
	}
}
