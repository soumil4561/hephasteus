package queue

// Publisher is responsible for sending messages.
type Publisher interface {
	Publish(msg string) error
	BatchPublish(msgs []string) error
	Close() error
}

// Subscriber is responsible for receiving messages.
type Subscriber interface {
	Pull(chan<- QueueJob) error
	Close() error
}

type PublisherConstructor func(map[string]string) (Publisher, error)
type SubscriberConstructor func(map[string]string, MessageHandler) (Subscriber, error)
