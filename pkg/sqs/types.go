package sqs

import "github.com/aws/aws-sdk-go-v2/service/sqs/types"

type Message struct {
	T string `json:"type"`
	M string `json:"message"`
}

type Broker interface {
	Send(m, t string) error
	Receive() ([]types.Message, error)
	Delete(rh *string) error
}
