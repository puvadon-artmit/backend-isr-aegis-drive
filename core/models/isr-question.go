package models

import (
	"time"

	"gorm.io/gorm"
)

type QuestionResp struct {
	QuestionID   string         `json:"question_id"`
	Panel        string         `json:"panel"`
	Summary      string         `json:"summary"`
	Detail       string         `json:"detail"`
	TypeQuestion string         `json:"type_question"`
	UserCreate   string         `json:"user_create"`
	UserUpdate   string         `json:"user_update"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}

type QuestionReq struct {
	Panel        string         `json:"panel"`
	Summary      string         `json:"summary"`
	Detail       string         `json:"detail"`
	TypeQuestion string         `json:"type_question"`
	UserCreate   string         `json:"user_create"`
	UserUpdate   string         `json:"user_update"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}

type QuestionReqAdmin struct {
	QuestionID   string         `json:"question_id"`
	Panel        string         `json:"panel"`
	Summary      string         `json:"summary"`
	Detail       string         `json:"detail"`
	TypeQuestion string         `json:"type_question"`
	UserCreate   string         `json:"user_create"`
	UserUpdate   string         `json:"user_update"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}
