package ports

import "go-hexagonal-architecture/core/models"

type UserInsuranceService interface {
	CreateUserService(req models.UserResp) error
	SignIncookie(dto models.LoginResp) (string, error)
	GetProfileByCookieId(userID string) (models.UserReq, error)
	GetAllUserSevice() ([]models.UserReqAll, error)
	UpdateUserWithMapService(userID string, updates map[string]interface{}) error
}
