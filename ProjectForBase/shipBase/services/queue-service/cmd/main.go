package main

import "github.com/AbramovRoman/boatbase-queue/internal/app"

// @title Queue Service API
// @version 1.0
// @description Управление очередью лодочной базы
// @host localhost:8081
// @BasePath /
func main() {
	application := app.New()
	application.Run()
}
