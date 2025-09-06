package ports

import "go-hexagonal-architecture/core/domains"

type UserQuestionRepository interface {
	CreateUserQuestion(userQuestion *domains.UserQuestion) error
	GetAllUserQuestions() ([]domains.UserQuestion, error)
	CountAllUserQuestions() (int64, error)
}
