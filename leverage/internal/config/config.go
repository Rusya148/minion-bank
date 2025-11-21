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
	GroupID             string
	TopicAppCreated     string
	TopicLeverageResult string
	ShutdownTimeout     time.Duration
}

func Load() *Config {
	return &Config{
		PostgresDSN:         getEnv("POSTGRES_DSN", "postgres://leverage:leverage@localhost:5432/leverage?sslmode=disable"),
		KafkaBrokers:        splitAndTrim(getEnv("KAFKA_BROKERS", "localhost:9092")),
		KafkaClientID:       getEnv("KAFKA_CLIENT_ID", "leverage"),
		KafkaUsername:       getEnv("KAFKA_USERNAME", ""),
		KafkaPassword:       getEnv("KAFKA_PASSWORD", ""),
        HTTPPort:            getEnv("HTTP_PORT", "8080"),
        GroupID:             getEnv("KAFKA_GROUP_ID", "leverage-consumer"),
		TopicAppCreated:     getEnv("TOPIC_APPLICATIONS_CREATED", "applications.created"),
		TopicLeverageResult: getEnv("TOPIC_LEVERAGE_CALCULATED", "leverage.calculated"),
		ShutdownTimeout:     time.Second * 10,
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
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
