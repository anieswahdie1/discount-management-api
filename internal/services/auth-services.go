package services

import (
	"errors"

	"github.com/anieswahdie1/discount-management-api/internal/models"
	"github.com/anieswahdie1/discount-management-api/pkg/utils"
)

func Login(email, password string) (string, error) {
	// Dummy data
	user := models.User{
		Email:    "admin@example.com",
		Password: "password123",
	}

	if email != user.Email || password != user.Password {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateToken(email)
	if err != nil {
		return "", err
	}

	return token, nil
}
