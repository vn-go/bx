package bx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// func (c *Container[T]) Init(fn func(container *T)) {
// 	initStore[reflect.TypeFor[T]()] = reflect.ValueOf(fn)
// 	cacheContainer[reflect.TypeOf(*c)] = reflect.TypeFor[T]()
// }

type UserRepo interface {
	GetUserById(userId string) any
}
type UserService interface {
	GetUser(userId string) any
}
type UserRepoSql struct {
	Tanant string
}

func (u *UserRepoSql) GetUserById(userId string) any {
	return &struct {
		UserId   string
		Username string
	}{
		UserId:   userId,
		Username: "Mock test user",
	}
}

type UserServiceSql struct {
	userRepo UserRepo
}

func (u *UserServiceSql) GetUser(userId string) any {
	return u.userRepo.GetUserById(userId)
}

type CoreService struct {
	Container[CoreService]
	userRepo        Depen[UserRepo, CoreService]
	userRepoOnce    Once[UserRepo, CoreService]
	userRepoOnlyOne OnlyOnce[UserRepo]
	Code            string
	//userRepo2 Inject[UserRepo]
}

func (c *CoreService) New() {
	c.userRepo.Resolve(func() (UserRepo, error) {
		return &UserRepoSql{}, nil
	})
	c.userRepoOnce.Resolve(func() (UserRepo, error) {
		return &UserRepoSql{}, nil
	})
	c.userRepoOnlyOne.Resolve(func() (UserRepo, error) {
		return &UserRepoSql{}, nil
	})
}

type C2 struct {
	Container[C2]
	CoreService
}

func (c *C2) New() {
	c.CoreService.New()
	c.userRepo.Resolve(func() (UserRepo, error) {
		return &UserRepoSql{}, nil
	})

}
func TestConatiner(t *testing.T) {
	//x1 := (&CoreService{}).Get()
	// cc := (&CoreService{}).Get()
	x, y := (&CoreService{}).Get().userRepo.Get()
	c, _ := (&CoreService{}).NewAndSetValue(func(c *CoreService) error {
		c.Code = "AAA"
		return nil
	})
	x1, _ := c.userRepoOnce.Get()
	x2, _ := (&CoreService{}).userRepoOnce.Get()
	assert.NoError(t, y)
	t.Log(x)
	assert.Same(t, x1, x2)

}
func BenchmarkContainer(t *testing.B) {
	t.Run("New instance", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			(&CoreService{}).Get().userRepo.Get()

		}
	})
	t.Run("One call one instance", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			(&CoreService{}).Get().userRepoOnce.Get()

		}
	})
	t.Run("Singleton", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			(&CoreService{}).Get().userRepoOnlyOne.Get()

		}
	})
	t.Run("New Container", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			c, _ := (&CoreService{}).NewAndSetValue(func(c *CoreService) error {
				c.Code = "AAA"
				return nil
			})
			c.Get().userRepo.Get()

		}
	})
	t.Run("New Container and onlyone", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			c, _ := (&CoreService{}).NewAndSetValue(func(c *CoreService) error {
				c.Code = "AAA"
				return nil
			})
			c.Get().userRepoOnlyOne.Get()

		}
	})
	t.Run("New Container and onlyone 2", func(t *testing.B) {
		for i := 0; i < t.N; i++ {
			c, _ := (&CoreService{}).NewAndSetValue(func(c *CoreService) error {

				return nil
			})
			c.Get().userRepoOnce.Get()

		}
	})
}
