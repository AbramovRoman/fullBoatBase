package main

import (
	"github.com/AbramovRoman/boatbase-gateway/internal/app"
)

// @title BoatBase Gateway API
// @version 1.0
// @description API Gateway для лодочной базы
// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	application := app.New()
	application.Run()
}
