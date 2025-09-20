package bx

import (
	"fmt"
	"reflect"
	"sync"
)

type initFindNewMethodOfAny struct {
	mt    reflect.Method
	found bool
	once  sync.Once
}

var cacheInitFindNewMethodOfAny sync.Map

func findNewMethod(typ reflect.Type) (reflect.Method, bool) {
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	actually, _ := cacheInitFindNewMethodOfAny.LoadOrStore(typ, &initFindNewMethodOfAny{})
	init := actually.(*initFindNewMethodOfAny)
	init.once.Do(func() {
		pte := reflect.PointerTo(typ)
		for i := 0; i < pte.NumMethod(); i++ {
			mt := pte.Method(i)
			if mt.Name == "New" {
				init.mt = mt
				init.found = true
			}
		}

	})
	return init.mt, init.found

}
func zero[T any]() *T {
	var ret *T
	return ret
}
func resolveNewMethod(mt reflect.Method) ([]reflect.Value, error) {
	args := make([]reflect.Value, mt.Type.NumIn())
	args[0] = reflect.New(mt.Type.In(0).Elem())
	for i := 1; i < mt.Type.NumIn(); i++ {
		if nMt, ok := findNewMethod(mt.Type.In(i)); ok {
			mtValue, err := resolveNewMethod(nMt)
			if err != nil {
				return []reflect.Value{}, err
			}
			if len(mtValue) == 2 {
				if err, ok := mtValue[1].Interface().(error); ok {
					return []reflect.Value{}, err
				}
			}
			if mt.Type.In(i).Kind() == reflect.Ptr {
				args[i] = mtValue[0]
			} else {
				args[i] = mtValue[0].Elem()
			}

		} else {
			return []reflect.Value{}, fmt.Errorf("(*%s) New(...) (*%s,errr) was not foud", mt.Type.In(i).String(), mt.Type.In(i).String())
		}
	}
	return mt.Func.Call(args), nil

}
func NewService[T any]() (*T, error) {
	typ := reflect.TypeFor[T]()
	if mt, ok := findNewMethod(reflect.TypeFor[T]()); ok {
		mtValue, err := resolveNewMethod(mt)
		if err != nil {
			return zero[T](), err
		}
		if len(mtValue) == 2 {
			if err, ok := mtValue[1].Interface().(error); ok {
				return zero[T](), err
			}
		}
		return mtValue[0].Interface().(*T), nil

	} else {
		return zero[T](), fmt.Errorf("(*%s) New(...) (*%s,errr) was not foud", typ.String(), typ.String())
	}
}

type initNewServiceOnce[T any] struct {
	val  *T
	err  error
	once sync.Once
}

var cacheInitNewServiceOnce sync.Map

func NewServiceOnce[T any]() (*T, error) {
	typ := reflect.TypeFor[T]()
	a, _ := cacheInitNewServiceOnce.LoadOrStore(typ, &initNewServiceOnce[T]{})
	i := a.(*initNewServiceOnce[T])
	i.once.Do(func() {
		i.val, i.err = NewService[T]()
	})
	return i.val, i.err
}
func NewIns[T any](fn func() (T, error)) (T, error) {
	return fn()

}
func IsNull[T any](val *T, defVal T) T {
	if val != nil {
		return *val
	} else {
		return defVal
	}
}
