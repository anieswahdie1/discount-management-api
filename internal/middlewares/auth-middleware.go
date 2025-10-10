package middlewares

import (
	"net/http"
	"strings"

	"github.com/anieswahdie1/discount-management-api/pkg/utils"
	"github.com/labstack/echo/v4"
)

func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		token := ctx.Request().Header.Get("Authorization")
		if token == "" {
			return utils.ErrorResponse(ctx, http.StatusUnauthorized, "Missing Authorization header")
		}

		parts := strings.Split(token, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return utils.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid token format")
		}

		validToken := parts[1]

		if utils.IsBlacklisted(validToken) {
			return utils.ErrorResponse(ctx, http.StatusUnauthorized, "token has been revoked")
		}

		email, err := utils.ValidateToken(validToken)
		if err != nil {
			return utils.ErrorResponse(ctx, http.StatusUnauthorized, "invalid or expired token")
		}

		ctx.Set("user_email", email)
		return next(ctx)
	}
}
