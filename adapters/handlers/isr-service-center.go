package handlers

import (
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type ServiceCenterHandler struct {
	ServiceCenterSrv services.ServiceCenterService
}

func NewServiceCenterHandler(insSrv services.ServiceCenterService) *ServiceCenterHandler {
	return &ServiceCenterHandler{ServiceCenterSrv: insSrv}
}

func (h *ServiceCenterHandler) GetAllServiceCenterHandler(c *fiber.Ctx) error {
	serviceCenter, err := h.ServiceCenterSrv.GetAllService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch ServiceCenter ServiceCenter",
		})
	}
	return c.JSON(serviceCenter)
}

func (h *ServiceCenterHandler) GetAllAdminHandler(c *fiber.Ctx) error {
	serviceCenter, err := h.ServiceCenterSrv.GetAllAdminService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch ServiceCenter ServiceCenter",
		})
	}
	return c.JSON(serviceCenter)
}

func (h *ServiceCenterHandler) CreateServiceCenterHandler(c *fiber.Ctx) error {
	var req models.ServiceCenterResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.ServiceCenterSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.ServiceCenterSrv.CreateServiceCenterService(req)
	if err != nil {
		log.Println("Error creating ServiceCenter:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create ServiceCenter",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "ServiceCenter created successfully",
	})
}

func (h *ServiceCenterHandler) UpdateServiceCenterHandler(c *fiber.Ctx) error {
	serviceCenterID := c.Params("service_center_id")

	var updatedServiceCenter domains.ServiceCenter
	if err := c.BodyParser(&updatedServiceCenter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	updates := map[string]interface{}{}

	if updatedServiceCenter.ServiceCenterName != "" {
		updates["service_center_name"] = updatedServiceCenter.ServiceCenterName
	}
	if updatedServiceCenter.TypeRepair != "" {
		updates["type_repair"] = updatedServiceCenter.TypeRepair
	}
	if updatedServiceCenter.Address != "" {
		updates["address"] = updatedServiceCenter.Address
	}
	if updatedServiceCenter.Location != "" {
		updates["location"] = updatedServiceCenter.Location
	}
	if updatedServiceCenter.BusinessHours != "" {
		updates["business_hours"] = updatedServiceCenter.BusinessHours
	}
	if updatedServiceCenter.PhoneNumber != "" {
		updates["phone_number"] = updatedServiceCenter.PhoneNumber
	}
	if updatedServiceCenter.Status != "" {
		updates["status"] = updatedServiceCenter.Status
	}

	err := h.ServiceCenterSrv.UpdateServiceCenterWithMapService(serviceCenterID, updates)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Service Center updated successfully"})
}
