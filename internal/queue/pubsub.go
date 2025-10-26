package queue

import (
	"context"
	"fmt"

	"cloud.google.com/go/pubsub/v2"
)

var PubSubPublisherRequiredParams = []string{
	"project-id",
	"topic-name",
}

var PubSubSubscriberRequiredParams = []string{
	"project-id",
	"queue-name",
}

type PubSubPublisher struct {
	client    *pubsub.Client
	publisher *pubsub.Publisher
	ctx       context.Context
}

type PubSubSubscriber struct {
	client     *pubsub.Client
	subscriber *pubsub.Subscriber
	ctx        context.Context
	handler    MessageHandler
}

func NewPubSubPublisher(projectID, topicName string) (*PubSubPublisher, error) {
	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("pubsub.NewClient: %w", err)
	}

	return &PubSubPublisher{
		client:    client,
		publisher: client.Publisher(topicName),
		ctx:       ctx,
	}, nil
}

func (p *PubSubPublisher) Publish(msg string) error {
	res := p.publisher.Publish(p.ctx, &pubsub.Message{Data: []byte(msg)})
	_, err := res.Get(p.ctx)
	return err
}

func (p *PubSubPublisher) BatchPublish(msgs []string) error {
	for _, m := range msgs {
		if err := p.Publish(m); err != nil {
			return err
		}
	}
	return nil
}

func (p *PubSubPublisher) Close() error {
	p.publisher.Stop()
	return p.client.Close()
}

func NewPubSubSubscriber(projectID, queueName string, handler MessageHandler) (*PubSubSubscriber, error) {
	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("pubsub.NewClient: %w", err)
	}

	subscriber := client.Subscriber(queueName)
	subscriber.ReceiveSettings.MaxOutstandingMessages = 10

	return &PubSubSubscriber{
		client:     client,
		subscriber: subscriber,
		ctx:        ctx,
		handler:    handler,
	}, nil
}

func (sub *PubSubSubscriber) Pull(jobs chan<- QueueJob) error {
	return sub.subscriber.Receive(sub.ctx, func(_ context.Context, msg *pubsub.Message) {
		wrapped := Message{
			ID:         msg.ID,
			BufferData: msg.Data,
			Attributes: msg.Attributes,
		}

		jobs <- QueueJob{
			ID:      msg.ID,
			Message: wrapped,
			Ack:     func() { msg.Ack() },
			Nack:    func() { msg.Nack() },
		}
	})
}

func (sub *PubSubSubscriber) Close() error {
	return sub.client.Close()
}

func init() {
	backendFactoryMap["pubsub"] = backendFactory{
		publisherRequiredParams:  PubSubPublisherRequiredParams,
		subscriberRequiredParams: PubSubSubscriberRequiredParams,
		publisherConstructor: func(params map[string]string) (Publisher, error) {
			return NewPubSubPublisher(params["project-id"], params["topic-name"])
		},
		subscriberConstructor: func(params map[string]string, handler MessageHandler) (Subscriber, error) {
			return NewPubSubSubscriber(params["project-id"], params["queue-name"], handler)
		},
	}
}
