package bx

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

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
	Publish(ctx context.Context, service any, msg string, data any) error
	Watch(service any, dataType any, msg string, fn func(data any) error)

	Close(service any) error
	CloseAll()
}

type topiceKey struct {
	service any
	typ     reflect.Type
}
type broker struct {
	bus         MessageBus
	prefixTopic string
}
type initCreateStructFromType struct {
	val  reflect.Type
	once sync.Once
}
type initGetTopic struct {
	val  string
	once sync.Once
}

var cacheInitCreateStructFromType sync.Map

func (s *broker) createStructFromType(typ reflect.Type) reflect.Type {
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	a, _ := cacheInitCreateStructFromType.LoadOrStore(typ, &initCreateStructFromType{})
	i := a.(*initCreateStructFromType)
	i.once.Do(func() {
		fields := []reflect.StructField{
			{
				Name: "Msg",
				Type: reflect.TypeOf(""),
			},
			{
				Name: "Data",
				Type: typ,
			},
		}

		// Tạo type struct mới
		i.val = reflect.StructOf(fields)
	})

	return i.val
}

var cacheGetTopic sync.Map

type initBrokerHasKey struct {
	val  string
	once sync.Once
}

var cacheInitBrokerHasKey sync.Map
var cacheRestore map[string]string

func (s *broker) createKeyTopicService(service any, typ reflect.Type) string {
	key := topiceKey{
		service: service,
		typ:     typ,
	}
	a, _ := cacheGetTopic.LoadOrStore(key, &initGetTopic{})
	i := a.(*initGetTopic)
	i.once.Do(func() {
		typOfSvc := reflect.TypeOf(service)
		if typOfSvc.Kind() == reflect.Ptr {
			typOfSvc = typOfSvc.Elem()
		}
		i.val = s.prefixTopic + "://" + typ.String() + "/" + typ.PkgPath() + "@" + typOfSvc.String() + "/" + typOfSvc.PkgPath()
		h := sha1.New()
		h.Write([]byte(i.val))
		i.val = "topic-" + hex.EncodeToString(h.Sum(nil)) // topic- + hash
	})
	return i.val
}

/*
Deserialize to data
@data: value get form msgData
@return:

	@msg (have publsih from Publish(ctx context.Context, service any, msg string, data any) error)
	boolL is success
*/
func (s *broker) msgDeserialize(service any, msgData *message.Message, typ reflect.Type) (any, string, error, bool) {
	//determine type of data

	// get type form cacheInitCreateStructFromType
	if v, ok := cacheInitCreateStructFromType.Load(typ); ok {
		if i, ok := v.(*initCreateStructFromType); ok {
			msgVal := reflect.New(i.val)
			if err := json.Unmarshal(msgData.Payload, msgVal.Interface()); err != nil {
				return nil, "", err, true
			} else {

				retMsg := msgVal.Elem().FieldByName("Msg").String()
				data := msgVal.Elem().FieldByName("Data").Interface()
				return data, retMsg, nil, true

			}
		} else {
			return nil, "", fmt.Errorf("%s was not found form Publis", typ.String()), true
		}

	}
	return nil, "", nil, false
	//a, _ := cacheInitCreateStructFromType.LoadOrStore(typ, &initCreateStructFromType{})

}
func (s *broker) Publish(ctx context.Context, service any, msg string, data any) error {
	typ := reflect.TypeOf(data)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	if typ.String() == "" {
		return fmt.Errorf("type of data must be publish")

	}
	// if typ.Kind() == reflect.Ptr {
	// 	typ = typ.Elem()
	// }
	topic := s.createKeyTopicService(service, typ)
	typMsg := s.createStructFromType(reflect.TypeOf(data))
	msgVal := reflect.New(typMsg)
	msgVal.Elem().FieldByName("Data").Set(reflect.ValueOf(data).Elem())
	msgVal.Elem().FieldByName("Msg").Set(reflect.ValueOf(msg))
	b, err := json.Marshal(msgVal.Elem().Interface()) // serialize struct
	if err != nil {
		return err
	}
	msgSend := message.NewMessage(watermill.NewUUID(), b)
	return s.bus.Publish(ctx, topic, msgSend)
}

type initBrokerServiceWatch struct {
	once   sync.Once
	cancel context.CancelFunc
	ctx    context.Context
	wg     sync.WaitGroup
	topic  string
}

var cacheInitBrokerServiceWatch sync.Map

func (s *broker) Watch(service any, dataType any, msg string, fn func(data any) error) {
	// i.ctx, i.cancel = context.WithCancel(context.Background())
	// i.wg.Add(1)
	typ := reflect.TypeOf(dataType)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	topic := s.createKeyTopicService(service, typ)
	err := s.bus.Subscribe(context.Background(), topic, func(dataMsg *message.Message) error {
		dataType := reflect.TypeOf(dataType)
		if dataType.Kind() == reflect.Ptr {
			dataType = dataType.Elem()
		}
		if data, msgReceiver, err, found := s.msgDeserialize(service, dataMsg, dataType); found {
			if err != nil {
				return err
			}
			if msgReceiver == msg {
				err = fn(data)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
	}

}
func (s *broker) Watch1(service any, dataType any, msg string, fn func(data any) error) {
	a, _ := cacheInitBrokerServiceWatch.LoadOrStore(service, &initBrokerServiceWatch{})
	i := a.(*initBrokerServiceWatch)
	i.once.Do(func() {
		i.ctx, i.cancel = context.WithCancel(context.Background())
		i.wg.Add(1)
		typ := reflect.TypeOf(dataType)
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		i.topic = s.createKeyTopicService(service, typ)
		go func() {
			defer i.wg.Done()

			err := s.bus.Subscribe(i.ctx, i.topic, func(dataMsg *message.Message) error {
				dataType := reflect.TypeOf(dataType)
				if dataType.Kind() == reflect.Ptr {
					dataType = dataType.Elem()
				}
				if data, msgReceiver, err, found := s.msgDeserialize(service, dataMsg, dataType); found {
					if err != nil {
						return err
					}
					if msgReceiver == msg {
						err = fn(data)
						if err != nil {
							return err
						}
					}
				}

				return nil
			})
			if err != nil {
				fmt.Println(err)
			}

		}()
	})

}
func (s *broker) Close(service any) error {
	if v, ok := cacheInitBrokerServiceWatch.Load(service); ok {
		i := v.(*initBrokerServiceWatch)
		if i.cancel != nil {
			i.cancel() // hủy context → goroutine thoát
		}
		i.wg.Wait() // đợi goroutine cleanup xong
	}
	return nil
}
func (s *broker) CloseAll() {
	s.bus.Close()
	cacheInitBrokerServiceWatch.Range(func(_, v any) bool {
		i := v.(*initBrokerServiceWatch)
		if i.cancel != nil {
			i.cancel()
		}
		i.wg.Wait()
		return true
	})
}
func NewBrokerService(prefixTopic string, bus MessageBus) Broker {

	return &broker{
		bus:         bus,
		prefixTopic: prefixTopic,
	}
}
