package bx

import (
	"errors"
	"reflect"
	"sync"
)

type oneCallItem[T any] struct {
	Val T
	Err error
}

type initOnceCall[T any] struct {
	Once sync.Once
	Item oneCallItem[T] // struct trực tiếp, không dùng *pointer
}

var cacheOnceCall sync.Map // map[reflect.Type]*initOnceCall[T]
type oneCallKey struct {
	serviceType reflect.Type
	typ         reflect.Type
	funcName    string
}

func OnceCallDelete[TService any, TResult any](fnName string) {
	key := oneCallKey{
		serviceType: reflect.TypeFor[TService](),
		funcName:    fnName,
		typ:         reflect.TypeFor[TResult](),
	}
	cacheOnceCall.Delete(key)
}
func OnceCall[TService any, TResult any](fnName string, fn func() (TResult, error)) (TResult, error) {
	serviceType := reflect.TypeFor[TService]()
	if serviceType.Kind() != reflect.Struct {
		var zero TResult
		return zero, errors.New("serviceInstance arg of OnceCall must be struct or pointer to struct")
	}

	// key là reflect.Type, không cần build string -> tránh alloc
	key := oneCallKey{
		serviceType: serviceType,
		funcName:    fnName,
		typ:         reflect.TypeFor[TResult](),
	}
	actual, _ := cacheOnceCall.LoadOrStore(key, &initOnceCall[TResult]{})
	onceCall := actual.(*initOnceCall[TResult])

	onceCall.Once.Do(func() {
		onceCall.Item.Val, onceCall.Item.Err = fn()
	})
	if onceCall.Item.Err != nil {
		cacheOnceCall.Delete(key)
	}

	return onceCall.Item.Val, onceCall.Item.Err
}
