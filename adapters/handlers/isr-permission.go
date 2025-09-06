package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type PermissionHandler struct {
	PermissionSrv services.PermissionService
}

func NewPermissionHandler(insSrv services.PermissionService) *PermissionHandler {
	return &PermissionHandler{PermissionSrv: insSrv}
}

func (h *PermissionHandler) CreateRoleHandler(c *fiber.Ctx) error {
	var req models.RoleResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.PermissionSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.PermissionSrv.CreateRoleService(req)
	if err != nil {
		log.Println("Error creating role :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create role",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "role created successfully",
	})
}

func (h *PermissionHandler) CreatePermissionHandler(c *fiber.Ctx) error {
	var req models.PermissionResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.PermissionSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.PermissionSrv.CreatePermissionService(req)
	if err != nil {
		log.Println("Error creating permission :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create permission",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "permission created successfully",
	})
}

func (h *PermissionHandler) CreateComponentRightsHandler(c *fiber.Ctx) error {
	var req models.ComponentRightsResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.PermissionSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.PermissionSrv.CreateComponentRightsService(req)
	if err != nil {
		log.Println("Error creating component rights :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create component rights",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "permission created successfully",
	})
}

func (h *PermissionHandler) GetRolesBySecretCode(c *fiber.Ctx) error {
	secretCode := c.Query("secretcode")
	if secretCode == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "secretCode is required",
		})
	}

	roles, err := h.PermissionSrv.GetRolesBySecretCode(secretCode)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(roles)
}

func (h *PermissionHandler) GetAllRoles(c *fiber.Ctx) error {
	roles, err := h.PermissionSrv.GetAllRolesService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve roles",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Roles retrieved successfully",
		"data":    roles,
	})
}
