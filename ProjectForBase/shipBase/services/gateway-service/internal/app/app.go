package app

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/AbramovRoman/boatbase-gateway/internal/handler"
	"github.com/AbramovRoman/boatbase-gateway/internal/repository/postgres"
	"github.com/AbramovRoman/boatbase-gateway/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	_ "github.com/AbramovRoman/boatbase-gateway/docs"
	"github.com/AbramovRoman/boatbase-gateway/internal/config"
	httpSwagger "github.com/swaggo/http-swagger"
)

type App struct {
	Router *chi.Mux
	DB     *pgxpool.Pool
	Config *config.Config
}

func New() *App {

	cfg := config.Load()

	logger, _ := zap.NewProduction()

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatalf("Не удалось подключится к бд, : %v", err)
	}

	authRepo := postgres.NewAuthRepo(db)
	boatRepo := postgres.NewBoatRepo(db)

	authUseCase := usecase.NewAuthUseCase(authRepo, cfg.AdminStateNumber)
	boatUseCase := usecase.NewBoatUseCase(boatRepo)

	authHandler := handler.NewAuthHandler(authUseCase)
	boatHandler := handler.NewBoatHandler(boatUseCase)

	r := chi.NewRouter()
	r.Use(handler.CORSMiddleware)
	r.Use(handler.LoggingMiddleware(logger))
	r.Post("/api/auth/login", authHandler.Login)
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Group(func(r chi.Router) {
		r.Use(handler.AdminMiddleware(cfg.AdminStateNumber))
		r.Post("/api/admin/boat/lookup", boatHandler.LookupBoat)
	})

	return &App{
		Router: r,
		DB:     db,
		Config: cfg,
	}
}

func (a *App) Run() {
	addr := ":" + a.Config.ServerPort
	log.Printf("Gateway запущен на %s", addr)
	http.ListenAndServe(addr, a.Router)
}
