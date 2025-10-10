package utils

import (
	"encoding/csv"
	"strconv"

	"github.com/anieswahdie1/discount-management-api/internal/models"
	"github.com/labstack/echo/v4"
)

func WriteVouchersToCSV(c echo.Context, vouchers []models.VoucherCSV) error {

	c.Response().Header().Set(echo.HeaderContentType, "text/csv")
	c.Response().Header().Set(echo.HeaderContentDisposition, "attachment; filename=vouchers_export.csv")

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
