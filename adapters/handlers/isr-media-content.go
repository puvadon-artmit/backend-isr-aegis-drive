package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MediaContentHandler struct {
	MediaContentSrv services.MediaContentService
}

func NewMediaContentHandler(insSrv services.MediaContentService) *MediaContentHandler {
	return &MediaContentHandler{MediaContentSrv: insSrv}
}

func (h *MediaContentHandler) GetAllMediaContent(c *fiber.Ctx) error {
	MediaContent, err := h.MediaContentSrv.GetAllMediaContentService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}
	return c.Status(fiber.StatusOK).JSON(MediaContent)
}

func (h *MediaContentHandler) CreateMediaContent(c *fiber.Ctx) error {
	file, err := c.FormFile("MediaContentImage")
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

	imageURL, err := h.MediaContentSrv.UploadSignedUrlMediaContentImage(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload image",
		})
	}

	MediaContentReq := models.MediaContentResp{
		MediaContentID: uuid.New().String(),
		ContentType:    c.FormValue("ContentType"),
		ContentURL:     imageURL,
	}

	err = h.MediaContentSrv.CreateMediaContentService(MediaContentReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create insurance company",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance company created successfully",
	})
}
