package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type UserQuestionRepositoryDB struct {
	db *gorm.DB
}

func NewUserQuestionRepositoryDB(db *gorm.DB) ports.UserQuestionRepository {
	// if err := db.AutoMigrate(&domains.UserQuestion{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return UserQuestionRepositoryDB{db: db}
}

func (r UserQuestionRepositoryDB) CreateUserQuestion(userQuestion *domains.UserQuestion) error {
	return r.db.Create(&userQuestion).Error
}

func (r UserQuestionRepositoryDB) GetAllUserQuestions() ([]domains.UserQuestion, error) {
	var userQuestions []domains.UserQuestion
	return userQuestions, r.db.Find(&userQuestions).Error
}

func (r UserQuestionRepositoryDB) CountAllUserQuestions() (int64, error) {
	var count int64
	tx := r.db.Model(&domains.UserQuestion{}).Count(&count)
	if tx.Error != nil {
		return 0, tx.Error
	}
	return count, nil
}
