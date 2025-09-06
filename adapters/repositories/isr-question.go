package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type QuestionRepositoryDB struct {
	db *gorm.DB
}

func NewQuestionRepositoryDB(db *gorm.DB) ports.QuestionRepository {
	// if err := db.AutoMigrate(&domains.Question{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return QuestionRepositoryDB{db: db}
}

func (r QuestionRepositoryDB) CreateQuestion(Question *domains.Question) error {
	return r.db.Create(&Question).Error
}

func (r QuestionRepositoryDB) GetAll() ([]domains.Question, error) {
	isr := []domains.Question{}
	tx := r.db.Find(&isr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return isr, nil
}

func (r QuestionRepositoryDB) GetQuestionByType(articleType string) ([]domains.Question, error) {
	var Question []domains.Question
	tx := r.db.Where("type_question = ?", articleType).Find(&Question)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return Question, nil
}

func (r QuestionRepositoryDB) UpdateQuestionWithMap(questionID string, updates map[string]interface{}) error {
	return r.db.Model(&domains.Question{}).
		Where("question_id = ?", questionID).
		Updates(updates).
		Error
}
