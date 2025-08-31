package sqs

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	types "github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type Queue struct {
	c     *sqs.Client
	qUrl  *string
	qName string
}

func NewQueue(conn string, region string, qName string) (*Queue, error) {
	q := &Queue{
		qName: qName,
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		return nil, err
	}

	q.c = sqs.NewFromConfig(cfg, func(o *sqs.Options) {
		o.BaseEndpoint = aws.String(conn)
	})

	url, err := q.getOrCreateQueue()
	if err != nil {
		return nil, err
	}
	q.qUrl = url

	return q, nil
}

func (q *Queue) getOrCreateQueue() (*string, error) {
	// Getting queue
	getOutput, err := q.c.GetQueueUrl(context.Background(), &sqs.GetQueueUrlInput{QueueName: aws.String(q.qName)})
	if err != nil {
		var nfe *types.QueueDoesNotExist
		// Unknown error
		if !errors.As(err, &nfe) {
			return nil, err
		}
		// Queue missing, create it
		createOutput, err := q.c.CreateQueue(context.Background(), &sqs.CreateQueueInput{QueueName: aws.String(q.qName)})
		// Queue cannot be created
		if err != nil {
			return nil, err
		}
		return createOutput.QueueUrl, nil
	}

	return getOutput.QueueUrl, nil
}

func (q *Queue) Send(m string, t string) error {
	body := &Message{t, m}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	message := &sqs.SendMessageInput{
		MessageBody: aws.String(string(data)),
		QueueUrl:    q.qUrl,
	}
	_, err = q.c.SendMessage(context.Background(), message)
	if err != nil {
		return err
	}
	return nil
}

func (q *Queue) Receive() ([]types.Message, error) {
	output, err := q.c.ReceiveMessage(context.Background(), &sqs.ReceiveMessageInput{
		QueueUrl:            q.qUrl,
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     5,
		VisibilityTimeout:   30,
	})
	if err != nil {
		return nil, err
	}

	return output.Messages, nil
}

func (q *Queue) Delete(rh *string) error {
	_, err := q.c.DeleteMessage(context.Background(), &sqs.DeleteMessageInput{
		QueueUrl:      q.qUrl,
		ReceiptHandle: rh,
	})

	if err != nil {
		return err
	}

	return nil
}
