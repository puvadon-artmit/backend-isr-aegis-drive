package handlers

import (
	"go-hexagonal-architecture/core/services"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type GeographyHandler struct {
	service *services.GeographyService
}

func NewGeographyHandler(service *services.GeographyService) *GeographyHandler {
	return &GeographyHandler{service: service}
}

func (h *GeographyHandler) GetAllGeographies(c *fiber.Ctx) error {
	geographies, err := h.service.GetAllGeographies()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(geographies)
}

func (h *GeographyHandler) GetProvincesByGeoID(c *fiber.Ctx) error {
	geoID, err := strconv.Atoi(c.Query("geo_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid geo_id"})
	}

	provinces, err := h.service.GetProvincesByGeoID(geoID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(provinces)
}

func (h *GeographyHandler) GetDistrictsByProvinceID(c *fiber.Ctx) error {
	provinceID, err := strconv.Atoi(c.Query("province_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid province_id"})
	}

	districts, err := h.service.GetDistrictsByProvinceID(provinceID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(districts)
}
