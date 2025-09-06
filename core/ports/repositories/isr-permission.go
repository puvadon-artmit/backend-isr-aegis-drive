package ports

import "go-hexagonal-architecture/core/domains"

type PermissionRepository interface {
	CreateRole(role *domains.Role) error
	CreatePermission(permission *domains.Permission) error
	CreateComponentRights(component *domains.ComponentRights) error
	GetBySecretCode(secretCode string) ([]domains.Role, error)
	GetAllRoles() ([]domains.Role, error)
}
