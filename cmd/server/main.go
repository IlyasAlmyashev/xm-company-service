package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"xm-company-service/internal/auth"
	"xm-company-service/internal/config"
	"xm-company-service/internal/repository"
	"xm-company-service/internal/service"
	"xm-company-service/internal/transport/rest"
	"xm-company-service/internal/transport/stream"

	_ "github.com/lib/pq"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize Database
	db, err := sql.Open("postgres", cfg.Database.URL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(db)

	if err := db.Ping(); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}

	// 3. Initialize Components (Dependency Injection)
	jwtManager := auth.NewJWTManager(cfg.Auth.JWTSecret)
	kafkaProducer := stream.NewKafkaProducer(cfg.Kafka.Brokers)
	defer func(kafkaProducer service.EventProducer) {
		err := kafkaProducer.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(kafkaProducer)

	repo := repository.NewPostgresRepository(db)
	svc := service.NewCompanyService(repo, kafkaProducer)
	handler := rest.NewCompanyHandler(svc, jwtManager)

	// 4. Setup Routing
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// 5. Configure Server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: mux,
	}

	// 6. Graceful Shutdown Logic
	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down server...")

		// Create a deadline for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("HTTP server Shutdown: %v", err)
		}
		close(idleConnsClosed)
	}()

	log.Printf("Starting server on port %d...", cfg.Server.Port)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}

	<-idleConnsClosed
	log.Println("Server stopped gracefully")
}
