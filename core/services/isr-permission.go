package services

import (
	"fmt"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	ports "go-hexagonal-architecture/core/ports/repositories"
	servicesports "go-hexagonal-architecture/core/ports/services"
	"go-hexagonal-architecture/logs"
	"log"

	"github.com/google/uuid"
)

type userPermissionService struct {
	permissionRepo ports.PermissionRepository
}

func NewUserPermissionService(permissionRepo ports.PermissionRepository) servicesports.PermissionService {
	return &userPermissionService{permissionRepo: permissionRepo}
}

func (s *userPermissionService) CreateRoleService(req models.RoleResp) error {
	newID := uuid.New()
	SecretcodeID := uuid.New()

	domainISR := domains.Role{
		RoleID:     newID.String(),
		RoleName:   req.RoleName,
		Secretcode: SecretcodeID.String(),
		CreatedAt:  req.CreatedAt,
	}

	if s.permissionRepo == nil {
		log.Println("RoleResp is nil")
		return fmt.Errorf("user repository is not initialized")
	}

	err := s.permissionRepo.CreateRole(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create role: %w", err)
	}

	return nil
}

func (s *userPermissionService) CreatePermissionService(req models.PermissionResp) error {
	newID := uuid.New()

	domainISR := domains.Permission{
		PermissionID:   newID.String(),
		PermissionName: req.PermissionName,
		Description:    req.Description,
		CreatedAt:      req.CreatedAt,
	}

	if s.permissionRepo == nil {
		log.Println("PermissionResp is nil")
		return fmt.Errorf("user repository is not initialized")
	}

	err := s.permissionRepo.CreatePermission(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create permission: %w", err)
	}

	return nil
}

func (s *userPermissionService) CreateComponentRightsService(req models.ComponentRightsResp) error {
	newID := uuid.New()

	domainISR := domains.ComponentRights{
		ComponentID:   newID.String(),
		ComponentName: req.ComponentName,
		Description:   req.Description,
		CreatedAt:     req.CreatedAt,
	}

	if s.permissionRepo == nil {
		log.Println("ComponentRightsResp is nil")
		return fmt.Errorf("user repository is not initialized")
	}

	err := s.permissionRepo.CreateComponentRights(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create component rights: %w", err)
	}

	return nil
}

func (s *userPermissionService) GetRolesBySecretCode(secretCode string) ([]models.RoleReq, error) {
	roles, err := s.permissionRepo.GetBySecretCode(secretCode)
	if err != nil {
		return nil, err
	}

	var roleResponses []models.RoleReq
	for _, role := range roles {
		permissions := mapPermissions(role.Permission)

		roleResponses = append(roleResponses, models.RoleReq{
			RoleID:      role.RoleID,
			RoleName:    role.RoleName,
			Secretcode:  role.Secretcode,
			CreatedAt:   role.CreatedAt,
			Permissions: permissions,
		})
	}

	return roleResponses, nil
}

func mapComponentRights(components []domains.ComponentRights) []models.ComponentRightsResp {
	var resps []models.ComponentRightsResp
	for _, component := range components {
		resps = append(resps, models.ComponentRightsResp{
			ComponentID:   component.ComponentID,
			ComponentName: component.ComponentName,
			Description:   component.Description,
			CreatedAt:     component.CreatedAt,
		})
	}
	return resps
}

func mapPermissions(permissions []domains.Permission) []models.PermissionResp {
	var resps []models.PermissionResp
	for _, permission := range permissions {
		resps = append(resps, models.PermissionResp{
			PermissionID:    permission.PermissionID,
			PermissionName:  permission.PermissionName,
			Description:     permission.Description,
			CreatedAt:       permission.CreatedAt,
			ComponentRights: mapComponentRights(permission.ComponentRights),
		})
	}
	return resps
}

func (s *userPermissionService) GetAllRolesService() ([]models.RoleReq, error) {
	roles, err := s.permissionRepo.GetAllRoles()
	if err != nil {
		return nil, err
	}

	var roleResponses []models.RoleReq
	for _, role := range roles {
		permissions := mapPermissions(role.Permission)

		roleResponses = append(roleResponses, models.RoleReq{
			RoleID:      role.RoleID,
			RoleName:    role.RoleName,
			Secretcode:  role.Secretcode,
			CreatedAt:   role.CreatedAt,
			Permissions: permissions,
		})
	}

	return roleResponses, nil
}
