package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/rs/zerolog/log"
	kafka "github.com/segmentio/kafka-go"
)

type Producer struct {
	w *kafka.Writer
}

func NewProducer(brokers []string, clientID string) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Logger:       kafka.LoggerFunc(func(msg string, _ ...interface{}) { log.Debug().Str("component", "kafka-writer").Msg(msg) }),
		ErrorLogger:  kafka.LoggerFunc(func(msg string, _ ...interface{}) { log.Error().Str("component", "kafka-writer").Msg(msg) }),
	}
	_ = clientID // reserved for future metrics/log correlation
	return &Producer{w: w}
}

func (p *Producer) Publish(ctx context.Context, topic string, key []byte, value any, headers map[string]string) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	var hdrs []kafka.Header
	for k, v := range headers {
		hdrs = append(hdrs, kafka.Header{Key: k, Value: []byte(v)})
	}
	operation := func() error {
		return p.w.WriteMessages(ctx, kafka.Message{
			Topic:   topic,
			Key:     key,
			Value:   payload,
			Headers: hdrs,
			Time:    time.Now().UTC(),
		})
	}
	exp := backoff.NewExponentialBackOff()
	exp.InitialInterval = 200 * time.Millisecond
	exp.MaxElapsedTime = 10 * time.Second
	return backoff.Retry(operation, backoff.WithContext(exp, ctx))
}

func (p *Producer) Close() {
	if p.w != nil {
		_ = p.w.Close()
	}
}
