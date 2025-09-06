package services

import (
	"errors"
	"fmt"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	ports "go-hexagonal-architecture/core/ports/repositories"
	servicesports "go-hexagonal-architecture/core/ports/services"
	"go-hexagonal-architecture/logs"
	"log"

	"github.com/google/uuid"
)

type userUserQuestionService struct {
	userQuestionRepo ports.UserQuestionRepository
}

func NewUserUserQuestionService(userQuestionRepo ports.UserQuestionRepository) servicesports.UserQuestionService {
	return &userUserQuestionService{userQuestionRepo: userQuestionRepo}
}

func (s *userUserQuestionService) CreateUserQuestion(req models.UserQuestionResp) error {
	newID := uuid.New()

	domainISR := domains.UserQuestion{
		UserQuestionID: newID.String(),
		RealName:       req.RealName,
		PolicyNumber:   req.PolicyNumber,
		PhoneNumber:    req.PhoneNumber,
		Email:          req.Email,
		DeteilQuestion: req.DeteilQuestion,
		Status:         "Activate",
	}

	if s.userQuestionRepo == nil {
		log.Println("UserQuestionRepo is nil")
		return fmt.Errorf("user repository is not initialized")
	}

	err := s.userQuestionRepo.CreateUserQuestion(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create user question: %w", err)
	}

	return nil
}

func (s *userUserQuestionService) GetAlUserQuestionSevice() ([]models.UserQuestionReq, error) {
	domainRequests, err := s.userQuestionRepo.GetAllUserQuestions()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all")
	}

	var requests []models.UserQuestionReq

	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "Disable" {
			continue
		}

		request := models.UserQuestionReq{
			UserQuestionID: domainRequest.UserQuestionID,
			RealName:       domainRequest.RealName,
			PolicyNumber:   domainRequest.PolicyNumber,
			PhoneNumber:    domainRequest.PhoneNumber,
			Email:          domainRequest.Email,
			DeteilQuestion: domainRequest.DeteilQuestion,
			Status:         domainRequest.Status,
			CreatedAt:      domainRequest.CreatedAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *userUserQuestionService) GetTotalUserQuestionsCount() (int64, error) {
	count, err := s.userQuestionRepo.CountAllUserQuestions()
	if err != nil {
		logs.Error(err)
		return 0, fmt.Errorf("failed to count user questions: %w", err)
	}
	return count, nil
}
