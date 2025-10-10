package utils

import (
	"encoding/csv"
	"fmt"
	"strconv"
	"time"

	"github.com/anieswahdie1/discount-management-api/internal/models"
	"github.com/labstack/echo/v4"
)

func WriteVouchersToCSV(c echo.Context, vouchers []models.VoucherCSV) error {

	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("voucher_export_%s.csv", timestamp)

	c.Response().Header().Set(echo.HeaderContentType, "text/csv")
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=%s", filename))

	writer := csv.NewWriter(c.Response())
	defer writer.Flush()

	header := []string{"voucher_code", "discount_percent", "expiry_date"}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, v := range vouchers {
		record := []string{
			v.Code,
			formatFloat(v.Discount),
			v.Expiry.Format("2006-01-02"),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
