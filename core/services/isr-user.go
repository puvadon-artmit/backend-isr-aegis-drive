package services

import (
	"errors"
	"fmt"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	ports "go-hexagonal-architecture/core/ports/repositories"
	servicesports "go-hexagonal-architecture/core/ports/services"
	"go-hexagonal-architecture/logs"
	"go-hexagonal-architecture/pkg/utils"
	"log"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type userInsuranceService struct {
	userisrRepo ports.UserInsuranceRepository
}

func NewUserInsuranceService(UserisrRepo ports.UserInsuranceRepository) servicesports.UserInsuranceService {
	return &userInsuranceService{userisrRepo: UserisrRepo}
}

func (s *userInsuranceService) CreateUserService(req models.UserResp) error {

	newID := uuid.New()

	encodedPassword := utils.Encode(req.Password)

	domainISR := domains.User{
		UserID:    newID.String(),
		Firstname: req.Firstname,
		Lastname:  req.Lastname,
		Username:  req.Username,
		Email:     req.Email,
		Password:  encodedPassword,
		Status:    req.Status,
	}

	if s.userisrRepo == nil {
		log.Println("UserInsuranceRepo is nil")
		return fmt.Errorf("user repository is not initialized")
	}

	err := s.userisrRepo.CreateUserRepository(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *userInsuranceService) UpdateUserWithMapService(userID string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}

	if password, ok := updates["password"]; ok {
		encodedPassword := utils.Encode(password.(string))
		updates["password"] = encodedPassword
	}

	return s.userisrRepo.UpdateUserWithMap(userID, updates)
}

func (s *userInsuranceService) SignIncookie(dto models.LoginResp) (string, error) {
	user, err := s.userisrRepo.FindByUsername(dto.Username)
	if err != nil {
		return "", errors.New("ชื่อผู้ใช้ไม่ถูกต้อง")
	}

	if user == nil {
		return "", errors.New("ไม่พบผู้ใช้")
	}

	if user.Status == "Disable" {
		return "", errors.New("บัญชีนี้ถูกปิดการใช้งาน")
	}

	if !utils.Compare(dto.Password, user.Password) {
		return "", errors.New("รหัสผ่านไม่ถูกต้อง")
	}

	jwtSecretKey := []byte(viper.GetString("token.secret_key"))
	claims := jwt.MapClaims{
		"user_id":   user.UserID,
		"username":  user.Username,
		"firstname": user.Firstname,
		"lastname":  user.Lastname,
		"status":    user.Status,
		"iat":       time.Now().Unix(),
		"exp":       time.Now().Add(time.Hour * 24).Unix(),
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := jwtToken.SignedString(jwtSecretKey)
	if err != nil {
		return "", errors.New("เกิดข้อผิดพลาดในการเซ็นชื่อ JWT")
	}

	return signedToken, nil
}

func (s *userInsuranceService) GetProfileByCookieId(userID string) (models.UserReq, error) {
	user, err := s.userisrRepo.GetUserByID(userID)
	if err != nil {
		return models.UserReq{}, err
	}

	userReq := models.UserReq{
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Username:  user.Username,
		Email:     user.Email,
		Status:    user.Status,
	}

	var roleInfoList []models.RoleInfo
	for _, role := range user.Role {
		roleInfo := models.RoleInfo{
			Name:       role.RoleName,
			Secretcode: role.Secretcode,
		}
		roleInfoList = append(roleInfoList, roleInfo)
	}
	userReq.RoleName = roleInfoList

	return userReq, nil
}

func (s *userInsuranceService) GetAllUserSevice() ([]models.UserReqAll, error) {
	domainRequests, err := s.userisrRepo.GetAllUser()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all user")
	}

	var requests []models.UserReqAll

	for _, domainRequest := range domainRequests {
		// if domainRequest.Status == "Disable" {
		// 	continue
		// }

		request := models.UserReqAll{
			UserID:    domainRequest.UserID,
			Firstname: domainRequest.Firstname,
			Lastname:  domainRequest.Lastname,
			Username:  domainRequest.Username,
			Email:     domainRequest.Email,
			Status:    domainRequest.Status,
		}
		requests = append(requests, request)
	}

	return requests, nil
}
