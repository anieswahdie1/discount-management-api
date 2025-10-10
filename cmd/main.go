package main

import (
	"github.com/anieswahdie1/discount-management-api/internal/routes"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

func main() {
	e := echo.New()

	// Initiate logrus untuk logging
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)
	logrus.Info("Starting Server...")

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	routes.RegisteredRoutes(e)

	// Start server
	e.Logger.Fatal(e.Start(":8080"))
}
