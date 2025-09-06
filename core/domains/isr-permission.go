package domains

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	RoleID     string         `gorm:"type:uuid;primaryKey" json:"role_id"`
	RoleName   string         `json:"role_name"`
	Secretcode string         `json:"secretcode"`
	CreatedAt  *time.Time     `json:"created_at"`
	UpdatedAt  *time.Time     `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	Permission []Permission   `gorm:"many2many:role_permission"`
}

type Permission struct {
	PermissionID    string            `gorm:"type:uuid;primaryKey" json:"permission_id"`
	PermissionName  string            `json:"permission_name"`
	Description     string            `json:"description"`
	CreatedAt       *time.Time        `json:"created_at"`
	UpdatedAt       *time.Time        `json:"updated_at"`
	DeletedAt       gorm.DeletedAt    `gorm:"index"`
	ComponentRights []ComponentRights `gorm:"many2many:permission_componentrights"`
}

type ComponentRights struct {
	ComponentID   string         `gorm:"type:uuid;primaryKey" json:"component_id"`
	ComponentName string         `json:"component_name"`
	Description   string         `json:"description"`
	CreatedAt     *time.Time     `json:"created_at"`
	UpdatedAt     *time.Time     `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
