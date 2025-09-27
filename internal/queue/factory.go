package queue

import (
	"fmt"
)

type Config struct {
	Backend string
	Params  map[string]string
}

type Message struct {
	ID         string
	BufferData []byte
	Attributes map[string]string
}

type QueueJob struct {
	ID      string
	Message Message
	Ack     func()
	Nack    func()
}

type MessageHandler func(msg Message) error

func NewPublisher(config Config) (Publisher, error) {
	switch config.Backend {
	case "pubsub":
		return NewPubSubPublisher(config.Params["project-id"], config.Params["topic-name"])
	default:
		return nil, fmt.Errorf("unsupported backend: %s", config.Backend)
	}
}

func NewSubscriber(config Config, handler MessageHandler) (Subscriber, error) {
	switch config.Backend {
	case "pubsub":
		return NewPubSubSubscriber(config.Params["project-id"], config.Params["queue-name"], handler)
	default:
		return nil, fmt.Errorf("unsupported backend: %s", config.Backend)
	}
}
