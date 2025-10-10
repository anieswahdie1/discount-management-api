package handlers

import (
	"net/http"
	"strings"

	"github.com/anieswahdie1/discount-management-api/internal/models"
	"github.com/anieswahdie1/discount-management-api/internal/services"
	"github.com/anieswahdie1/discount-management-api/pkg/utils"
	"github.com/labstack/echo/v4"
)

func LoginHandler(ctx echo.Context) error {
	var (
		request models.LoginRequest
	)

	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request"})
	}

	token, err := services.Login(request.Email, request.Password)
	if err != nil {
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"error": err.Error()})
	}

	return ctx.JSON(http.StatusOK, echo.Map{
		"message": "Login successful",
		"token":   token,
	})
}

func ProfileHandler(c echo.Context) error {
	email := c.Get("user_email").(string)
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Welcome to your profile!",
		"user":    email,
	})
}

func LogoutHandler(c echo.Context) error {
	authHeader := c.Request().Header.Get("Authorization")
	parts := strings.Split(authHeader, " ")
	if len(parts) == 2 && parts[0] == "Bearer" {
		token := parts[1]
		utils.AddToBlacklist(token)
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Logout successful"})
}
