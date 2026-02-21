package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Akmyrat03/hotel_reservation/payment/internal/controller/payment"
	"github.com/Akmyrat03/hotel_reservation/payment/internal/ingester/rabbitmq"
	repoPostgres "github.com/Akmyrat03/hotel_reservation/payment/internal/repository/postgres"
	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	configPath := "payment/configs/app.yaml"
	f, err := os.Open(configPath)
	if err != nil {
		log.Fatalf("failed to open configuration: %v", err)
	}
	defer f.Close()

	var cfg config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		log.Fatalf("failed to decode configuration: %v", err)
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
		log.Fatalf("failed to create store: %v", err)
	}
	defer store.Close()

	rabbitmqAddr := "amqp://admin:admin@rabbitmq:5672/"
	ingester, err := rabbitmq.NewIngester(rabbitmqAddr, "payment-inbox")
	if err != nil {
		log.Fatalf("failed to create ingester: %v", err)
	}

	repo := repoPostgres.New()
	eventLogger := postgres.NewEventLogs()
	ctrl := payment.New(repo, eventLogger, store, ingester)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		fmt.Printf("Payment service ingestion starting (monitoring queue: payment-inbox)...\n")
		if err := ctrl.StartIngestion(ctx); err != nil {
			log.Printf("Ingestion stopped: %v", err)
		}
	}()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	fmt.Println("\nShutting down payment service...")
	cancel()
}
