package main

import (
	"image-processor/internal/queue"
	"log"
	"time"
)

func main() {
	log.Println("starting worker app")
	const numConcurrentWorkers = 5
	jobs := make(chan queue.QueueJob, numConcurrentWorkers)

	// Step 1: create a listener to start listening
	params := make(map[string]string)
	params["project-id"] = "my-project"
	params["topic-name"] = "my-topic-1"
	params["queue-name"] = "my-sub-1"

	config := queue.Config{
		Backend: "pubsub",
		Params:  params,
	}

	for w := 1; w <= numConcurrentWorkers; w++ {
		go worker(w, jobs)
		log.Printf("Spawned worker %d", w)
	}

	sub, err := queue.NewSubscriber(config, handler)
	if err != nil {
		log.Fatalf("Error creating subscription: %v", err.Error())
	}
	log.Println("Successully created sub client")
	defer sub.Close()

	if err := sub.Pull(jobs); err != nil {
		log.Fatalf("Pull returned with error: %v", err)
	}

	log.Println("worker application shutting down")
}

func worker(id int, jobs <-chan queue.QueueJob) {
	for job := range jobs {
		log.Printf("Worker %d processing job id: %v", id, job.ID)
		go func(msg queue.Message) {
			startTime := time.Now().UnixMicro()
			err := handler(msg)
			if err != nil {
				log.Printf("Worker %d error: %v", id, err)
				job.Nack()
			} else {
				endTime := time.Now().UnixMicro()
				log.Printf("Worker %d finished processing job id %v in %d us", id, job.ID, endTime-startTime)
				job.Ack()
			}
		}(job.Message)
	}
}

func handler(msg queue.Message) error {
	log.Printf("New message received: %v", string(msg.BufferData))
	event, err := ParseMessage(msg.BufferData)
	if err != nil {
		return err
	}
	log.Printf("ImageID: %v", event.ImageID)
	return nil
}

/**
msg format in json:
{
	image-id: <img uuid>
	url?: maybe
	transforms: {
		"resize": {
			"width": number
			"height": number
		},
		"crop": {
			"width": "number",
			"height": "number",
			"x": "number",
			"y": "number"
		},
		"rotate": "number",
		"format": "string",
		"filters": {
			"grayscale": "boolean",
			"sepia": "boolean"
		}
	}
}
*/

/**
Defining the workflow:
1. handler is triggered -> done
2. msg is parsed -> assuming its done (not tested)
3. we find the id of the image to be processed -> (maybe we get that url in the payload too, easier anyways...)
4. load/fetch image from storage -> storage?? (e)
5. start the transforms
6. re-upload/store the transformed image
7. ack() the message.
*/
