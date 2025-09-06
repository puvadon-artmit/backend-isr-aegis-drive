package domains

import (
	"time"

	"gorm.io/gorm"
)

type Question struct {
	QuestionID   string `gorm:"type:uuid;primaryKey"`
	Panel        string
	Summary      string
	Detail       string
	TypeQuestion string
	UserCreate   string
	UserUpdate   string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}
