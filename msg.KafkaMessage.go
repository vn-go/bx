package bx

import (
	"context"
	"sync"

	//"github.com/Shopify/sarama"
	"github.com/Shopify/sarama"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v2/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
)

type KafkaMessageBus struct {
	publisher  *kafka.Publisher
	subscriber *kafka.Subscriber
	logger     watermill.LoggerAdapter
}

func newKafkaMessageBus(brokers []string) (*KafkaMessageBus, error) {
	logger := watermill.NewStdLogger(false, false)

	pub, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:   brokers,
			Marshaler: kafka.DefaultMarshaler{},
		},
		logger,
	)
	if err != nil {
		return nil, err
	}

	sub, err := kafka.NewSubscriber(
		kafka.SubscriberConfig{
			Brokers:                brokers,
			Unmarshaler:            kafka.DefaultMarshaler{},
			ConsumerGroup:          "my-consumer-group",
			InitializeTopicDetails: &sarama.TopicDetail{NumPartitions: 1, ReplicationFactor: 1},
		},
		logger,
	)
	if err != nil {
		return nil, err
	}

	return &KafkaMessageBus{
		publisher:  pub,
		subscriber: sub,
		logger:     logger,
	}, nil
}

func (k *KafkaMessageBus) Publish(ctx context.Context, topic string, msg *message.Message) error {
	return k.publisher.Publish(topic, msg)
}

type initKafkaMessageBusSubscribe struct {
	once   sync.Once
	err    error
	cancel context.CancelFunc
	ctx    context.Context
}

var cacheInitKafkaMessageBusSubscribe sync.Map

func (k *KafkaMessageBus) Subscribe(ctx context.Context, topic string, handler func(msg *message.Message) error) error {
	a, _ := cacheInitKafkaMessageBusSubscribe.LoadOrStore(topic, &initKafkaMessageBusSubscribe{})
	i := a.(*initKafkaMessageBusSubscribe)

	// Sử dụng sync.Once để đảm bảo chỉ có một goroutine lắng nghe được tạo
	i.once.Do(func() {
		// Subscribe một lần duy nhất
		messages, err := k.subscriber.Subscribe(ctx, topic)
		if err != nil {
			i.err = err // Lưu lỗi để trả về cho người gọi
			return
		}

		// Khởi động goroutine xử lý tin nhắn
		go func() {
			defer k.logger.Info("subscriber for topic "+topic+" stopped", nil)

			for {
				select {
				case msg, ok := <-messages:
					if !ok {
						// Kênh tin nhắn bị đóng, thoát
						return
					}
					if err := handler(msg); err != nil {
						k.logger.Error("handler error", err, nil)
						msg.Nack()
					} else {
						msg.Ack()
					}
				case <-ctx.Done():
					// Context bị hủy, thoát một cách an toàn
					return
				}
			}
		}()
	})

	if i.err != nil {
		cacheInitKafkaMessageBusSubscribe.Delete(topic)
		return i.err
	}

	return nil
}
func (k *KafkaMessageBus) Subscribe1(ctx context.Context, topic string, handler func(msg *message.Message) error) error {
	a, _ := cacheInitKafkaMessageBusSubscribe.LoadOrStore(topic, &initKafkaMessageBusSubscribe{})
	i := a.(*initKafkaMessageBusSubscribe)
	subCtx, cancel := context.WithCancel(ctx)
	i.ctx, i.cancel = subCtx, cancel
	// messages, _ := k.subscriber.Subscribe(subCtx, topic)
	i.once.Do(func() {

		go func() { //ROI VAO DAY XU LY , SAU DO KG DOC LAI NUA
			subCtx, cancel := context.WithCancel(context.Background())
			defer cancel()
			for {
				messages, err := k.subscriber.Subscribe(subCtx, topic)
				if err != nil {
					k.logger.Error("cannot subscribe", err, nil)
					return
				}
				for msg := range messages {
					if err := handler(msg); err != nil {
						k.logger.Error("handler error", err, nil)
						msg.Nack()
					} else {
						msg.Ack()
					}
				}
			}

		}()
	})

	if i.err != nil {
		cacheInitKafkaMessageBusSubscribe.Delete(topic)
		return i.err
	}
	return nil
}

//	func (k *KafkaMessageBus) Close() error {
//		if err := k.publisher.Close(); err != nil {
//			return err
//		}
//		return k.subscriber.Close()
//	}
func (r *KafkaMessageBus) Close() error {
	if err := r.publisher.Close(); err != nil {
		return err
	}
	if err := r.subscriber.Close(); err != nil {
		return err
	}
	return nil
}
