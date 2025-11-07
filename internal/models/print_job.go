package models

import (
	"time"

	"github.com/khIbrahim/go-print-service/internal/enums"
)

type PrintJob struct {
	ID          string          `json:"id" db:"id"`
	OrderNumber string          `json:"order_number" db:"order_number"`
	Type        enums.PrintType `json:"type" db:"type"`
	Status      enums.JobStatus `json:"status" db:"status"`

	Printer    string `json:"printer" db:"printer"`
	RawData    []byte `json:"raw_data" db:"raw_data"`
	ESCPOSData []byte `json:"escpos_data" db:"escpos_data"`

	Attempts   int    `json:"attempts" db:"attempts"`
	MaxRetries int    `json:"max_retries" db:"max_retries"`
	Error      string `json:"error" db:"error"`

	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	ProcessedAt time.Time `json:"processed_at" db:"processed_at"`
}
