package ports

import "go-hexagonal-architecture/core/domains"

type UserInsuranceRepository interface {
	CreateUserRepository(User *domains.User) error
	FindByUsername(username string) (*domains.User, error)
	GetUserByID(userID string) (domains.User, error)
	GetAllUser() ([]domains.User, error)
	UpdateUserWithMap(userID string, updates map[string]interface{}) error
}
