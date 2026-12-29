package app

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	_ "github.com/AbramovRoman/boatbase-queue/docs"
	"github.com/AbramovRoman/boatbase-queue/internal/config"
	"github.com/AbramovRoman/boatbase-queue/internal/handler"
	"github.com/AbramovRoman/boatbase-queue/internal/repository/postgres"
	"github.com/AbramovRoman/boatbase-queue/internal/usecase"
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
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}

	queueRepo := postgres.NewQueueRepo(db)
	queueUseCase := usecase.NewQueueUseCase(queueRepo)
	queueHandler := handler.NewQueueHandler(queueUseCase)

	r := chi.NewRouter()
	r.Use(handler.CORSMiddleware)
	r.Use(handler.LoggingMiddleware(logger))

	r.Post("/api/queue/launch", queueHandler.LaunchRequest)
	r.Post("/api/queue/lift", queueHandler.LiftRequest)
	r.Get("/api/queue", queueHandler.GetQueue)
	r.Put("/api/queue/{id}", queueHandler.UpdateStatus)
	r.Get("/api/queue/status/{stateNumber}", queueHandler.CheckStatus)
	r.Get("/ws/notifications", queueHandler.Notifications)
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	return &App{Router: r, DB: db, Config: cfg}
}

func (a *App) Run() {
	addr := ":" + a.Config.ServerPort
	log.Printf("Queue Service запущен на %s", addr)
	http.ListenAndServe(addr, a.Router)
}
