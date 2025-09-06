package domains

import (
	"time"

	"gorm.io/gorm"
)

type ServiceCenter struct {
	ServiceCenterID   string `gorm:"type:uuid;primaryKey"`
	ServiceCenterName string `json:"service_center_name"`
	TypeRepair        string `json:"type_repair"`
	Address           string `json:"address"`
	Location          string `json:"location"`
	BusinessHours     string `json:"business_hours"`
	PhoneNumber       string `json:"phone_number"`
	Status            string `json:"status"`
	CreateBy          string
	UpdateBy          string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt
}
