package bx

import (
	"fmt"
	"reflect"
	"sync"
)

type initContainerGet[T any] struct {
	val  *T
	once sync.Once
}

var cacheContainerGet sync.Map
var mapContainerGet map[reflect.Type]any = map[reflect.Type]any{}

type Container[T any] struct {
	Error error
}

type initFindNewFunc struct {
	val   reflect.Method
	found bool
	once  sync.Once
}

var cacheInitFindNewFunc sync.Map
var mapTypeAndNewFn map[reflect.Type]reflect.Method = map[reflect.Type]reflect.Method{}

func findNewFunc(typ reflect.Type) (reflect.Method, bool) {
	t := typ
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if r, ok := mapTypeAndNewFn[t]; ok {
		return r, true
	}
	actually, _ := cacheInitFindNewFunc.LoadOrStore(t, &initFindNewFunc{})
	init := actually.(*initFindNewFunc)
	init.once.Do(func() {
		if typ.Kind() != reflect.Ptr {
			typ = reflect.PointerTo(typ)
		}
		for i := 0; i < typ.NumMethod(); i++ {
			if typ.Method(i).Name == "New" {
				init.found = true
				init.val = typ.Method(i)
				mapTypeAndNewFn[t] = init.val
				return
			}
		}
		init.found = false

	})
	return init.val, init.found

}
func (c *Container[T]) NewAndSetValue(fn func(c *T) error) (*T, error) {
	typ := reflect.TypeFor[T]()

	if fnVal, ok := mapTypeAndNewFn[typ]; ok {
		cVal := reflect.New(reflect.TypeFor[T]())

		fnVal.Func.Call([]reflect.Value{cVal})
		err := fn(cVal.Interface().(*T))
		if err != nil {
			return zeroOf[*T](), err
		}
		return cVal.Interface().(*T), nil
	}

	if fnVal, ok := findNewFunc(typ); ok {

		cVal := reflect.New(reflect.TypeFor[T]())

		fnVal.Func.Call([]reflect.Value{cVal})
		err := fn(cVal.Interface().(*T))
		if err != nil {
			return zeroOf[*T](), err
		}
		return cVal.Interface().(*T), nil

	} else {
		return zeroOf[*T](), fmt.Errorf("func(*%s) New() was not found", typ.String())

	}

}

func (c *Container[T]) Get() *T {
	typ := reflect.TypeFor[T]()
	if val, ok := mapContainerGet[typ]; ok {
		return val.(*T)
	}
	actually, _ := cacheContainerGet.LoadOrStore(typ, &initContainerGet[T]{})
	init := actually.(*initContainerGet[T])
	init.once.Do(func() {
		if fnVal, ok := findNewFunc(typ); ok {

			cVal := reflect.New(reflect.TypeFor[T]())

			fnVal.Func.Call([]reflect.Value{cVal})
			init.val = cVal.Interface().(*T)
			mapContainerGet[typ] = cVal.Interface()
		} else {
			panic(fmt.Sprintf("func(*%s) New() was not found", typ.String()))
		}
	})
	return init.val
}

type Depen[T any, TContainer any] struct {
}
type depKey struct {
	typ, container reflect.Type
}

var cacheDepenInit map[depKey]reflect.Value = map[depKey]reflect.Value{}

type initResolveDepen struct {
	once sync.Once
}

var cacheInitResolveDepen sync.Map

func (d *Depen[T, TContainer]) Resolve(fn func() (T, error)) {
	key := depKey{typ: reflect.TypeFor[T](), container: reflect.TypeFor[TContainer]()}
	a, _ := cacheInitResolveDepen.LoadOrStore(key, &initResolveDepen{})
	i := a.(*initResolveDepen)
	i.once.Do(func() {
		cacheDepenInit[key] = reflect.ValueOf(fn)
	})

}
func zeroOf[T any]() (t T) {
	return // tự động trả về zero value của T
}
func (d *Depen[T, TContainer]) Get() (T, error) {
	if fn, ok := cacheDepenInit[depKey{typ: reflect.TypeFor[T](), container: reflect.TypeFor[TContainer]()}]; ok {
		ret := fn.Call([]reflect.Value{})
		if ret[1].Interface() != nil {
			return zeroOf[T](), ret[1].Interface().(error)
		} else {
			return ret[0].Interface().(T), nil
		}

	} else {
		return zeroOf[T](), fmt.Errorf("can not init %s,please call %s.Resolve in %s.New", reflect.TypeFor[TContainer]().String(), reflect.TypeFor[T]().String(), reflect.TypeFor[TContainer]().String())
	}
}

