package domains

import (
	"time"

	"gorm.io/gorm"
)

type Review struct {
	ReviewID   string `gorm:"type:uuid;primaryKey"`
	Rating     int
	Profile    string
	NameUser   string
	ReviewText string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt
	Status     string
}
