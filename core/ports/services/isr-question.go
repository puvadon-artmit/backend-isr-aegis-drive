package ports

import "go-hexagonal-architecture/core/models"

type QuestionService interface {
	CreateQuestionService(req models.QuestionResp) error
	GetQuestionsByTypeNameService(typeQuestion string) ([]models.QuestionReq, error)
	GetAllService() ([]models.QuestionReq, error)
	GetAllAdminService() ([]models.QuestionReqAdmin, error)
	UpdatePlanWithMapService(questionID string, updates map[string]interface{}) error
}
