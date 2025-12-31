package main

import (
	"encoding/json"
	"errors"
	"image-processor/internal/transforms"
	"log"
)

/*
*
Defining incoming message type
*/
type IncomingMessageEvent struct {
	ImageID       string                   `json:"image-id"`
	TransformSpec transforms.TransformSpec `json:"transforms"`
}

var ErrEventParsing = errors.New("error parsing json event")

func ParseMessage(buffer []byte) (IncomingMessageEvent, error) {
	var event IncomingMessageEvent
	if err := json.Unmarshal(buffer, &event); err != nil {
		log.Fatalf("Json Unmarshal error: %v", err.Error())
		return event, ErrEventParsing
	}
	//now we have the event i suppose
	return event, nil
}
