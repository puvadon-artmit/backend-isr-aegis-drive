package ports

import "go-hexagonal-architecture/core/domains"

type QuestionRepository interface {
	CreateQuestion(Question *domains.Question) error
	GetQuestionByType(articleType string) ([]domains.Question, error)
	GetAll() ([]domains.Question, error)
	UpdateQuestionWithMap(questionID string, updates map[string]interface{}) error
}
