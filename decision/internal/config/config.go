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

	HTTPPort        string
	GroupID         string
	TopicPolicySel  string
	TopicDecision   string
	ShutdownTimeout time.Duration
}

func Load() *Config {
	return &Config{
		PostgresDSN:     getEnv("POSTGRES_DSN", "postgres://decision:d@localhost:5432/decision?sslmode=disable"),
		KafkaBrokers:    splitAndTrim(getEnv("KAFKA_BROKERS", "localhost:9092")),
		KafkaClientID:   getEnv("KAFKA_CLIENT_ID", "decision"),
		KafkaUsername:   getEnv("KAFKA_USERNAME", ""),
		KafkaPassword:   getEnv("KAFKA_PASSWORD", ""),
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		GroupID:         getEnv("KAFKA_GROUP_ID", "decision-consumer"),
		TopicPolicySel:  getEnv("TOPIC_POLICY_SELECTED", "macroprudential.policy.selected"),
		TopicDecision:   getEnv("TOPIC_DECISION_FINALIZED", "decision.finalized"),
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
