package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPPort        string
	PostgresDSN     string
	KafkaBrokers    []string
	KafkaClientID   string
	KafkaUsername   string
	KafkaPassword   string
	TopicAppCreated string

	ShutdownTimeout time.Duration
}

func Load() *Config {
	return &Config{
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		PostgresDSN:     getEnv("POSTGRES_DSN", "postgres://app:app@localhost:5432/application?sslmode=disable"),
		KafkaBrokers:    splitAndTrim(getEnv("KAFKA_BROKERS", "localhost:9092")),
		KafkaClientID:   getEnv("KAFKA_CLIENT_ID", "application"),
		KafkaUsername:   getEnv("KAFKA_USERNAME", ""),
		KafkaPassword:   getEnv("KAFKA_PASSWORD", ""),
		TopicAppCreated: getEnv("TOPIC_APPLICATIONS_CREATED", "applications.created"),
		ShutdownTimeout: getDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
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

func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

