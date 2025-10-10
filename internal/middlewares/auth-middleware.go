package middlewares

import (
	"net/http"
	"strings"

	"github.com/anieswahdie1/discount-management-api/pkg/utils"
	"github.com/labstack/echo/v4"
)

func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token := c.Request().Header.Get("Authorization")
		if token == "" {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "missing token"})
		}

		parts := strings.Split(token, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "invalid token format"})
		}

		validToken := parts[1]

		if utils.IsBlacklisted(validToken) {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "token has been revoked"})
		}

		email, err := utils.ValidateToken(validToken)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "invalid or expired token"})
		}

		c.Set("user_email", email)
		return next(c)
	}
}
