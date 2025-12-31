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

type backendFactory struct {
	publisherRequiredParams  []string
	subscriberRequiredParams []string
	publisherConstructor     PublisherConstructor
	subscriberConstructor    SubscriberConstructor
}

var backendFactoryMap = map[string]backendFactory{}

func NewPublisher(config Config) (Publisher, error) {

	factory, ok := backendFactoryMap[config.Backend]

	if !ok {
		return nil, fmt.Errorf("unsupported backend: %s", config.Backend)
	}

	if factory.publisherConstructor == nil {
		return nil, fmt.Errorf("backend %s does not support publishing", config.Backend)
	}

	return factory.newPublisher(config.Params)
}

func NewSubscriber(config Config, handler MessageHandler) (Subscriber, error) {

	factory, ok := backendFactoryMap[config.Backend]

	if !ok {
		return nil, fmt.Errorf("unsupported backend: %s", config.Backend)
	}

	if factory.subscriberConstructor == nil {
		return nil, fmt.Errorf("backend %s does not support subscribing", config.Backend)
	}

	return factory.newSubscriber(config.Params, handler)
}

func checkRequiredParams(params map[string]string, required []string) error {
	for _, param := range required {
		_, ok := params[param]
		if !ok {
			return fmt.Errorf("missing config parameter: %v", param)
		}
	}
	return nil
}

func (f backendFactory) newPublisher(params map[string]string) (Publisher, error) {
	if err := checkRequiredParams(params, f.publisherRequiredParams); err != nil {
		return nil, err
	}
	return f.publisherConstructor(params)
}

func (f backendFactory) newSubscriber(params map[string]string, handler MessageHandler) (Subscriber, error) {
	if err := checkRequiredParams(params, f.subscriberRequiredParams); err != nil {
		return nil, err
	}
	return f.subscriberConstructor(params, handler)
}
