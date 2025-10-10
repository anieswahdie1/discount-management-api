package models

import (
	"time"

	"github.com/google/uuid"
)

type Voucher struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Discount  float64   `json:"discount"`
	Expiry    time.Time `json:"expiry"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type VoucherCSV struct {
	Code     string
	Discount float64
	Expiry   time.Time
}
