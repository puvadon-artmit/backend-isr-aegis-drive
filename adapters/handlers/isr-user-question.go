package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type UserQuestionHandler struct {
	UserQuestionSrv services.UserQuestionService
}

func NewUserQuestionHandler(insSrv services.UserQuestionService) *UserQuestionHandler {
	return &UserQuestionHandler{UserQuestionSrv: insSrv}
}

func (h *UserQuestionHandler) GetAllUserQuestionHandler(c *fiber.Ctx) error {
	insuranceCompanies, err := h.UserQuestionSrv.GetAlUserQuestionSevice()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to Get",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *UserQuestionHandler) CreateUserQuestionHandler(c *fiber.Ctx) error {
	var req models.UserQuestionResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.UserQuestionSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.UserQuestionSrv.CreateUserQuestion(req)
	if err != nil {
		log.Println("Error creating  User:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create  User",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User Question created successfully",
	})
}

func (h *UserQuestionHandler) GetTotalUserQuestions(c *fiber.Ctx) error {
	count, err := h.UserQuestionSrv.GetTotalUserQuestionsCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"total_user_questions": count,
	})
}
