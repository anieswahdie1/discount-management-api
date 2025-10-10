package routes

import (
	"github.com/anieswahdie1/discount-management-api/internal/handlers"
	"github.com/anieswahdie1/discount-management-api/internal/middlewares"
	"github.com/labstack/echo/v4"
)

func RegisteredRoutes(e *echo.Echo) {

	e.POST("/login", handlers.LoginHandler)

	// Auth
	auth := e.Group("/auth")
	auth.Use(middlewares.AuthMiddleware)
	auth.GET("/profile", handlers.ProfileHandler)
	auth.GET("/logout", handlers.LogoutHandler)

	// Voucher
	voucher := e.Group("/vouchers", middlewares.AuthMiddleware)
	voucher.GET("", handlers.GetVouchersHandler)
	voucher.POST("", handlers.CreateVoucherHandler)
	voucher.PUT("/:id", handlers.UpdateVoucherHandler)
	voucher.DELETE("/:id", handlers.DeleteVoucherHandler)
	voucher.POST("/upload-csv", handlers.UploadVoucherCSVHandler)
	voucher.GET("/export", handlers.ExportVouchersHandler)

}
