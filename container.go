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

//var cacheContainer map[reflect.Type]reflect.Type = map[reflect.Type]reflect.Type{}

func findNewFunc(typ reflect.Type) (reflect.Method, bool) {
	if typ.Kind() != reflect.Ptr {
		typ = reflect.PointerTo(typ)
	}
	for i := 0; i < typ.NumMethod(); i++ {
		if typ.Method(i).Name == "New" {
			return typ.Method(i), true
		}
	}
	return reflect.Method{}, false
}
func (c *Container[T]) NewAndSetValue(fn func(c *T) error) (*T, error) {
	typ := reflect.TypeFor[T]()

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

// var injectPkgPath string = reflect.TypeFor[Inject[any]]().PkgPath()
// var injectPrefixName string = strings.Split(reflect.TypeFor[Inject[any]]().Name(), "[")[0] + "["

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

var cacheDepenInit map[string]reflect.Value = map[string]reflect.Value{}

func (d *Depen[T, TContainer]) Resolve(fn func() (T, error)) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	typContainer := reflect.TypeFor[TContainer]()
	key := fmt.Sprintf("%s.%s@%s.%s", typ.PkgPath(), typ.String(), typContainer.PkgPath(), typContainer.String())
	cacheDepenInit[key] = reflect.ValueOf(fn)

}
func zeroOf[T any]() (t T) {
	return // tự động trả về zero value của T
}
func (d *Depen[T, TContainer]) Get() (T, error) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	typContainer := reflect.TypeFor[TContainer]()
	key := fmt.Sprintf("%s.%s@%s.%s", typ.PkgPath(), typ.String(), typContainer.PkgPath(), typContainer.String())
	if fn, ok := cacheDepenInit[key]; ok {
		//containerVal := reflect.ValueOf((&Container[TContainer]{}).Get())
		ret := fn.Call([]reflect.Value{})
		if ret[1].Interface() != nil {
			return zeroOf[T](), ret[1].Interface().(error)
		} else {
			return ret[0].Interface().(T), nil
		}

	} else {
		return zeroOf[T](), fmt.Errorf("can not init %s,please call %s.Resolve in %s.New", typ.String(), typ.String(), typContainer.String())
	}
}

type Once[T any, TContainer any] struct {
}

var cacheOnceInit map[string]reflect.Value = map[string]reflect.Value{}

func (d *Once[T, TContainer]) Resolve(fn func() (T, error)) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	typContainer := reflect.TypeFor[TContainer]()
	key := fmt.Sprintf("%s.%s@%s.%s", typ.PkgPath(), typ.String(), typContainer.PkgPath(), typContainer.String())
	cacheOnceInit[key] = reflect.ValueOf(fn)

}

type initOnceGet[T any] struct {
	val  T
	err  error
	once sync.Once
}

var cacheInitOnceGet sync.Map
var mapOnceInstance map[string]reflect.Value = map[string]reflect.Value{}

func (d *Once[T, TContainer]) Get() (T, error) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	typContainer := reflect.TypeFor[TContainer]()
	key := fmt.Sprintf("%s.%s@%s.%s", typ.PkgPath(), typ.String(), typContainer.PkgPath(), typContainer.String())
	if ret, ok := mapOnceInstance[key]; ok {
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

func (d *OnlyOnce[T]) Resolve(fn func() (T, error)) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	mapOnlyOnceFn[typ] = reflect.ValueOf(fn)

}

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
