package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
	kafka "github.com/segmentio/kafka-go"
)

type ConsumerConfig struct {
	Brokers  []string
	GroupID  string
	Topic    string
	ClientID string
}

type IncomingMessage struct {
	ID        string
	Key       []byte
	Value     []byte
	Topic     string
	Partition int
	Offset    int64
	Time      time.Time
	Headers   map[string]string
}

type Consumer struct {
	cfg    ConsumerConfig
	reader *kafka.Reader
}

func NewConsumer(cfg ConsumerConfig) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		GroupID:  cfg.GroupID,
		Topic:    cfg.Topic,
		MaxBytes: 10e6,
	})
	return &Consumer{cfg: cfg, reader: r}
}

func (c *Consumer) Start(ctx context.Context, handler func(context.Context, IncomingMessage) error) error {
	defer func() { _ = c.reader.Close() }()
	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Error().Err(err).Msg("fetch message error")
			continue
		}
		headers := make(map[string]string)
		for _, h := range m.Headers {
			headers[h.Key] = string(h.Value)
		}
		msg := IncomingMessage{
			ID:        headerOrDefault(headers, "event_id", string(m.Key)),
			Key:       m.Key,
			Value:     m.Value,
			Topic:     m.Topic,
			Partition: m.Partition,
			Offset:    m.Offset,
			Time:      m.Time,
			Headers:   headers,
		}
		if err := handler(ctx, msg); err != nil {
			log.Error().Err(err).Msg("handler error")
			// do not commit, will be retried by group
			continue
		}
		if err := c.reader.CommitMessages(ctx, m); err != nil {
			log.Error().Err(err).Msg("commit error")
		}
	}
}

func headerOrDefault(m map[string]string, k, d string) string {
	if v, ok := m[k]; ok && v != "" {
		return v
	}
	return d
}

func DecodeJSON[T any](data []byte, out *T) error {
	return json.Unmarshal(data, out)
}
