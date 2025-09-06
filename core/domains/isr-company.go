package domains

import (
	"time"

	"gorm.io/gorm"
)

type InsuranceCompany struct {
	InsuranceCompanyID    string `gorm:"type:uuid;primaryKey"`
	InsuranceCompanyName  string
	InsuranceCompanyImage string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	DeletedAt             gorm.DeletedAt
}
