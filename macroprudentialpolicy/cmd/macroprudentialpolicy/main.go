package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitlab.com/minion-bank/macroprudentialpolicy/internal/config"
	"gitlab.com/minion-bank/macroprudentialpolicy/internal/kafka"
	"gitlab.com/minion-bank/macroprudentialpolicy/internal/repository"
	"gitlab.com/minion-bank/macroprudentialpolicy/internal/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	log.Logger = log.With().Timestamp().Logger()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.Load()
	log.Info().Str("service", "macroprudentialpolicy").Msg("starting service")

	dbpool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create pgx pool")
	}
	defer dbpool.Close()

	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaClientID)
	defer producer.Close()

	repo := repository.NewPolicyRepository(dbpool)
	processedRepo := repository.NewProcessedMessagesRepository(dbpool)
	uc := usecase.NewPolicyService(repo, producer, cfg.TopicPolicySelected)

	consumer := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers:   cfg.KafkaBrokers,
		GroupID:   cfg.GroupID,
		Topic:     cfg.TopicLeverageCalculated,
		ClientID:  cfg.KafkaClientID,
	})

	go func() {
		if err := consumer.Start(ctx, func(ctx context.Context, msg kafka.IncomingMessage) error {
			already, err := processedRepo.WasProcessed(ctx, msg.ID)
			if err != nil {
				return err
			}
			if already {
				return nil
			}
			if err := uc.HandleLeverageCalculated(ctx, msg.Value); err != nil {
				return err
			}
			return processedRepo.MarkProcessed(ctx, msg.ID)
		}); err != nil {
			log.Error().Err(err).Msg("consumer stopped with error")
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	cancel()
	time.Sleep(500 * time.Millisecond)
	log.Info().Msg("service stopped")
}


