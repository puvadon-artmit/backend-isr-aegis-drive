package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Brand_CarHandler struct {
	Brand_CarSrv services.Brand_CarService
}

func NewBrand_CarHandler(insSrv services.Brand_CarService) *Brand_CarHandler {
	return &Brand_CarHandler{Brand_CarSrv: insSrv}
}

func (h *Brand_CarHandler) GetAllBrand_Car(c *fiber.Ctx) error {
	brand_Car, err := h.Brand_CarSrv.GetAllBrand_Car()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(brand_Car)
}

func (h *Brand_CarHandler) GetBrand_CarByType(c *fiber.Ctx) error {
	typeCar := c.Query("type-car")
	if typeCar == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "typeCar parameter is required",
		})
	}

	brandCars, err := h.Brand_CarSrv.GetBrand_CarByType(typeCar)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve cars by type",
		})
	}

	return c.Status(fiber.StatusOK).JSON(brandCars)
}

func (h *Brand_CarHandler) CreateBrand_Car(c *fiber.Ctx) error {
	file, err := c.FormFile("Brand_CarImage")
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

	imageURL, err := h.Brand_CarSrv.UploadSignedUrlBrand_CarImage(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload image",
		})
	}

	Brand_CarReq := models.Brand_CarResp{
		BrandID:    uuid.New().String(),
		BrandName:  c.FormValue("Brand_CarName"),
		TypeCar:    c.FormValue("TypeCar"),
		BrandImage: imageURL,
	}

	err = h.Brand_CarSrv.CreateBrand_Car(Brand_CarReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create insurance company",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance company created successfully",
	})
}
