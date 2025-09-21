package bx

import (
	"context"
	"strings"
	"sync"

	"github.com/ThreeDotsLabs/watermill/message"
)

type MessageBus interface {
	Publish(ctx context.Context, topic string, msg *message.Message) error
	Subscribe(ctx context.Context, topic string, handler func(msg *message.Message) error) error
	Close() error
}
type msgType struct {
}

var Msg = &msgType{}

type initMessageBus struct {
	val  MessageBus
	err  error
	once sync.Once
}

var cacheMessageBus sync.Map

func (msg *msgType) NewNatsBus(natsURL, queueGroup string) (MessageBus, error) {
	actually, _ := cacheMessageBus.LoadOrStore("NewNatsBus/"+natsURL+"/"+queueGroup, &initMessageBus{})
	init := actually.(*initMessageBus)
	init.once.Do(func() {
		init.val, init.err = newNatsBus(natsURL, queueGroup)
	})
	return init.val, init.err
}

func (msg *msgType) NewRabbitMQBus(amqpURL, exchangeName, queueName string) (MessageBus, error) {
	actually, _ := cacheMessageBus.LoadOrStore("NewRabbitMQBus/"+amqpURL+"/"+exchangeName+"/"+queueName, &initMessageBus{})
	init := actually.(*initMessageBus)
	init.once.Do(func() {
		init.val, init.err = newRabbitMQBus(amqpURL, exchangeName, queueName)
	})
	return init.val, init.err
}

func (msg *msgType) NewKafkaMessageBus(brokers []string) (MessageBus, error) {
	actually, _ := cacheMessageBus.LoadOrStore("NewKafkaMessageBus/"+strings.Join(brokers, ","), &initMessageBus{})
	init := actually.(*initMessageBus)
	init.once.Do(func() {
		init.val, init.err = newKafkaMessageBus(brokers)
	})
	return init.val, init.err
}
func (msg *msgType) NewInMemoryBus() MessageBus {
	actually, _ := cacheMessageBus.LoadOrStore("NewInMemoryBus/", &initMessageBus{})
	init := actually.(*initMessageBus)
	init.once.Do(func() {
		init.val = newInMemoryBus()
	})
	return init.val
}
func (msg *msgType) NewRedisMessage(redisAddr, consumerGroup string) (MessageBus, error) {
	actually, _ := cacheMessageBus.LoadOrStore("NewRedisMessage/"+redisAddr+"/"+consumerGroup, &initMessageBus{})
	init := actually.(*initMessageBus)
	init.once.Do(func() {
		init.val, init.err = newRedisMessageBus(redisAddr, consumerGroup)
	})
	return init.val, init.err
}
