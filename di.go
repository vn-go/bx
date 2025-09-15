package bx

// import (
// 	"fmt"
// 	"reflect"
// 	"strings"
// 	"sync"
// )

// type initOnce struct {
// 	val  reflect.Value
// 	err  error
// 	once sync.Once
// }

// var cachOnce sync.Map

// type InjectOnce[TService any] struct {
// }

// func (inj *InjectOnce[TService]) Init() (*TService, error) {
// 	return Once[TService]()
// }
// func Once[TService any]() (*TService, error) {
// 	actually, _ := cachOnce.LoadOrStore(reflect.TypeFor[TService](), &initOnce{})
// 	item := actually.(*initOnce)
// 	item.once.Do(func() {

// 		ptrType := reflect.TypeFor[*TService]()
// 		for i := 0; i < ptrType.NumMethod(); i++ {
// 			if ptrType.Method(i).Name == "New" {
// 				item.val, item.err = injector.resolve(ptrType.Method(i))
// 				return

// 			}
// 		}
// 		item.err = fmt.Errorf("%s.New was not found", reflect.TypeFor[*TService]().String())
// 	})
// 	if item.err != nil {
// 		return nil, item.err
// 	}
// 	return item.val.Interface().(*TService), nil
// }

// var mapTypeAndNewMethod = map[reflect.Type]reflect.Method{}

// func New[TService any]() (*TService, error) {
// 	if mt, ok := mapTypeAndNewMethod[reflect.TypeFor[TService]()]; ok {
// 		val, err := injector.resolve(mt)
// 		if err != nil {
// 			return nil, err
// 		}
// 		return val.Interface().(*TService), nil
// 	}
// 	if mt, found := injector.findNewMethod(reflect.TypeFor[TService]()); found {
// 		mapTypeAndNewMethod[reflect.TypeFor[TService]()] = mt
// 		val, err := injector.resolve(mt)
// 		if err != nil {
// 			return nil, err
// 		}
// 		return val.Interface().(*TService), nil
// 	}

// 	return nil, fmt.Errorf("%s.New was not found", reflect.TypeFor[*TService]().String())
// }

// type injectResolver struct {
// 	injectOncePkgPath    string
// 	injectOncePrefixName string
// }

// var injector = &injectResolver{
// 	injectOncePkgPath:    reflect.TypeFor[InjectOnce[any]]().PkgPath(),
// 	injectOncePrefixName: strings.Split(reflect.TypeFor[InjectOnce[any]]().Name(), "[")[0] + "[",
// }

// type initFindNewMethod struct {
// 	val   reflect.Method
// 	found bool
// 	once  sync.Once
// }

// var cacheFindNewMethod sync.Map

// func (injector *injectResolver) findNewMethod(typ reflect.Type) (reflect.Method, bool) {
// 	key := typ.PkgPath() + "/" + typ.String()
// 	actually, _ := cacheFindNewMethod.LoadOrStore(key, &initFindNewMethod{})
// 	init := actually.(*initFindNewMethod)
// 	init.once.Do(func() {
// 		if typ.Kind() != reflect.Ptr {
// 			typ = reflect.PointerTo(typ)
// 		}

// 		for i := 0; i < typ.NumMethod(); i++ {
// 			if typ.Method(i).Name == "New" {
// 				init.val = typ.Method(i)
// 				init.found = true
// 				return
// 			}
// 		}
// 	})
// 	return init.val, init.found

// }
// func (injector *injectResolver) resolveOnce(typ reflect.Type) (reflect.Value, error) {
// 	//val := reflect.ValueOf(typ)
// 	fieldVal := typ.FieldByIndex([]int{0})
// 	fieldValType := fieldVal.Type
// 	if mt, found := injector.findNewMethod(fieldValType); found {
// 		valuaOfField, err := injector.resolve(mt)
// 		if err != nil {
// 			return reflect.Value{}, err
// 		}
// 		return valuaOfField, nil
// 	}
// 	return reflect.Value{}, fmt.Errorf("%s.New was not found", fieldValType.String())
// }

// type initNewOnceArgs struct {
// 	val  reflect.Value
// 	once sync.Once
// }

// var cacheInitNewOnceArgs sync.Map
// var mapResolverArgs = map[string]reflect.Value{}

