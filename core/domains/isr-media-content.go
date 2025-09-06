package domains

import (
	"time"

	"gorm.io/gorm"
)

type MediaContent struct {
	MediaContentID string `gorm:"type:uuid;primaryKey"`
	ContentType    string
	ContentURL     string
	CreatedAt      *time.Time     `json:"created_at"`
	UpdatedAt      *time.Time     `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Status         string
}
