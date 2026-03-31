package config

import (
	"log"
	"os"
)

type WorkerConfig struct {
	QueueBackend   string
	PubSubProject  string
	ImageTaskTopic string
}

func LoadWorkerConfig() *WorkerConfig {
	cfg := &WorkerConfig{
		QueueBackend:   os.Getenv("QUEUE_BACKEND"),
		PubSubProject:  os.Getenv("PUBSUB_PROJECT"),
		ImageTaskTopic: os.Getenv("PUBSUB_TOPIC"),
	}

	if cfg.QueueBackend == "" {
		log.Fatal("QUEUE_BACKEND is required")
	}

	return cfg
}

type Config struct {
	AppEnv   string
	Port     string
	LogLevel string

	DB struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
}

func Load() *Config {
	cfg := &Config{}

	cfg.AppEnv = getEnv("APP_ENV", "development")
	cfg.Port = getEnv("PORT", "8080")
	cfg.LogLevel = getEnv("LOG_LEVEL", "info")

	cfg.DB.Host = mustGet("DB_HOST")
	cfg.DB.Port = mustGet("DB_PORT")
	cfg.DB.User = mustGet("DB_USER")
	cfg.DB.Password = mustGet("DB_PASSWORD")
	cfg.DB.Name = mustGet("DB_NAME")

	return cfg
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func mustGet(key string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		log.Fatalf("missing required env var: %s", key)
	}
	return v
}
