package bx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type service1 interface {
}
type service1Impl struct {
	svc service3
}
type service3 struct {
}

func newService1(s3 service3) service1 {
	return &service1Impl{
		svc: s3,
	}
}

type services struct {
	Svc1 service1
	Svc3 service3
}

func NewServcies() *services {
	s := Wire[services]{}
	s.Provider(newService1, func() service3 {
		return service3{}
	})

	return s.GetPtr()

}
func NewService2() *services {
	return (&Wire[services]{}).WireThenGet(newService1, func() service3 {
		return service3{}
	})
}
func TestServices(t *testing.T) {
	a := NewService2()
	b := NewService2()
	assert.Same(t, a, b)
}
func BenchmarkServices(t *testing.B) {
	var s service1
	t.Run("NewServcies", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s = NewServcies().Svc1
		}

	})
	t.Run("NewServcies2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s = NewService2().Svc1
		}

	})
	t.Run("WireThenGet", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s = (&Wire[services]{}).WireThenGet().Svc1
		}
	})
	t.Log(s)

}

/*
Running tool: C:\Golang\bin\go.exe test -benchmem -run=^$ -bench ^BenchmarkServices$ github.com/vn-go/bx

goos: windows
goarch: amd64
pkg: github.com/vn-go/bx
cpu: 12th Gen Intel(R) Core(TM) i7-12650H
BenchmarkServices-16    	17752592	        65.02 ns/op	      80 B/op	       3 allocs/op
PASS
ok  	github.com/vn-go/bx	2.325s
----
Running tool: C:\Golang\bin\go.exe test -benchmem -run=^$ -bench ^BenchmarkServices$ github.com/vn-go/bx

goos: windows
goarch: amd64
pkg: github.com/vn-go/bx
cpu: 12th Gen Intel(R) Core(TM) i7-12650H
BenchmarkServices/NewServcies-16         	17697548	        64.37 ns/op	      80 B/op	       3 allocs/op
BenchmarkServices/NewServcies2-16        	48912511	        25.36 ns/op	      24 B/op	       1 allocs/op
BenchmarkServices/WireThenGet-16         	51458196	        23.97 ns/op	      24 B/op	       1 allocs/op
PASS
ok  	github.com/vn-go/bx	3.834s

*/
