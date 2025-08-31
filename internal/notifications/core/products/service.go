package products

import (
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"log"
	"runtime"
	"universe-test-task/pkg/sqs"
)

type Listener struct {
	q    sqs.Broker
	jobs chan types.Message
}

func NewQueueListener(queue sqs.Broker) *Listener {
	l := &Listener{q: queue, jobs: make(chan types.Message, 1024)}

	for i := 0; i < runtime.NumCPU(); i++ {
		go l.queueWorker()
	}
	
	return l
}

func (l *Listener) queueWorker() {
	for msg := range l.jobs {
		log.Printf("Received a message: %+v", *msg.Body)
		l.q.Delete(msg.ReceiptHandle)
		log.Printf("Message deleted: %+v", *msg.ReceiptHandle)
	}
}

func (l *Listener) Listen() {
	for {
		msgs, err := l.q.Receive()
		if err != nil {
			log.Println("Error receiving message: ", err)
			continue
		}
		for _, msg := range msgs {
			l.jobs <- msg
		}
	}
}
