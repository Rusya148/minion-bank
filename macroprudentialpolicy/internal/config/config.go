package config

import (
	"os"
	"time"
)

type Config struct {
	PostgresDSN   string
	KafkaBrokers  []string
	KafkaClientID string
	KafkaUsername string
	KafkaPassword string

	HTTPPort string
	GroupID         string
	TopicLeverageCalculated string
	TopicPolicySelected     string
	ShutdownTimeout time.Duration
}

func Load() *Config {
	return &Config{
		PostgresDSN:   getEnv("POSTGRES_DSN", "postgres://macro:m@localhost:5432/macro?sslmode=disable"),
		KafkaBrokers:  splitAndTrim(getEnv("KAFKA_BROKERS", "localhost:9092")),
		KafkaClientID: getEnv("KAFKA_CLIENT_ID", "macroprudentialpolicy"),
		KafkaUsername: getEnv("KAFKA_USERNAME", ""),
		KafkaPassword: getEnv("KAFKA_PASSWORD", ""),
		HTTPPort:      getEnv("HTTP_PORT", "8080"),
		GroupID:       getEnv("KAFKA_GROUP_ID", "macro-consumer"),
		TopicLeverageCalculated: getEnv("TOPIC_LEVERAGE_CALCULATED", "leverage.calculated"),
		TopicPolicySelected:     getEnv("TOPIC_POLICY_SELECTED", "macroprudential.policy.selected"),
		ShutdownTimeout: time.Second * 10,
	}
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func splitAndTrim(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

