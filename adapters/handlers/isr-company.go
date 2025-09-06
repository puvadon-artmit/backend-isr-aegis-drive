package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type InsuranceCompanyHandler struct {
	InsuranceCompanySrv services.InsuranceCompanyService
}

func NewInsuranceCompanyHandler(insSrv services.InsuranceCompanyService) *InsuranceCompanyHandler {
	return &InsuranceCompanyHandler{InsuranceCompanySrv: insSrv}
}

func (h *InsuranceCompanyHandler) GetAllInsuranceCompanies(c *fiber.Ctx) error {
	insuranceCompanies, err := h.InsuranceCompanySrv.GetAllInsuranceCompanies()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *InsuranceCompanyHandler) GetAllInsuranceCompanieAdmin(c *fiber.Ctx) error {
	insuranceCompanies, err := h.InsuranceCompanySrv.GetAllInsuranceCompanieAdmin()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *InsuranceCompanyHandler) CreateInsuranceCompany(c *fiber.Ctx) error {
	file, err := c.FormFile("InsuranceCompanyImage")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Image file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read image file",
		})
	}
	defer fileData.Close()

	imageURL, err := h.InsuranceCompanySrv.UploadSignedUrlInsuranceCompanyImage(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload image",
		})
	}

	insuranceCompanyReq := models.InsuranceCompanyResp{
		InsuranceCompanyID:    uuid.New().String(),
		InsuranceCompanyName:  c.FormValue("InsuranceCompanyName"),
		InsuranceCompanyImage: imageURL,
	}

	err = h.InsuranceCompanySrv.CreateInsuranceCompany(insuranceCompanyReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create insurance company",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance company created successfully",
	})
}
