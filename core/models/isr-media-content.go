package models

import (
	"time"

	"gorm.io/gorm"
)

type MediaContentReq struct {
	MediaContentID string         `json:"media_content_id"`
	ContentType    string         `json:"content_type"`
	ContentURL     string         `json:"content_url"`
	ContentPath    string         `json:"content_path"`
	CreatedAt      *time.Time     `json:"created_at"`
	UpdatedAt      *time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Status         string         `json:"status"`
}

type MediaContentResp struct {
	MediaContentID string         `json:"media_content_id"`
	ContentType    string         `json:"content_type"`
	ContentURL     string         `json:"content_url"`
	CreatedAt      *time.Time     `json:"created_at"`
	UpdatedAt      *time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Status         string         `json:"status"`
}
