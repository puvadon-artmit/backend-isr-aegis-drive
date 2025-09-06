package models

import (
	"time"

	"gorm.io/gorm"
)

type UserQuestionReq struct {
	UserQuestionID string         `json:"user_question_id"`
	RealName       string         `json:"real_name"`
	PolicyNumber   string         `json:"policy_number"`
	PhoneNumber    string         `json:"phone_number"`
	Email          string         `json:"email"`
	DeteilQuestion string         `json:"deteil_question"`
	CreatedAt      *time.Time     `json:"created_at"`
	UpdatedAt      *time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Status         string
}

type UserQuestionResp struct {
	UserQuestionID string         `json:"user_question_id"`
	RealName       string         `json:"real_name"`
	PolicyNumber   string         `json:"policy_number"`
	PhoneNumber    string         `json:"phone_number"`
	Email          string         `json:"email"`
	DeteilQuestion string         `json:"deteil_question"`
	CreatedAt      *time.Time     `json:"created_at"`
	UpdatedAt      *time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Status         string
}
