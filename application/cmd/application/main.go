package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitlab.com/minion-bank/application/internal/config"
	httpserver "gitlab.com/minion-bank/application/internal/http"
	"gitlab.com/minion-bank/application/internal/kafka"
	"gitlab.com/minion-bank/application/internal/repository"
	"gitlab.com/minion-bank/application/internal/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Structured JSON logging
	zerolog.TimeFieldFormat = time.RFC3339Nano
	log.Logger = log.Output(zerolog.NewConsoleWriter(func(w *zerolog.ConsoleWriter) {
		w.NoColor = true
	})).With().Timestamp().Logger()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.Load()
	log.Info().Str("service", "application").Msg("starting service")

	// DB
	dbpool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create pgx pool")
	}
	defer dbpool.Close()

	// Kafka
	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaClientID)
	defer producer.Close()

	// Repositories and use cases
	appRepo := repository.NewApplicationRepository(dbpool)
	processedRepo := repository.NewProcessedMessagesRepository(dbpool)
	uc := usecase.NewApplicationService(appRepo, producer, cfg.TopicAppCreated)

	// HTTP server
	handler := httpserver.NewRouter(uc)
	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Graceful shutdown
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		log.Info().Msg("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error().Err(err).Msg("http server shutdown error")
		}
		cancel()
	}()

	// Ready probe uses simple DB ping
	if err := repository.WaitForDB(ctx, dbpool, 30*time.Second); err != nil {
		log.Fatal().Err(err).Msg("database not ready")
	}

	// Start HTTP
	log.Info().Str("port", cfg.HTTPPort).Msg("http server listening")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error().Err(err).Msg("http server error")
	}

	// Give background tasks a chance to finish
	_ = processedRepo
	log.Info().Msg("service stopped")
}


