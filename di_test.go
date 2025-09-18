package bx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type ServiceA struct {
}

func (a *ServiceA) New() *ServiceA {
	return &ServiceA{}
}

type ServiceB struct {
	a ServiceA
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
