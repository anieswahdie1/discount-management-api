package utils

import (
	"encoding/csv"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"time"

	"github.com/anieswahdie1/discount-management-api/internal/models"
)

func ParseVoucherCSV(file multipart.File) ([]models.VoucherCSV, error) {
	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	var vouchers []models.VoucherCSV
	line := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading csv: %v", err)
		}

		line++
		// Skip header row
		if line == 1 {
			continue
		}

		if len(record) < 3 {
			return nil, fmt.Errorf("invalid CSV format at line %d", line)
		}

		code := record[0]
		discount, err := strconv.ParseFloat(record[1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid discount at line %d", line)
		}

		expiry, err := time.Parse("2006-01-02", record[2])
		if err != nil {
			return nil, fmt.Errorf("invalid expiry date at line %d (use YYYY-MM-DD)", line)
		}

		vouchers = append(vouchers, models.VoucherCSV{
			Code:     code,
			Discount: discount,
			Expiry:   expiry,
		})
	}

	return vouchers, nil
}
