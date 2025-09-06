package handlers

import (
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type QuestionHandler struct {
	QuestionSrv services.QuestionService
}

func NewQuestionHandler(insSrv services.QuestionService) *QuestionHandler {
	return &QuestionHandler{QuestionSrv: insSrv}
}

func (h *QuestionHandler) GetAllPlansHandler(c *fiber.Ctx) error {
	plans, err := h.QuestionSrv.GetAllService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch Question plans",
		})
	}
	return c.JSON(plans)
}

func (h *QuestionHandler) GetAllPlansAdminHandler(c *fiber.Ctx) error {
	plans, err := h.QuestionSrv.GetAllAdminService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch Question plans",
		})
	}
	return c.JSON(plans)
}

func (h *QuestionHandler) GetQuestionByTypeNameHandler(c *fiber.Ctx) error {
	typeQuestion := c.Query("type-question")

	Question, err := h.QuestionSrv.GetQuestionsByTypeNameService(typeQuestion)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(Question)
}

func (h *QuestionHandler) CreateQuestionHandler(c *fiber.Ctx) error {
	var req models.QuestionResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.QuestionSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.QuestionSrv.CreateQuestionService(req)
	if err != nil {
		log.Println("Error creating plan Question:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create plan Question",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Question plan created successfully",
	})
}

func (h *QuestionHandler) UpdatePlanHandler(c *fiber.Ctx) error {
	questionID := c.Params("question_id")

	var updatedQuestion domains.Question
	if err := c.BodyParser(&updatedQuestion); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	updates := map[string]interface{}{}

	if updatedQuestion.Panel != "" {
		updates["panel"] = updatedQuestion.Panel
	}
	if updatedQuestion.Summary != "" {
		updates["summary"] = updatedQuestion.Summary
	}
	if updatedQuestion.Detail != "" {
		updates["detail"] = updatedQuestion.Detail
	}
	if updatedQuestion.TypeQuestion != "" {
		updates["type_question"] = updatedQuestion.TypeQuestion
	}
	if updatedQuestion.Status != "" {
		updates["status"] = updatedQuestion.Status
	}

	err := h.QuestionSrv.UpdatePlanWithMapService(questionID, updates)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Plan updated successfully"})
}
