package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ReviewHandler struct {
	ReviewSrv services.ReviewService
}

func NewReviewHandler(insSrv services.ReviewService) *ReviewHandler {
	return &ReviewHandler{ReviewSrv: insSrv}
}

func (h *ReviewHandler) GetAllInsuranceCompanies(c *fiber.Ctx) error {
	insuranceCompanies, err := h.ReviewSrv.GetAllReviewsSevice()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *ReviewHandler) GetAllGetAllReviewAdminSevice(c *fiber.Ctx) error {
	insuranceCompanies, err := h.ReviewSrv.GetAllReviewAdminSevice()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *ReviewHandler) CreateReview(c *fiber.Ctx) error {
	file, err := c.FormFile("profile")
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

	imageURL, err := h.ReviewSrv.UploadSignedUrlProfileImage(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload image",
		})
	}

	ratingStr := c.FormValue("rating")
	rating, err := strconv.Atoi(ratingStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid rating value",
		})
	}

	reviewReq := models.ReviewResp{
		ReviewID:   uuid.New().String(),
		Rating:     rating,
		ReviewText: c.FormValue("review_text"),
		NameUser:   c.FormValue("name_user"),
		Profile:    imageURL,
		Status:     "Active",
	}
	err = h.ReviewSrv.CreateReview(reviewReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create insurance company",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance company created successfully",
	})
}

func (h *ReviewHandler) UpdateReviewHandler(c *fiber.Ctx) error {
	ReviewID := c.Params("id")
	ReviewUserName := c.FormValue("name_user")
	ReviewStatus := c.FormValue("status")
	ReviewRating := c.FormValue("rating")
	ReviewText := c.FormValue("review_text")

	Review, err := h.ReviewSrv.GetReviewByID(ReviewID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Review",
		})
	}

	updatedFields := map[string]interface{}{}
	if ReviewUserName != "" {
		updatedFields["name_user"] = ReviewUserName
	}
	if ReviewRating != "" {
		updatedFields["rating"] = ReviewRating
	}
	if ReviewText != "" {
		updatedFields["review_text"] = ReviewText
	}
	if ReviewStatus != "" {
		updatedFields["status"] = ReviewStatus
	}

	file, err := c.FormFile("profile")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		if Review.Profile != "" {
			if err := h.ReviewSrv.DeleteOldImage(Review.Profile); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old image",
				})
			}
		}

		imageURL, err := h.ReviewSrv.UploadSignedUrlProfileImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
		updatedFields["profile"] = imageURL
	}

	if err := h.ReviewSrv.UpdateReview(ReviewID, updatedFields); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Review updated successfully",
	})
}

func (h *ReviewHandler) GetReviewByIDHandler(c *fiber.Ctx) error {
	ReviewID := c.Params("id")

	Review, err := h.ReviewSrv.GetReviewByID(ReviewID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(Review)
}
