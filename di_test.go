package bx

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

var aServicePool = sync.Pool{
	New: func() any {
		return new(AService)
	},
}

func GetAService() *AService {
	svc := aServicePool.Get().(*AService)
	svc.Code = "" // reset nếu cần
	return svc
}

func PutAService(svc *AService) {
	// reset state trước khi đưa vào pool
	svc.Code = ""
	aServicePool.Put(svc)
}

type AService struct {
	Code string
	b    *BService
}
type BService struct {
}

func init() {
	AddService(func() (*AService, error) {
		bS, err := GetServiceOnce[BService]()
		if err != nil {
			return nil, err
		}
		return &AService{
			b: bS,
		}, nil
	})
	AddService(func() (*BService, error) {
		return &BService{}, nil
	})
}
func (b *BService) New() error {

	return nil
}
func (a *AService) New() error {

	return nil
}
func TestCreateOnce(t *testing.T) {
	a, err := Once[AService]()
	assert.NoError(t, err)
	assert.Equal(t, "12345", a.Code)
}
func TestCreateNew(t *testing.T) {
	a, err := New[AService]()
	assert.NoError(t, err)
	assert.Equal(t, "12345", a.Code)
}
func BenchmarkCreate(t *testing.B) {
	t.Run("NewOnce", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			Once[AService]()

		}
	})
	t.Run("New", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			New[AService]()

		}
	})

}
func BenchmarkCreateNew(t *testing.B) {
	for i := 0; i < t.N; i++ {
		a, err := New[AService]()
		assert.NoError(t, err)
		assert.Equal(t, "12345", a.Code)
	}
}
func TestGetService(t *testing.T) {
	AddService(func() (*AService, error) {
		return &AService{}, nil
	})
	svc, err := GetService[AService]()
	assert.NoError(t, err)
	assert.NotEmpty(t, svc)
}
func BenchmarkGetService(t *testing.B) {

	t.Run("New", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			New[AService]()

		}
	})
	t.Run("GET", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			GetService[AService]()

		}
	})
	t.Run("GET-ONCE", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			GetServiceOnce[AService]()

		}
	})
	t.Run("Direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = &AService{}

		}
	})

}
