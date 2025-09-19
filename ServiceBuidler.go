package bx

import (
	"fmt"
	"reflect"
	"sync"
)

type builder[T any] struct {
	valMap map[reflect.Type]reflect.Value
}
type initSvcBuidler[T any] struct {
	val  *builder[T]
	once sync.Once
}

var cacheSvcBuidler sync.Map

func ServiceBuidler[T any](constructor ...any) *builder[T] {
	a, _ := cacheSvcBuidler.LoadOrStore(reflect.TypeFor[T](), &initSvcBuidler[T]{})
	init := a.(*initSvcBuidler[T])
	init.once.Do(func() {
		ret := &builder[T]{
			valMap: map[reflect.Type]reflect.Value{},
		}

		for i, c := range constructor {
			cv := reflect.ValueOf(c)
			if cv.Kind() != reflect.Func {

				ret.valMap[cv.Type()] = cv
			} else {
				if cv.Type().NumOut() == 0 {
					panic(fmt.Sprintf("arg[%d] must return value", i))
				}
				ret.valMap[cv.Type().Out(0)] = cv
			}
		}
		init.val = ret
	})
	return init.val
}
func (b *builder[T]) Resovle(fn any) T {
	fnVale := reflect.ValueOf(fn)
	if fnVale.Kind() != reflect.Func {
		panic("arg mus be func")
	}
	r, e := b.resovle(fnVale)
	if e != nil {
		panic(e)
	}
	return r.Interface().(T)

}
func (b *builder[T]) resovle(fnVal reflect.Value) (reflect.Value, error) {

	if fnVal.Kind() != reflect.Func {
		return fnVal, nil
	}
	args := make([]reflect.Value, fnVal.Type().NumIn())
	for i := 0; i < fnVal.Type().NumIn(); i++ {

		if fv, ok := b.valMap[fnVal.Type().In(i)]; ok {
			val, err := b.resovle(fv)
			if err != nil {
				return reflect.Value{}, err
			}
			args[i] = val
			// Use iv
		} else {
			panic(fmt.Sprintf("constructor of %s was not provide", fnVal.Type().In(i).String()))
		}

	}
	ret := fnVal.Call(args)
	if len(ret) == 1 {
		return ret[0], nil
	} else {
		if ret[1].Interface() != nil {
			return reflect.Value{}, ret[1].Interface().(error)
		} else {
			return ret[0], nil
		}
	}

}
