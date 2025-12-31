package queue

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"github.com/stretchr/testify/suite"
	tcpubsub "github.com/testcontainers/testcontainers-go/modules/gcloud/pubsub"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UnitTestSuite struct {
	suite.Suite
}

func TestUnitTestSuite(t *testing.T) {
	suite.Run(t, &UnitTestSuite{})
}

func (uts *UnitTestSuite) TestNewPublisher() {
	tests := []struct {
		name       string
		config     Config
		expectType interface{}
		expectErr  bool
	}{
		{
			name: "pubsub backend with correct params",
			config: Config{
				Backend: "pubsub",
				Params: map[string]string{
					"topic-name": "topic1",
					"project-id": "proj1",
				},
			},
			expectType: &PubSubPublisher{},
			expectErr:  false,
		},
		{
			name: "pubsub backend missing topic-name",
			config: Config{
				Backend: "pubsub",
				Params: map[string]string{
					"project-id": "proj2",
				},
			},
			expectType: nil,
			expectErr:  true,
		},
		{
			name: "unsupported backend kafka",
			config: Config{
				Backend: "kafka",
				Params: map[string]string{
					"topic-name": "topic2",
				},
			},
			expectType: nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		uts.Run(tt.name, func() {
			pub, err := NewPublisher(tt.config)

			if tt.expectErr {
				uts.Require().Error(err)
				uts.Assert().Nil(pub)
			} else {
				uts.Require().NoError(err)
				uts.Assert().IsType(tt.expectType, pub)
			}
		})
	}
}

type IntegrationTestSuite_PubSub struct {
	suite.Suite
	container  *tcpubsub.Container
	ctx        context.Context
	publisher  Publisher
	subscriber Subscriber
}

func TestIntegrationTestSuite_PubSub(t *testing.T) {
	suite.Run(t, &IntegrationTestSuite_PubSub{})
}

func (its_ps *IntegrationTestSuite_PubSub) SetupSuite() {
	its_ps.ctx = context.Background()
	var err error
	its_ps.container, err = tcpubsub.Run(its_ps.ctx, "gcr.io/google.com/cloudsdktool/google-cloud-cli:540.0.0-emulators",
		tcpubsub.WithProjectID("test-project"),
	)
	if err != nil {
		log.Printf("failed to run container: %v", err)
		return
	}
}

func (its_ps *IntegrationTestSuite_PubSub) TearDownSuite() {
	if err := its_ps.container.Terminate(its_ps.ctx); err != nil {
		log.Printf("failed to terminate test container: %v", err)
	}
}

func (its_ps *IntegrationTestSuite_PubSub) SetupTest() {
	projectId := its_ps.container.ProjectID()
	topicId := "dummy-topic"
	subscriptionId := "dummy-subscription"

	conn, err := grpc.NewClient(its_ps.container.URI(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("failed to dial: %v", err)
		return
	}

	options := []option.ClientOption{option.WithGRPCConn(conn)}
	client, err := pubsub.NewClient(its_ps.ctx, projectId, options...)
	if err != nil {
		log.Printf("failed to create client: %v", err)
		return
	}

	defer client.Close()
	topic := &pubsubpb.Topic{
		Name: fmt.Sprintf("projects/%s/topics/%s", projectId, topicId),
	}

	subscription := &pubsubpb.Subscription{
		Name:  fmt.Sprintf("projects/%s/subscriptions/%s", projectId, subscriptionId),
		Topic: fmt.Sprintf("projects/%s/topics/%s", projectId, topicId),
	}

	t, err := client.TopicAdminClient.CreateTopic(its_ps.ctx, topic)
	if err != nil {
		log.Fatalf("Error creating topic: %v", err.Error())
	}
	log.Printf("Topic created: %v\n", t)

	s, err := client.SubscriptionAdminClient.CreateSubscription(its_ps.ctx, subscription)
	if err != nil {
		log.Fatalf("Error creating subscription: %v", err.Error())
	}
	log.Printf("Subscription created: %v\n", s)

	os.Setenv("PUBSUB_EMULATOR_HOST", its_ps.container.URI())
}

func (its_ps *IntegrationTestSuite_PubSub) TearDownTest() {
	projectId := its_ps.container.ProjectID()
	topicId := "dummy-topic"
	subscriptionId := "dummy-subscription"

	conn, err := grpc.NewClient(its_ps.container.URI(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("failed to dial: %v", err)
		return
	}

	options := []option.ClientOption{option.WithGRPCConn(conn)}
	client, err := pubsub.NewClient(its_ps.ctx, projectId, options...)
	if err != nil {
		log.Printf("failed to create client: %v", err)
		return
	}

	defer client.Close()

	deleteTopicRequest := &pubsubpb.DeleteTopicRequest{
		Topic: fmt.Sprintf("projects/%s/topics/%s", projectId, topicId),
	}

	err = client.TopicAdminClient.DeleteTopic(its_ps.ctx, deleteTopicRequest)
	if err != nil {
		log.Fatalf("failed to delete topic: %v", err)
	}

	deleteSubscriptionRequest := &pubsubpb.DeleteSubscriptionRequest{
		Subscription: fmt.Sprintf("projects/%s/subscriptions/%s", projectId, subscriptionId),
	}

	err = client.SubscriptionAdminClient.DeleteSubscription(its_ps.ctx, deleteSubscriptionRequest)
	if err != nil {
		log.Fatalf("failed to delete subscription: %v", err)
	}
	log.Println("Deleted topic and subscription")
}

func dummyHandler(msg Message) error {
	log.Printf("Recieved message with id: %v and payload: %v", msg.ID, string(msg.BufferData))
	return nil
}

func (its_ps *IntegrationTestSuite_PubSub) BeforeTest(suiteName, testName string) {
	config := Config{
		Backend: "pubsub",
		Params: map[string]string{
			"topic-name": "dummy-topic",
			"project-id": "test-project",
			"queue-name": "dummy-subscription",
		},
	}

	var err error
	its_ps.publisher, err = NewPublisher(config)
	its_ps.Require().NoError(err)

	its_ps.subscriber, err = NewSubscriber(config, dummyHandler)
	its_ps.Require().NoError(err)

}

func (its_ps *IntegrationTestSuite_PubSub) AfterTest(suiteName, testName string) {
	err := its_ps.publisher.Close()
	if err != nil {
		log.Fatalf("Error closing pubClient: %v", err)
	}
}

func (its_ps *IntegrationTestSuite_PubSub) TestPublish() {
	err := its_ps.publisher.Publish("This is a test message")
	its_ps.Assert().NoError(err)
}

func (its_ps *IntegrationTestSuite_PubSub) TestBatchPublish() {
	msgs := []string{"one", "two", "three"}
	err := its_ps.publisher.BatchPublish(msgs)
	its_ps.Assert().NoError(err)
	// optionally: read from subscription and assert all three arrived
}

func (its_ps *IntegrationTestSuite_PubSub) TestSubscribe() {
	// publish a message
	msg := "hello subscriber"
	err := its_ps.publisher.Publish(msg)
	its_ps.Require().NoError(err)

	// channel for jobs
	jobs := make(chan QueueJob, 1)

	// run subscriber in background
	go func() {
		if err := its_ps.subscriber.Pull(jobs); err != nil {
			log.Printf("subscriber stopped: %v", err)
		}
	}()

	// wait for message to appear in jobs channel
	select {
	case job := <-jobs:
		// call your handler
		err := dummyHandler(job.Message)
		its_ps.Assert().NoError(err)

		// ack to avoid redelivery
		job.Ack()
	case <-time.After(3 * time.Second):
		its_ps.Fail("did not receive message from subscriber")
	}
}
