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
