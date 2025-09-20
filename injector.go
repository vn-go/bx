package bx

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"sync"
)

type ctorKey struct {
	masterType reflect.Type
	ctorType   reflect.Type
}

func (c *ctorKey) String() string {
	return c.masterType.String() + "/" + c.ctorType.String()
}

var diCtorsMap map[ctorKey]reflect.Value = make(map[ctorKey]reflect.Value)
var cacheResolevValue map[ctorKey]reflect.Value = make(map[ctorKey]reflect.Value)

type Wire[T any] struct {
	Error error
}
type initDiProvider[T any] struct {
	val  Wire[T]
	once sync.Once
}

var cacheInitDiProvider sync.Map

func (d *Wire[T]) Provider(ctors ...any) *Wire[T] {
	a, _ := cacheInitDiProvider.LoadOrStore(reflect.TypeFor[T](), &initDiProvider[T]{})
	i := a.(*initDiProvider[T])
	i.once.Do(func() {
		i.val = Wire[T]{}
		i.val.provider(ctors...)

	})
	return d

}

func (d *Wire[T]) provider(ctors ...any) {

	for i, ctor := range ctors {
		fnVal := reflect.ValueOf(ctor)
		if fnVal.Kind() != reflect.Func {
			panic(fmt.Sprintf("arg %d must be func", i))
		}
		if fnVal.Type().NumOut() == 0 {
			panic(fmt.Sprintf("arg %d must be func and must return instance of object", i))
		}
		typ := fnVal.Type().Out(0)
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}

		key := ctorKey{
			masterType: reflect.TypeFor[T](),
			ctorType:   typ,
		}

		diCtorsMap[key] = fnVal

	}
}

type initDiGet[T any] struct {
	val  T
	once sync.Once
}

var cacheInitDIGet sync.Map

type resolveMethodError struct {
	typ reflect.Type
	err error
	msg string
}

func (e *resolveMethodError) Error() string {
	msg := ""
	if next, ok := e.err.(*resolveMethodError); ok {
		msg += e.typ.String() + "<-" + next.Error()
		return msg + e.msg
	}
	if e.err != nil {
		return " " + e.msg + e.err.Error()
	} else {
		return e.msg
	}

}

type initResolveMethod struct {
	val  reflect.Value
	err  error
	once sync.Once
}

var cacheInitResolveMethod sync.Map

func (d *Wire[T]) resolveMethod(key ctorKey, fn reflect.Value) (reflect.Value, error) {
	a, _ := cacheInitResolveMethod.LoadOrStore(key, &initResolveMethod{})
	i := a.(*initResolveMethod)
	i.once.Do(func() {
		i.val, i.err = d.resolveMethodNoCache(key, fn)
	})
	return i.val, i.err
}
func (d *Wire[T]) resolveMethodNoCache(key ctorKey, fn reflect.Value) (reflect.Value, error) {

	args := make([]reflect.Value, fn.Type().NumIn())
	masterType := reflect.TypeFor[T]()
	for i := 0; i < fn.Type().NumIn(); i++ {
		typ := fn.Type().In(i)
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		key := ctorKey{
			masterType: masterType,
			ctorType:   typ,
		}

		if fnOfTyp, ok := diCtorsMap[key]; ok {
			r, err := d.resolveMethod(key, fnOfTyp)
			if err != nil {
				if ex, ok := err.(*resolveMethodError); ok {
					return reflect.Value{}, &resolveMethodError{
						typ: typ,
						err: ex,
					}
				}
				panic(err)
			}
			if r.Kind() == reflect.Ptr && fn.Type().In(i).Kind() == reflect.Struct {
				args[i] = r.Elem()
			} else {
				args[i] = r
			}

		} else {
			pc := fn.Pointer()
			// từ PC -> runtime.Func
			funcInfo := runtime.FuncForPC(pc)
			if funcInfo != nil {
				fmt.Println("Function name:", funcInfo.Name())
			}
			retErr := &resolveMethodError{
				typ: typ,
				msg: fmt.Sprintf("inject args[%d] of func %s,inject constructor of %s was not found", i, funcInfo.Name(), typ.String()),
			}
			return reflect.Value{}, retErr

		}
	}
	r := fn.Call(args)
	if len(r) == 2 {
		if r[1].Interface() != nil {
			if ex, ok := r[1].Interface().(error); ok {
				return reflect.Value{}, ex
			}
		} else {
			return r[0], nil
		}
	} else {
		return r[0], nil
	}
	return reflect.Value{}, errors.New("invalid constructor")

}
func (d *Wire[T]) Get() T {
	typ := reflect.TypeFor[T]()
	a, _ := cacheInitDIGet.LoadOrStore(typ, &initDiGet[T]{})
	i := a.(*initDiGet[T])
	masterType := reflect.TypeFor[T]()
	i.once.Do(func() {
		typVal := reflect.New(typ)
		ptrTyp := reflect.TypeFor[*T]()
		for i := 0; i < ptrTyp.NumMethod(); i++ {
			if ptrTyp.Method(i).Name == "New" {
				ptrTyp.Method(i).Func.Call([]reflect.Value{typVal})
			}
		}
		for i := 0; i < typVal.Elem().NumField(); i++ {
			field := typVal.Elem().Field(i)
			ft := field.Type()
			if ft.Kind() == reflect.Ptr {
				ft = ft.Elem()
			}

			key := ctorKey{
				masterType: masterType,
				ctorType:   ft,
			}
			if val, ok := cacheResolevValue[key]; ok {
				field.Set(val)
			} else {
				if fn, ok := diCtorsMap[key]; ok {
					val, err := d.resolveMethod(key, fn)
					if err != nil {
						msgErr := err.Error()
						errMsg := fmt.Sprintf("constructor of field %s of %s is error :\n%s", typ.Field(i).Name, typ.String(), msgErr)
						panic(errMsg)
					}
					field.Set(val)
					cacheResolevValue[key] = val
				}
			}

		}
		i.val = typVal.Elem().Interface().(T)
	})
	return i.val
}
func (d *Wire[T]) GetPtr() *T {
	ret := d.Get()
	return &ret
}

type initWireThenGet[T any] struct {
	val  *T
	once sync.Once
}

var cacheInitWireThenGet sync.Map

func (d *Wire[T]) WireThenGet(ctors ...any) *T {
	a, _ := cacheContainerGet.LoadOrStore(reflect.TypeFor[T](), &initWireThenGet[T]{})
	i := a.(*initWireThenGet[T])
	i.once.Do(func() {
		d.provider(ctors...)
		ret := d.Get()
		i.val = &ret
	})
	return i.val
}
