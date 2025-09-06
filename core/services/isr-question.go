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
	"time"

	"github.com/google/uuid"
)

type QuestionService struct {
	questionRepo ports.QuestionRepository
}

func NewQuestionService(questionRepo ports.QuestionRepository) servicesports.QuestionService {
	return &QuestionService{
		questionRepo: questionRepo,
	}
}

func (s *QuestionService) CreateQuestionService(req models.QuestionResp) error {

	if s.questionRepo == nil {
		log.Println("QuestionRepo is nil")
		return fmt.Errorf("plan insurance repository is not initialized")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainISR := domains.Question{
		QuestionID:   newID.String(),
		Panel:        req.Panel,
		Summary:      req.Summary,
		Detail:       req.Detail,
		TypeQuestion: req.TypeQuestion,
		Status:       req.Status,
		UserCreate:   req.UserCreate,
		UserUpdate:   req.UserUpdate,
		CreatedAt:    req.CreatedAt,
	}

	err := s.questionRepo.CreateQuestion(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance plan: %w", err)
	}

	return nil
}

func (s *QuestionService) GetAllService() ([]models.QuestionReq, error) {
	domainRequests, err := s.questionRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance plans")
	}

	var requests []models.QuestionReq
	for _, domainRequest := range domainRequests {
		request := models.QuestionReq{
			Panel:        domainRequest.Panel,
			Summary:      domainRequest.Summary,
			Detail:       domainRequest.Detail,
			TypeQuestion: domainRequest.TypeQuestion,
			Status:       domainRequest.Status,
			UserCreate:   domainRequest.UserCreate,
			UserUpdate:   domainRequest.UserUpdate,
			CreatedAt:    domainRequest.CreatedAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *QuestionService) GetAllAdminService() ([]models.QuestionReqAdmin, error) {
	domainRequests, err := s.questionRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance plans")
	}

	var requests []models.QuestionReqAdmin
	for _, domainRequest := range domainRequests {
		request := models.QuestionReqAdmin{
			QuestionID:   domainRequest.QuestionID,
			Panel:        domainRequest.Panel,
			Summary:      domainRequest.Summary,
			Detail:       domainRequest.Detail,
			TypeQuestion: domainRequest.TypeQuestion,
			Status:       domainRequest.Status,
			UserCreate:   domainRequest.UserCreate,
			UserUpdate:   domainRequest.UserUpdate,
			CreatedAt:    domainRequest.CreatedAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *QuestionService) GetQuestionsByTypeNameService(typeQuestion string) ([]models.QuestionReq, error) {
	Questions, err := s.questionRepo.GetQuestionByType(typeQuestion)
	if err != nil {
		return nil, err
	}

	var requests []models.QuestionReq
	for _, Question := range Questions {
		if Question.Status == "Disable" {
			continue
		}

		request := models.QuestionReq{
			Panel:        Question.Panel,
			Summary:      Question.Summary,
			Detail:       Question.Detail,
			TypeQuestion: Question.TypeQuestion,
			Status:       Question.Status,
			UserCreate:   Question.UserCreate,
			UserUpdate:   Question.UserUpdate,
			CreatedAt:    Question.CreatedAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *QuestionService) UpdatePlanWithMapService(questionID string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}
	return s.questionRepo.UpdateQuestionWithMap(questionID, updates)
}
