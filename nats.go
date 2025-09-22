package bx

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	nats2 "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
)

// ////////////////////////////////////////////////////////
// NATS implementation
// ////////////////////////////////////////////////////////
type natsBus struct {
	publisher  *nats2.Publisher
	subscriber *nats2.Subscriber
	natsURL    string
	logger     watermill.LoggerAdapter
}

func newNatsBus(natsURL, queueGroup string) (*natsBus, error) {
	logger := watermill.NewStdLogger(true, true)

	pub, err := nats2.NewPublisher(nats2.PublisherConfig{
		URL:       natsURL,
		Marshaler: &nats2.JSONMarshaler{},
	}, logger)
	if err != nil {
		return nil, err
	}

	sub, err := nats2.NewSubscriber(nats2.SubscriberConfig{
		URL:              natsURL,
		QueueGroupPrefix: queueGroup,
		SubscribersCount: 1,
		AckWaitTimeout:   30 * time.Second,
		Unmarshaler:      &nats2.JSONMarshaler{},
		JetStream: nats2.JetStreamConfig{
			Disabled: false,
		},
	}, logger)
	if err != nil {
		return nil, err
	}

	return &natsBus{
		publisher:  pub,
		subscriber: sub,
		natsURL:    natsURL,
		logger:     logger,
	}, nil
}

func (b *natsBus) Publish(ctx context.Context, topic string, msg *message.Message) error {
	return b.publisher.Publish(topic, msg)
}

type initStreamNameFromTopic struct {
	val  string
	once sync.Once
}

var caheStreamNameFromTopic sync.Map

func streamNameFromTopic(topic string) string {
	parts := strings.Split(topic, ".")
	if len(parts) > 0 {
		return strings.ToUpper(parts[0]) + "_STREAM"
	}
	return "DEFAULT_STREAM"
}

type initNatsBusSubscribe struct {
	once sync.Once
	err  error
}

var initNatsBusSubscribeMap sync.Map

func (b *natsBus) Subscribe(ctx context.Context, topic string, handler func(msg *message.Message) error) error {
	a, _ := initNatsBusSubscribeMap.LoadOrStore(topic, &initNatsBusSubscribe{})
	i := a.(*initNatsBusSubscribe)
	i.once.Do(func() {
		// makesure stream is ready before subscribe
		// streamName := streamNameFromTopic(topic)
		// subject := topic
		// if err := setupStream(b.natsURL, streamName, subject); err != nil {
		// 	i.err = err
		// 	return
		// }

		msgs, err := b.subscriber.Subscribe(ctx, topic)
		if err != nil {
			i.err = err
			return
		}

		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case m, ok := <-msgs:
					if !ok {
						return
					}
					if err := handler(m); err != nil {
						b.logger.Error(topic, err, nil)

					} else {
						// handler OK -> Ack xác nhận
						_ = m.Ack()
					}
				}
			}

		}()
	})
	if i.err != nil {
		initBrokerSubcribeMap.Delete(topic)
		return i.err
	}

	return nil
}

func (b *natsBus) Close() error {
	if err := b.publisher.Close(); err != nil {
		return err
	}
	return b.subscriber.Close()
}

type initSetupStream struct {
	once sync.Once
	err  error
}

var cachesetupStream sync.Map

func setupStream(natsURL, streamName, subject string) error {
	actually, _ := cachesetupStream.LoadOrStore(fmt.Sprintf("%s/%s@%s", streamName, subject, natsURL), &initSetupStream{})
	init := actually.(*initSetupStream)
	init.once.Do(func() {
		init.err = setupStreamInternal(natsURL, streamName, subject)
	})
	return init.err

}
func setupStreamInternal(natsURL, streamName, subject string) error {
	// Kết nối tới NATS
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return err
	}
	defer nc.Drain()

	// Lấy JetStream context
	js, err := nc.JetStream()
	if err != nil {
		return err
	}

	// Tạo stream nếu chưa tồn tại
	_, err = js.AddStream(&nats.StreamConfig{
		Name:     streamName,
		Subjects: []string{subject},
		Storage:  nats.FileStorage, // hoặc MemoryStorage
		//Durable:  true, //<-- unknown field Durable in struct literal of type "github.com/nats-io/nats.go".StreamConfigcompilerMissingLitField
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		return err
	}

	log.Printf("Stream %s created for subject %s\n", streamName, subject)
	return nil
}
