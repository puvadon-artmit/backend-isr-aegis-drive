package models

import (
	"time"

	"gorm.io/gorm"
)

type Brand_CarReq struct {
	BrandName  string
	BrandImage string
	CreatedAt  string
	UpdatedAt  string
	DeletedAt  string
	TypeCar    string
}

type Brand_CarResp struct {
	BrandID    string
	BrandName  string
	BrandImage string
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
	DeletedAt  gorm.DeletedAt
	TypeCar    string
}
