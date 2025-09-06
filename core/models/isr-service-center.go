package models

import (
	"time"

	"gorm.io/gorm"
)

type ServiceCenterResp struct {
	ServiceCenterID   string         `json:"service_center_id"`
	ServiceCenterName string         `json:"service_center_name"`
	TypeRepair        string         `json:"type_repair"`
	Address           string         `json:"address"`
	Location          string         `json:"location"`
	BusinessHours     string         `json:"business_hours"`
	PhoneNumber       string         `json:"phone_number"`
	Status            string         `json:"status"`
	CreateBy          string         `json:"create_by"`
	UpdateBy          string         `json:"update_by"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at"`
}

type ServiceCenterReq struct {
	ServiceCenterName string         `json:"service_center_name"`
	TypeRepair        string         `json:"type_repair"`
	Address           string         `json:"address"`
	Location          string         `json:"location"`
	BusinessHours     string         `json:"business_hours"`
	PhoneNumber       string         `json:"phone_number"`
	Status            string         `json:"status"`
	CreateBy          string         `json:"create_by"`
	UpdateBy          string         `json:"update_by"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at"`
}

type ServiceCenterAdminReq struct {
	ServiceCenterID   string         `json:"service_center_id"`
	ServiceCenterName string         `json:"service_center_name"`
	TypeRepair        string         `json:"type_repair"`
	Address           string         `json:"address"`
	Location          string         `json:"location"`
	BusinessHours     string         `json:"business_hours"`
	PhoneNumber       string         `json:"phone_number"`
	Status            string         `json:"status"`
	CreateBy          string         `json:"create_by"`
	UpdateBy          string         `json:"update_by"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at"`
}
