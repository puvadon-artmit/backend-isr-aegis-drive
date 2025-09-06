package domains

import (
	"time"

	"gorm.io/gorm"
)

type UserQuestion struct {
	UserQuestionID string `gorm:"type:uuid;primaryKey"`
	RealName       string
	PolicyNumber   string
	PhoneNumber    string
	Email          string
	DeteilQuestion string
	CreatedAt      *time.Time     `json:"created_at"`
	UpdatedAt      *time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Status         string
}