type Once[T any, TContainer any] struct {
}

var cacheOnceInit map[onceKey]reflect.Value = map[onceKey]reflect.Value{}

type onceKey struct {
	typ, container reflect.Type
}
type intOnceResolve struct {
	once sync.Once
}

var cacheIntOnceResolve sync.Map

func (d *Once[T, TContainer]) Resolve(fn func() (T, error)) {

	key := onceKey{typ: reflect.TypeFor[TContainer](), container: reflect.TypeFor[T]()}
	a, _ := cacheIntOnceResolve.LoadOrStore(key, &intOnceResolve{})
	i := a.(*intOnceResolve)
	i.once.Do(func() {
		cacheOnceInit[key] = reflect.ValueOf(fn)
	})

}

type initOnceGet[T any] struct {
	val  T
	err  error
	once sync.Once
}

var cacheInitOnceGet sync.Map
var mapOnceInstance map[onceKey]reflect.Value = map[onceKey]reflect.Value{}

func (d *Once[T, TContainer]) Get() (T, error) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	typContainer := reflect.TypeFor[TContainer]()
	key := onceKey{typ: reflect.TypeFor[TContainer](), container: reflect.TypeFor[T]()}
	if ret, ok := mapOnceInstance[onceKey{typ: reflect.TypeFor[TContainer](), container: reflect.TypeFor[T]()}]; ok {
		return ret.Interface().(T), nil
	}
	actually, _ := cacheInitOnceGet.LoadOrStore(key, &initOnceGet[T]{})
	init := actually.(*initOnceGet[T])
	init.once.Do(func() {
		if fn, ok := cacheOnceInit[key]; ok {
			//containerVal := reflect.ValueOf((&Container[TContainer]{}).Get())
			ret := fn.Call([]reflect.Value{})
			if ret[1].Interface() != nil {
				init.val = zeroOf[T]()
				init.err = ret[1].Interface().(error)
			} else {
				mapOnceInstance[key] = ret[0]
				init.val = ret[0].Interface().(T)
				init.err = nil

			}

		} else {
			init.val = zeroOf[T]()
			init.err = fmt.Errorf("can not init %s,please call %s.Resolve in %s.New", typ.String(), typ.String(), typContainer.String())

		}
	})
	return init.val, init.err

}

type OnlyOnce[T any] struct {
}

var mapOnlyOnceFn map[reflect.Type]reflect.Value = map[reflect.Type]reflect.Value{}

type initOnlyOne struct {
	val  any
	err  error
	once sync.Once
}

var cacheInitOnlyOne sync.Map
var mapOnlyOneInstance map[reflect.Type]any = map[reflect.Type]any{}

func (d *OnlyOnce[T]) Get() (T, error) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	if ret, ok := mapOnlyOneInstance[typ]; ok {
		return ret.(T), nil
	}
	actually, _ := cacheInitOnlyOne.LoadOrStore(typ, &initOnlyOne{})
	init := actually.(*initOnlyOne)
	init.once.Do(func() {
		if fn, ok := mapOnlyOnceFn[typ]; ok {
			r := fn.Call([]reflect.Value{})
			if r[1].Interface() != nil {
				init.err = r[1].Interface().(error)
			} else {
				init.val = r[0].Interface()
				mapOnlyOneInstance[typ] = init.val
			}
		} else {
			init.err = fmt.Errorf("please call %s.resolve", typ.String())
		}
	})
	if init.err != nil {
		return zeroOf[T](), init.err
	}
	return init.val.(T), init.err

}

type initOnlyResolve struct {
	once sync.Once
}

var cacheInitOnlyResolve sync.Map

func (d *OnlyOnce[T]) Resolve(fn func() (T, error)) {
	a, _ := cacheInitOnlyResolve.LoadOrStore(reflect.TypeFor[T](), &initOnlyResolve{})
	i := a.(*initOnlyResolve)
	i.once.Do(func() {
		typ := reflect.TypeFor[T]()
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		mapOnlyOnceFn[typ] = reflect.ValueOf(fn)
	})

}
