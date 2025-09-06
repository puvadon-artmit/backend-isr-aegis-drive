package ports

import "go-hexagonal-architecture/core/models"

type UserQuestionService interface {
	CreateUserQuestion(req models.UserQuestionResp) error
	GetAlUserQuestionSevice() ([]models.UserQuestionReq, error)
	GetTotalUserQuestionsCount() (int64, error)
}
