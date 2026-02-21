package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
	"github.com/Akmyrat03/hotel_reservation/reservation/internal/controller/reservation"
	resHttp "github.com/Akmyrat03/hotel_reservation/reservation/internal/handler/http"
	"github.com/Akmyrat03/hotel_reservation/reservation/internal/handler/ingester/rabbitmq"
	repoPostgres "github.com/Akmyrat03/hotel_reservation/reservation/internal/repository/postgres"
	"github.com/Akmyrat03/hotel_reservation/reservation/pkg/model"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Try multiple paths for config file
	configPath := "reservation/internal/configs/app.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "internal/configs/app.yaml"
	}

	f, err := os.Open(configPath)
	if err != nil {
		log.Fatal("Failed to open configuration", zap.Error(err))
	}
	defer f.Close()

	var cfg config
	decoder := yaml.NewDecoder(f)
	if err := decoder.Decode(&cfg); err != nil {
		log.Fatal("Failed to decode configuration", zap.Error(err))
	}

	storeProps := postgres.StoreProps{
		Host:     cfg.Store.Host,
		Port:     cfg.Store.Port,
		User:     cfg.Store.User,
		Password: cfg.Store.Password,
		DbName:   cfg.Store.DbName,
	}

	store, err := postgres.NewStore(storeProps)
	if err != nil {
		log.Fatal("Failed to create store", zap.Error(err))
	}
	defer store.Close()

	rabbitmqAddr := "amqp://admin:admin@rabbitmq:5672/"
	ingester, err := rabbitmq.NewIngester[model.SagaResponsePayload](rabbitmqAddr, "reservation-inbox")
	if err != nil {
		log.Fatal("Failed to create ingester", zap.Error(err))
	}

	repo := repoPostgres.New()
	sagaRepo := postgres.NewSagaRepository()
	eventLogger := postgres.NewEventLogs()
	ctrl := reservation.New(store, repo, sagaRepo, ingester, eventLogger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start RabbitMQ ingestion in a goroutine
	go func() {
		fmt.Printf("Reservation service ingestion starting (monitoring queue: reservation-inbox)...\n")
		if err := ctrl.StartBookingIngestion(ctx); err != nil {
			log.Printf("Ingestion stopped: %v", err)
		}
	}()

	h := resHttp.New(ctrl)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: h,
	}

	// Handle graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nShutting down reservation service...")
		cancel()
		srv.Shutdown(context.Background())
	}()

	logger.Info("Starting server", zap.String("addr", addr))
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		logger.Fatal("Server failed", zap.Error(err))
	}
}
