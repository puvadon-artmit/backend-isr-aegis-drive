package models

import (
	"time"

	"gorm.io/gorm"
)

type ReviewReq struct {
	Profile    string         `json:"profile"`
	Rating     int            `json:"rating"`
	NameUser   string         `json:"name_user"`
	ReviewText string         `json:"review_text"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `json:"deletedAt"`
	Status     string         `json:"status"`
}
type ReviewReqAdmin struct {
	ReviewID   string         `json:"review_id"`
	Profile    string         `json:"profile"`
	Rating     int            `json:"rating"`
	NameUser   string         `json:"name_user"`
	ReviewText string         `json:"review_text"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `json:"deletedAt"`
	Status     string         `json:"status"`
}

type ReviewResp struct {
	ReviewID   string         `json:"review_id"`
	Profile    string         `json:"profile"`
	Rating     int            `json:"rating"`
	NameUser   string         `json:"name_user"`
	ReviewText string         `json:"review_text"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `json:"deletedAt"`
	Status     string         `json:"status"`
}
