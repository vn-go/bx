package bx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type ServiceA struct {
	c IServiceC
}

func (a *ServiceA) New() *ServiceA {
	return &ServiceA{}
}

type ServiceB struct {
	a IServiceA
}

func GetName() string {
	return "X"
}
func (b *ServiceB) New(a ServiceA) *ServiceB {
	return &ServiceB{
		a: a,
	}
}

func TestCallNewService(t *testing.T) {
	s, e := NewService[ServiceB]()
	assert.NoError(t, e)
	assert.NotNil(t, s)
	s2 := (&ServiceB{}).New(*(&ServiceA{}).New())
	assert.NotNil(t, s2)
}
func BenchmarkCallNewService(t *testing.B) {
	t.Run("di", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			NewService[ServiceB]()
		}
	})
	t.Run("di-once", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			NewServiceOnce[ServiceB]()
		}
	})
	t.Run("direct", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			(&ServiceB{}).New(*(&ServiceA{}).New())
		}
	})

}

type IServiceB interface {
}

type IServiceA interface {
}
type IServiceC interface {
}
type ServiceC struct{}

func NewServiceA(c IServiceC) IServiceA {
	return &ServiceA{
		c: c,
	}
}
func TestNewIns(t *testing.T) {

	ret := ServiceBuidler[IServiceB](
		NewServiceA,
		func() IServiceC {
			return &ServiceC{}
		},
	).Resovle(func(a IServiceA) IServiceB {
		return &ServiceB{
			a: a,
		}
	})
	assert.NotNil(t, ret)

}
func BenchmarkNewIn(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ServiceBuidler[IServiceB](
			NewServiceA,
			func() IServiceC {
				return &ServiceC{}
			},
		).Resovle(func(a IServiceA) any {
			return &ServiceB{
				a: a,
			}
		})

	}

}
