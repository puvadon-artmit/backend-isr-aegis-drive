package models

import (
	"time"
)

type RoleResp struct {
	RoleID      string           `json:"role_id"`
	RoleName    string           `json:"role_name"`
	Secretcode  string           `json:"secretcode"`
	CreatedAt   *time.Time       `json:"created_at"`
	Permissions []PermissionResp `json:"permissions"`
}

type RoleReq struct {
	RoleID      string           `json:"role_id"`
	RoleName    string           `json:"role_name"`
	Secretcode  string           `json:"secretcode"`
	CreatedAt   *time.Time       `json:"created_at"`
	Permissions []PermissionResp `json:"permissions"`
}

type PermissionResp struct {
	PermissionID    string                `json:"permission_id"`
	PermissionName  string                `json:"permission_name"`
	Description     string                `json:"description"`
	CreatedAt       *time.Time            `json:"created_at"`
	ComponentRights []ComponentRightsResp `json:"component_rights"`
}

type PermissionReq struct {
	PermissionID    string                `json:"permission_id"`
	PermissionName  string                `json:"permission_name"`
	Description     string                `json:"description"`
	CreatedAt       *time.Time            `json:"created_at"`
	ComponentRights []ComponentRightsResp `json:"component_rights"`
}

type ComponentRightsResp struct {
	ComponentID   string     `json:"component_id"`
	ComponentName string     `json:"component_name"`
	Description   string     `json:"description"`
	CreatedAt     *time.Time `json:"created_at"`
}

type ComponentRightsReq struct {
	ComponentID   string     `json:"component_id"`
	ComponentName string     `json:"component_name"`
	Description   string     `json:"description"`
	CreatedAt     *time.Time `json:"created_at"`
}
