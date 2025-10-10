package utils

import "github.com/labstack/echo/v4"

func SuccessResponse(ctx echo.Context, statusCode int, message string, data interface{}) error {
	return ctx.JSON(statusCode, echo.Map{
		"success": true,
		"message": message,
		"data":    data,
	})
}

func ErrorResponse(ctx echo.Context, statusCode int, message string) error {
	return ctx.JSON(statusCode, echo.Map{
		"success": false,
		"message": message,
	})
}
