package repositories

import (
	"fmt"
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type PermissionRepositoryDB struct {
	db *gorm.DB
}

func NewPermissionRepositoryDB(db *gorm.DB) ports.PermissionRepository {
	// if err := db.AutoMigrate(&domains.Role{}, &domains.Permission{}, &domains.ComponentRights{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return PermissionRepositoryDB{db: db}
}

func (r PermissionRepositoryDB) CreateRole(role *domains.Role) error {
	if role == nil {
		return fmt.Errorf("role cannot be nil")
	}
	return r.db.Create(role).Error
}

func (r PermissionRepositoryDB) CreatePermission(permission *domains.Permission) error {
	if permission == nil {
		return fmt.Errorf("permission cannot be nil")
	}
	return r.db.Create(permission).Error
}

func (r PermissionRepositoryDB) CreateComponentRights(component *domains.ComponentRights) error {
	if component == nil {
		return fmt.Errorf("component cannot be nil")
	}
	return r.db.Create(component).Error
}

func (r PermissionRepositoryDB) GetAllRoles() ([]domains.Role, error) {
	var roles []domains.Role
	if err := r.db.Preload("Permission").
		Preload("Permission.ComponentRights").Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to get all roles: %v", err)
	}
	return roles, nil
}

func (r PermissionRepositoryDB) GetBySecretCode(secretCode string) ([]domains.Role, error) {
	var roles []domains.Role
	tx := r.db.
		Preload("Permission").
		Preload("Permission.ComponentRights").
		Where("secretcode = ?", secretCode).
		Find(&roles)

	if tx.Error != nil {
		return nil, tx.Error
	}

	return roles, nil
}

func (r PermissionRepositoryDB) GetAllPermissions() ([]domains.Permission, error) {
	var permissions []domains.Permission
	if err := r.db.Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("failed to get all permissions: %v", err)
	}
	return permissions, nil
}

func (r PermissionRepositoryDB) GetAllComponentRights() ([]domains.ComponentRights, error) {
	var components []domains.ComponentRights
	if err := r.db.Find(&components).Error; err != nil {
		return nil, fmt.Errorf("failed to get all component rights: %v", err)
	}
	return components, nil
}
