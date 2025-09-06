package ports

import "go-hexagonal-architecture/core/models"

type PermissionService interface {
	CreateRoleService(req models.RoleResp) error
	CreatePermissionService(req models.PermissionResp) error
	CreateComponentRightsService(req models.ComponentRightsResp) error
	GetRolesBySecretCode(secretCode string) ([]models.RoleReq, error)
	GetAllRolesService() ([]models.RoleReq, error)
}
