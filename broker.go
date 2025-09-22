package bx

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
)

type MsgItem struct {
	data any
	ack  bool
}

func (m *MsgItem) Ack() {
	m.ack = true
}
func (m *MsgItem) Nack() {
	m.ack = false
}
func MessageGetData[T any](msg *MsgItem) *T {
	var ret *T
	if r, ok := msg.data.(T); ok {
		return &r
	}
	return ret

}

type Broker interface {
	// some service in app inform to others (even same process)
	// This service is make contact chanel form server to server
	//
	// Example:
	// Service userManager infor to Auth service user was delete
	// 1- At service Auth func Wathc already start by call
	// 				and call Watch(app.authSvc,func(msg,data) error { // listen the other service command
	//
	//          })
	// 2 - call app.brokers.Publish(context.Background(),&Auth{},"user/delete",struct{UserId:....})
	// Heed: app is a struct including all services in fields of app

	//Publish message to Broker
	//@service: which service send info
	//@msg: example insert/user. update/user,...
	//@data: ant
	Publish(ctx context.Context, msg string, data any) error
	Subcribe(msg string, dataType any, fn func(ctx context.Context, msg *MsgItem) error) error
	CreateTopic(msg string, data any) string
	Close(service any) error
	CloseAll()
}

type broker struct {
	Bus         MessageBus
	PrefixTopic string
}

func (b *broker) CreateTopic(msg string, data any) string {
	typ := reflect.TypeOf(data)
	if _, ok := data.(reflect.Type); ok {
		typ = data.(reflect.Type)
	}

	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return fmt.Sprintf("%s/%s/%s", b.PrefixTopic, msg, typ.String())
}
func (b *broker) Publish(ctx context.Context, msg string, data any) error {
	topic := b.CreateTopic(msg, data)
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return b.Bus.Publish(ctx, topic, message.NewMessage(uuid.NewString(), payload))
}

type initBrokerSubcribe struct {
	once sync.Once
	err  error
}

var initBrokerSubcribeMap sync.Map

func (b *broker) Subcribe(msg string, dataType any, fn func(ctx context.Context, msgItem *MsgItem) error) error {
	topic := b.CreateTopic(msg, dataType)

	a, _ := initBrokerSubcribeMap.LoadOrStore(topic, &initBrokerSubcribe{})
	i := a.(*initBrokerSubcribe)
	i.once.Do(func() {
		ctx := context.Background()
		i.err = b.Bus.Subscribe(context.Background(), topic, func(msg *message.Message) error {

			typ := reflect.TypeOf(dataType)
			if _, ok := dataType.(reflect.Type); ok {
				typ = dataType.(reflect.Type)
			}
			if typ.Kind() == reflect.Ptr {
				typ = typ.Elem()
			}
			val := reflect.New(typ)

			err := json.Unmarshal(msg.Payload, val.Interface())
			if err != nil {
				return err
			} else {
				item := MsgItem{
					data: val.Interface(),
				}
				err := fn(ctx, &item)
				if err != nil {
					return err
				} else {
					if item.ack {
						msg.Ack()
					} else {
						msg.Nack()
					}
					return nil

				}

			}
		})
	})
	if i.err != nil {
		initBrokerSubcribeMap.Delete(topic)
		return i.err
	}
	return nil
}
func (s *broker) Close(service any) error {
	return s.Bus.Close()
	// if v, ok := cacheInitBrokerServiceWatch.Load(service); ok {
	// 	i := v.(*initBrokerServiceWatch)
	// 	if i.cancel != nil {
	// 		i.cancel() // hủy context → goroutine thoát
	// 	}
	// 	i.wg.Wait() // đợi goroutine cleanup xong
	// }
	// return nil
}
func (s *broker) CloseAll() {
	s.Bus.Close()
	// cacheInitBrokerServiceWatch.Range(func(_, v any) bool {
	// 	i := v.(*initBrokerServiceWatch)
	// 	if i.cancel != nil {
	// 		i.cancel()
	// 	}
	// 	i.wg.Wait()
	// 	return true
	// })
}
func NewBrokerService(prefixTopic string, bus MessageBus) Broker {

	return &broker{
		Bus:         bus,
		PrefixTopic: prefixTopic,
	}
}
