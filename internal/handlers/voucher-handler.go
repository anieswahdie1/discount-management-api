package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/anieswahdie1/discount-management-api/internal/models"
	"github.com/anieswahdie1/discount-management-api/internal/services"
	"github.com/anieswahdie1/discount-management-api/pkg/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func GetVouchersHandler(ctx echo.Context) error {
	search := ctx.QueryParam("search")
	sortBy := ctx.QueryParam("sortBy")
	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	limit, _ := strconv.Atoi(ctx.QueryParam("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	vouchers, total := services.GetVouchers(search, sortBy, page, limit)
	responseData := echo.Map{
		"vouchers":   vouchers,
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": (total + limit - 1) / limit,
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Success create voucher", responseData)
}

func CreateVoucherHandler(ctx echo.Context) error {
	var req models.CreateVoucherRequest

	if err := ctx.Bind(&req); err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body")
	}

	expiry, err := time.Parse("2006-01-02", req.Expiry)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid expiry date format (use YYYY-MM-DD)")
	}

	voucher, err := services.CreateVoucher(req.Code, req.Discount, expiry)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, http.StatusCreated, "Voucher created successfully", voucher)
}

func UpdateVoucherHandler(ctx echo.Context) error {
	idParam := ctx.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid voucher ID")
	}

	var req models.CreateVoucherRequest

	if err := ctx.Bind(&req); err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body")
	}

	expiry, err := time.Parse("2006-01-02", req.Expiry)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid expiry date format (use YYYY-MM-DD)")
	}

	voucher, err := services.UpdateVoucher(id, req.Code, req.Discount, expiry)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusNotFound, err.Error())
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Voucher updated successfully", voucher)
}

func DeleteVoucherHandler(ctx echo.Context) error {
	idParam := ctx.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid voucher ID")
	}

	err = services.DeleteVoucher(id)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusNotFound, err.Error())
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Voucher deleted successfully", nil)
}

func UploadVoucherCSVHandler(ctx echo.Context) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "File is required")
	}

	if file.Header.Get("Content-Type") != "text/csv" {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Only CSV files are allowed")
	}

	src, err := file.Open()
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to open file")
	}
	defer src.Close()

	records, err := utils.ParseVoucherCSV(src)
	if err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, fmt.Sprintf("Failed to parse CSV: %v", err))
	}

	successCount, failedCount := services.ImportVouchersFromCSV(records)

	report := echo.Map{
		"total_rows":    len(records),
		"success_count": successCount,
		"failed_count":  failedCount,
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "CSV processed successfully", report)
}

func ExportVouchersHandler(c echo.Context) error {
	allVouchers := services.GetAllVouchers()

	var exportData []models.VoucherCSV
	for _, v := range allVouchers {
		exportData = append(exportData, models.VoucherCSV{
			Code:     v.Code,
			Discount: v.Discount,
			Expiry:   v.Expiry,
		})
	}

	if len(exportData) == 0 {
		return utils.ErrorResponse(c, http.StatusNotFound, "No vouchers to export")
	}

	if err := utils.WriteVouchersToCSV(c, exportData); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate CSV")
	}

	return nil
}