// func (injector *injectResolver) resolve(mt reflect.Method) (reflect.Value, error) {
// 	// var err error
// 	argsValues := make([]reflect.Value, mt.Type.NumIn())
// 	argsValues[0] = reflect.New(mt.Type.In(0).Elem())
// 	for i := 1; i < mt.Type.NumIn(); i++ {
// 		argType := mt.Type.In(i)
// 		if argType.Kind() == reflect.Ptr {
// 			argType = argType.Elem()

// 		}
// 		if injector.injectOncePkgPath == argType.PkgPath() && strings.HasPrefix(argType.Name(), injector.injectOncePrefixName) {
// 			key := mt.Type.In(0).Elem().String() + "/" + mt.Name + "/" + fmt.Sprintf("%d", i)
// 			if val, ok := mapResolverArgs[key]; ok {
// 				argsValues[i] = val
// 			} else {
// 				actually, _ := cacheInitNewOnceArgs.LoadOrStore(key, &initNewOnceArgs{})
// 				init := actually.(*initNewOnceArgs)
// 				init.once.Do(func() {
// 					if mt.Type.In(i).Kind() == reflect.Ptr {
// 						init.val = reflect.New(mt.Type.In(i).Elem())
// 					} else {
// 						init.val = reflect.New(mt.Type.In(i)).Elem()
// 					}
// 					mapResolverArgs[key] = init.val
// 				})
// 				argsValues[i] = init.val
// 			}

// 		} else {
// 			if mt.Type.In(i).Kind() == reflect.Ptr {
// 				argsValues[i] = reflect.New(mt.Type.In(i).Elem())
// 			} else {
// 				argsValues[i] = reflect.New(mt.Type.In(i)).Elem()
// 			}
// 		}

// 	}
// 	r := mt.Func.Call(argsValues)
// 	if len(r) == 1 {
// 		if r[0].Interface() != nil {
// 			return reflect.Value{}, r[0].Interface().(error)
// 		}
// 	}
// 	return argsValues[0], nil

// }

// var mapDiCache map[reflect.Type]reflect.Value = map[reflect.Type]reflect.Value{}

// type initAddService struct {
// 	once sync.Once
// }

// var cacheMapDiCache sync.Map

// func AddService[TService any](fn func() (*TService, error)) {
// 	typ := reflect.TypeFor[TService]()
// 	actually, _ := cacheMapDiCache.LoadOrStore(typ, &initAddService{})
// 	init := actually.(*initAddService)
// 	init.once.Do(func() {
// 		mapDiCache[reflect.TypeFor[TService]()] = reflect.ValueOf(fn)
// 	})

// }
// func GetService[TService any]() (*TService, error) {
// 	typ := reflect.TypeFor[TService]()
// 	if fn, ok := mapDiCache[typ]; ok {
// 		r := fn.Call([]reflect.Value{})
// 		if r[1].Interface() != nil {
// 			return nil, r[1].Interface().(error)
// 		} else {
// 			return r[0].Interface().(*TService), nil
// 		}
// 	}
// 	return nil, fmt.Errorf("%s was not Add, please call AddService[%s]", typ.String(), typ.String())
// }

// type intGetServiceOnce struct {
// 	val  interface{}
// 	err  error
// 	once sync.Once
// }

// var cacheGetServiceOnce sync.Map

// func GetServiceOnce[TService any]() (*TService, error) {
// 	typ := reflect.TypeFor[TService]()
// 	actually, _ := cacheGetServiceOnce.LoadOrStore(typ, &intGetServiceOnce{})
// 	init := actually.(*intGetServiceOnce)
// 	init.once.Do(func() {
// 		if fn, ok := mapDiCache[typ]; ok {
// 			r := fn.Call([]reflect.Value{})
// 			if r[1].Interface() != nil {
// 				init.err = r[1].Interface().(error)
// 			} else {
// 				init.val = r[0].Interface()
// 			}
// 		} else {
// 			init.err = fmt.Errorf("%s was not Add, please call AddService[%s]", typ.String(), typ.String())
// 		}
// 	})
// 	if init.err != nil {
// 		return nil, init.err
// 	}
// 	return init.val.(*TService), nil
// }
