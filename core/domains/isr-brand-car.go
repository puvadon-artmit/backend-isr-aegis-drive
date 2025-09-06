package domains

import (
	"time"

	"gorm.io/gorm"
)

type Brand_Car struct {
	BrandID    string `gorm:"type:uuid;primaryKey"`
	BrandName  string
	BrandImage string
	CreatedAt  *time.Time     `json:"created_at"`
	UpdatedAt  *time.Time     `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	TypeCar    string
}
