package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	hotelCtrl "github.com/Akmyrat03/hotel_reservation/hotel/internal/controller/hotel"
	"github.com/Akmyrat03/hotel_reservation/hotel/internal/handler/ingester/rabbitmq"
	hotelRepo "github.com/Akmyrat03/hotel_reservation/hotel/internal/repository/postgres"
	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
	_ "github.com/lib/pq"
	"gopkg.in/yaml.v3"
)

func main() {
	// Try multiple paths for config file
	configPath := "hotel/configs/app.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "configs/app.yaml"
	}

	f, err := os.Open(configPath)
	if err != nil {
		log.Fatal("Failed to open configuration: ", err)
	}
	defer f.Close()

	var cfg config
	decoder := yaml.NewDecoder(f)
	if err := decoder.Decode(&cfg); err != nil {
		log.Fatal("Failed to decode configuration: ", err)
	}

	storeProps := postgres.StoreProps{
		Host:     cfg.Store.Host,
		Port:     fmt.Sprintf("%d", cfg.Store.Port),
		User:     cfg.Store.User,
		Password: cfg.Store.Password,
		DbName:   cfg.Store.DbName,
	}

	store, err := postgres.NewStore(storeProps)
	if err != nil {
		log.Fatal("Failed to create store: ", err)
	}
	defer store.Close()

	rabbitmqAddr := "amqp://admin:admin@rabbitmq:5672/"
	ingester, err := rabbitmq.NewIngester(rabbitmqAddr, "hotel-inbox")
	if err != nil {
		log.Fatal("Failed to create ingester: ", err)
	}

	repo := hotelRepo.New()
	eventLogger := postgres.NewEventLogs()
	ctrl := hotelCtrl.New(ingester, store, eventLogger, repo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nShutting down hotel service...")
		cancel()
	}()

	fmt.Printf("Hotel service starting (monitoring queue: hotel-inbox)...\n")
	if err := ctrl.StartIngestion(ctx); err != nil {
		log.Fatal("Ingestion failed: ", err)
	}
}
