package bx

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
)

type builder[T any] struct {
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
		ret := &builder[T]{}
		Provider(constructor...)
		init.val = ret
	})
	return init.val
}
func (b *builder[T]) Resovle(fn any) T {
	fnVale := reflect.ValueOf(fn)
	if fnVale.Kind() != reflect.Func {
		panic("arg must be func")
	}
	r, e := resovleConstructor(fnVale)
	if e != nil {
		panic(e)
	}
	return r.Interface().(T)

}
func resovleConstructor(fnVal reflect.Value) (reflect.Value, error) {

	if fnVal.Kind() != reflect.Func {
		return fnVal, nil
	}
	args := make([]reflect.Value, fnVal.Type().NumIn())
	for i := 0; i < fnVal.Type().NumIn(); i++ {

		if fv, ok := getConstructor(fnVal.Type().In(i)); ok {
			val, err := resovleConstructor(fv)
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

var injectorMap sync.Map

type initAddConstructor struct {
	once sync.Once
	val  reflect.Value
}

var cacheInitAddConstructor sync.Map

func addConstructor(constructor any) error {
	cv := reflect.ValueOf(constructor)
	var typ reflect.Type
	if cv.Kind() != reflect.Func {
		typ = cv.Type()

	} else {
		if cv.Type().NumOut() == 0 {
			return errors.New("constructor func mus return value")

		}
		typ = cv.Type().Out(0)
	}
	a, _ := cacheInitAddConstructor.LoadOrStore(typ, &initAddConstructor{})
	i := a.(*initAddConstructor)
	i.once.Do(func() {
		i.val = cv
	})
	return nil

}

func getConstructor(typ reflect.Type) (reflect.Value, bool) {
	if val, ok := cacheInitAddConstructor.Load(typ); ok {
		return val.(*initAddConstructor).val, true
	} else {
		return reflect.Value{}, false
	}
}
func Provider(constructors ...any) {
	for i, x := range constructors {
		if err := addConstructor(x); err != nil {
			panic(fmt.Sprintf("arg %d err:%s", i, err.Error()))
		}
	}
}

type initGetService[T any] struct {
	val  T
	once sync.Once
}

var cacheInitGetService sync.Map

func GetService[T any]() T {
	a, _ := cacheInitGetService.LoadOrStore(reflect.TypeFor[T](), &initGetService[T]{})
	i := a.(*initGetService[T])
	var err error
	i.once.Do(func() {
		if retFn, ok := getConstructor(reflect.TypeFor[T]()); ok {
			ret, err := resovleConstructor(retFn)
			if err != nil {
				return
			}
			i.val = ret.Interface().(T)
		} else {
			err = fmt.Errorf("constructor of %s was not provide", reflect.TypeFor[T]().String())
		}
	})
	if err != nil {
		panic(err)
	}
	return i.val

}
