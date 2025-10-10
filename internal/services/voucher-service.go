package services

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/anieswahdie1/discount-management-api/internal/models"
	"github.com/google/uuid"
)

var vouchers = []models.Voucher{}

func GetVouchers(search, sortBy string, page, limit int) ([]models.Voucher, int) {
	filtered := []models.Voucher{}
	for _, v := range vouchers {
		if search == "" || strings.Contains(strings.ToLower(v.Code), strings.ToLower(search)) {
			filtered = append(filtered, v)
		}
	}

	switch sortBy {
	case "expiry":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Expiry.Before(filtered[j].Expiry)
		})
	case "discount":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Discount < filtered[j].Discount
		})
	}

	total := len(filtered)

	start := (page - 1) * limit
	end := start + limit
	if start > total {
		return []models.Voucher{}, total
	}
	if end > total {
		end = total
	}

	return filtered[start:end], total
}

func CreateVoucher(code string, discount float64, expiry time.Time) (models.Voucher, error) {
	// Unik check
	for _, v := range vouchers {
		if v.Code == code {
			return models.Voucher{}, errors.New("voucher code already exists")
		}
	}

	voucher := models.Voucher{
		ID:        uuid.New(),
		Code:      code,
		Discount:  discount,
		Expiry:    expiry,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	vouchers = append(vouchers, voucher)
	return voucher, nil
}

func UpdateVoucher(id uuid.UUID, code string, discount float64, expiry time.Time) (models.Voucher, error) {
	for i, v := range vouchers {
		if v.ID == id {
			vouchers[i].Code = code
			vouchers[i].Discount = discount
			vouchers[i].Expiry = expiry
			vouchers[i].UpdatedAt = time.Now()
			return vouchers[i], nil
		}
	}
	return models.Voucher{}, errors.New("voucher not found")
}

func DeleteVoucher(id uuid.UUID) error {
	for i, v := range vouchers {
		if v.ID == id {
			vouchers = append(vouchers[:i], vouchers[i+1:]...)
			return nil
		}
	}
	return errors.New("voucher not found")
}

func ImportVouchersFromCSV(vouchers []models.VoucherCSV) (int, int) {
	success := 0
	failed := 0

	for _, v := range vouchers {
		_, err := CreateVoucher(v.Code, v.Discount, v.Expiry)
		if err != nil {
			failed++
			continue
		}
		success++
	}

	return success, failed
}

func GetAllVouchers() []models.Voucher {
	return vouchers // asumsi variable global slice vouchers sudah dipakai di CRUD sebelumnya
}
