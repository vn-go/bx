package bx

import (
	"context"
	"sync"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
)

type redisMessageBus struct {
	publisher  *redisstream.Publisher
	subscriber *redisstream.Subscriber
	logger     watermill.LoggerAdapter
}

func newRedisSubscriber(redisAddr string, logger watermill.LoggerAdapter) (*redisstream.Subscriber, error) {
	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   0,
	})
	sub, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client:       client,
		Unmarshaller: redisstream.DefaultMarshallerUnmarshaller{},
	}, logger)
	return sub, err
}
func newRedisPublisher(redisAddr string, logger watermill.LoggerAdapter) (*redisstream.Publisher, error) {
	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   0,
	})

	config := redisstream.PublisherConfig{
		Client: client,

		Marshaller: redisstream.DefaultMarshallerUnmarshaller{},
		//ConsumerGroup: consumerGroup,
	}

	pub, err := redisstream.NewPublisher(config, logger)
	return pub, err
}

func (r *redisMessageBus) Publish(ctx context.Context, topic string, msg *message.Message) error {
	return r.publisher.Publish(topic, msg)
}

type initRedisSubscribe struct {
	once sync.Once

	err error
}

var cacheInitRedisSubscribe sync.Map

func (r *redisMessageBus) Subscribe(ctx context.Context, topic string, handler func(msg *message.Message) error) error {
	a, _ := cacheInitRedisSubscribe.LoadOrStore(topic, &initRedisSubscribe{}) //<-- makesure each topic has go routine fot it self
	i := a.(*initRedisSubscribe)
	i.once.Do(func() {
		messages, err := r.subscriber.Subscribe(ctx, topic)
		if err != nil {
			i.err = err
			return
		}

		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case msg, ok := <-messages:
					if !ok {
						return
					}
					if err := handler(msg); err != nil {
						msg.Nack()
					} else {
						msg.Ack()
					}
				}
			}
		}()

	})
	if i.err != nil {
		cacheInitRedisSubscribe.Delete(topic)
	}
	return i.err
}

func (r *redisMessageBus) Close() error {
	if err := r.publisher.Close(); err != nil {
		return err
	}
	if err := r.subscriber.Close(); err != nil {
		return err
	}
	return nil
}
func newRedisMessageBus(redisAddr string, consumerGroup string) (*redisMessageBus, error) {
	logger := watermill.NewStdLogger(false, false)
	pub, err := newRedisPublisher(redisAddr, logger)
	if err != nil {
		return nil, err
	}

	sub, err := newRedisSubscriber(redisAddr, logger)
	if err != nil {
		return nil, err
	}

	return &redisMessageBus{
		publisher:  pub,
		subscriber: sub,
		logger:     logger,
	}, nil
}
