package bx

import (
	"fmt"
	"reflect"
	"sync"
)

// PoolObject is a generic wrapper that manages a sync.Pool for type T.
// You can register initialization (onNew) and cleanup (onDelete) functions
// to control object lifecycle.
type PoolObject[T any] struct{}

// poolHolder stores the actual sync.Pool and lifecycle hooks for type T.
type poolHolder[T any] struct {
	val      sync.Pool      // underlying object pool
	onDelete func(*T) error // optional cleanup hook when returning object
	once     sync.Once      // ensures pool is only initialized once
}

// poolCache stores all pools, keyed by reflect.Type (to differentiate each generic type).
var poolCache sync.Map

// Register initializes the pool for type T with provided hooks:
// - onNew: called when a new object is needed
// - onDelete: called before putting object back into the pool (e.g., reset state)
func (p *PoolObject[T]) Register(onNew func() *T, onDelete func(*T) error) {
	typ := reflect.TypeOf((*T)(nil)) // use pointer-to-T as type key
	a, _ := poolCache.LoadOrStore(typ, &poolHolder[T]{})
	holder := a.(*poolHolder[T])

	// Initialize pool once per type
	holder.once.Do(func() {
		holder.val = sync.Pool{
			New: func() any { return onNew() },
		}
		holder.onDelete = onDelete
	})
}

// Get retrieves an object from the pool for type T.
// If the pool was not registered, it returns an error.
func (p *PoolObject[T]) Get() (*T, error) {
	typ := reflect.TypeOf((*T)(nil))
	if i, ok := poolCache.Load(typ); ok {
		return i.(*poolHolder[T]).val.Get().(*T), nil
	}
	return nil, fmt.Errorf("%s was not registered, please call Register first", typ.String())
}

// Put returns an object to the pool for type T.
// If onDelete is set, it is called before putting the object back.
// If the pool was not registered, it returns an error.
func (p *PoolObject[T]) Put(item *T) error {
	typ := reflect.TypeOf((*T)(nil))
	if i, ok := poolCache.Load(typ); ok {
		holder := i.(*poolHolder[T])
		if holder.onDelete != nil {
			if err := holder.onDelete(item); err != nil {
				return err
			}
		}
		holder.val.Put(item)
		return nil
	}
	return fmt.Errorf("%s was not registered, please call Register first", typ.String())
}
