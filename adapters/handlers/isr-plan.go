package handlers

import (
	"fmt"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"go-hexagonal-architecture/logs"
	"net/http"
	"strings"

	"log"

	"github.com/gofiber/fiber/v2"
)

type PlanInsuranceHandler struct {
	PlanInsuranceSrv services.PlanInsuranceService
}

func NewPlanInsuranceHandler(insSrv services.PlanInsuranceService) *PlanInsuranceHandler {
	return &PlanInsuranceHandler{PlanInsuranceSrv: insSrv}
}

func (h *PlanInsuranceHandler) GetAllPlansHandler(c *fiber.Ctx) error {
	plans, err := h.PlanInsuranceSrv.GetAllInsurancePlans()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch insurance plans",
		})
	}
	return c.JSON(plans)
}

func (h *PlanInsuranceHandler) GetAllPlanAdminHandler(c *fiber.Ctx) error {
	plans, err := h.PlanInsuranceSrv.GetAllInsurancePlanAdmin()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch insurance plans",
		})
	}
	return c.JSON(plans)
}

func (h *PlanInsuranceHandler) GetPlanByIDHandler(c *fiber.Ctx) error {
	planID := c.Query("plan_id")

	request, err := h.PlanInsuranceSrv.GetPlanByIDService(planID)
	if err != nil {
		logs.Error(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch insurance plan",
		})
	}

	if request == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Insurance plan not found",
		})
	}

	return c.JSON(request)
}
func (h *PlanInsuranceHandler) GetPlanAndCarsByIDHandler(c *fiber.Ctx) error {
	planID := c.Query("plan_id")
	request, err := h.PlanInsuranceSrv.GetPlanAndCarsByIDService(planID)
	if err != nil {
		logs.Error(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch insurance plan",
		})
	}

	if request == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Insurance plan not found",
		})
	}

	return c.JSON(request)
}

func (h *PlanInsuranceHandler) CreatePlanInsuranceHandler(c *fiber.Ctx) error {
	var req models.InsurancePlanResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.PlanInsuranceSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.PlanInsuranceSrv.CreatePlanInsurance(req)
	if err != nil {
		log.Println("Error creating plan insurance:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create plan insurance",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance plan created successfully",
	})
}

func (h *PlanInsuranceHandler) GetPlansByIDsHandler(c *fiber.Ctx) error {
	planIDs := c.Query("ids")
	if planIDs == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing plan IDs",
		})
	}

	ids := strings.Split(planIDs, ",")

	plans, err := h.PlanInsuranceSrv.GetPlansByIDs(ids)
	if err != nil {
		log.Println("Error fetching plans by IDs:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch insurance plans by IDs",
		})
	}

	return c.JSON(plans)
}

func (h *PlanInsuranceHandler) UpdatePlan(c *fiber.Ctx) error {
	planID := c.Params("plan_id")

	var updatedPlan domains.InsurancePlan
	if err := c.BodyParser(&updatedPlan); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	updates := map[string]interface{}{}

	if updatedPlan.Company != "" {
		updates["company"] = updatedPlan.Company
	}
	if updatedPlan.Price != 0 {
		updates["price"] = updatedPlan.Price
	}
	if updatedPlan.Level != 0 {
		updates["level"] = updatedPlan.Level
	}
	if updatedPlan.Repair != "" {
		updates["repair"] = updatedPlan.Repair
	}
	if updatedPlan.Fund != 0 {
		updates["fund"] = updatedPlan.Fund
	}
	if updatedPlan.FirstDamages != 0 {
		updates["first_damages"] = updatedPlan.FirstDamages
	}
	if len(updatedPlan.Extras) > 0 {
		updates["extras"] = updatedPlan.Extras
	}
	if updatedPlan.Damaged_car != 0 {
		updates["damaged_car"] = updatedPlan.Damaged_car
	}
	if updatedPlan.Lost_vehicle != 0 {
		updates["lost_vehicle"] = updatedPlan.Lost_vehicle
	}
	if updatedPlan.Ext_Life_Per_Person != 0 {
		updates["ext_life_per_person"] = updatedPlan.Ext_Life_Per_Person
	}
	if updatedPlan.Outsider_Life_Per_Time != 0 {
		updates["outsider_life_per_time"] = updatedPlan.Outsider_Life_Per_Time
	}
	if updatedPlan.Third_Party_Property != 0 {
		updates["third_party_property"] = updatedPlan.Third_Party_Property
	}
	if updatedPlan.Deductible_Property_Damage != "" {
		updates["deductible_property_damage"] = updatedPlan.Deductible_Property_Damage
	}
	if updatedPlan.Personal_Accident != "" {
		updates["personal_accident"] = updatedPlan.Personal_Accident
	}
	if updatedPlan.Medical_Expenses_Per_Person != "" {
		updates["medical_expenses_per_person"] = updatedPlan.Medical_Expenses_Per_Person
	}
	if updatedPlan.Driver_Bail != 0 {
		updates["driver_bail"] = updatedPlan.Driver_Bail
	}
	if updatedPlan.InsuranceCompanyID != "" {
		updates["insurance_company_id"] = updatedPlan.InsuranceCompanyID
	}

	err := h.PlanInsuranceSrv.UpdatePlanWithMap(planID, updates)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Plan updated successfully"})
}

func (h *PlanInsuranceHandler) MatchCarInsuranceToPlanHandler(c *fiber.Ctx) error {
	var req models.MatchCarInsuranceRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.CarID == "" || req.PlanID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "car_id and plan_id are required",
		})
	}

	err := h.PlanInsuranceSrv.MatchCarInsuranceToPlanService(req.CarID, req.PlanID)
	if err != nil {
		log.Println("Error:", err)

		if err.Error() == "the car insurance is already associated with this plan" {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "The car insurance is already associated with this plan",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to match car insurance to plan: %v", err),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Car insurance matched to plan successfully",
	})
}

func (h *PlanInsuranceHandler) MatchCarsAllToPlanHandler(c *fiber.Ctx) error {
	var request struct {
		CarIDs []string `json:"car_ids"`
		PlanID string   `json:"plan_id"`
	}
	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"error":  "Invalid request body",
		})
	}

	if len(request.CarIDs) == 0 || request.PlanID == "" {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"error":  "car_ids and plan_id must not be empty",
		})
	}

	err := h.PlanInsuranceSrv.MatchCarsAllToPlanService(request.CarIDs, request.PlanID)
	if err != nil {
		log.Println("Error:", err)

		if err.Error() == "some cars are already associated with this plan" {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"status": "error",
				"error":  "Some cars are already associated with this plan",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status": "error",
			"error":  fmt.Sprintf("Failed to match cars to plan: %v", err),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Cars matched to plan successfully",
	})
}

func (h *PlanInsuranceHandler) UnmatchCarInsurancesHandler(c *fiber.Ctx) error {
	var request struct {
		CarIDs []string `json:"car_ids"`
		PlanID string   `json:"plan_id"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"error":  err.Error(),
		})
	}

	if len(request.CarIDs) == 0 || request.PlanID == "" {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"error":  "car_ids and plan_id must not be empty",
		})
	}

	if err := h.PlanInsuranceSrv.UnmatchCarInsurancesFromPlan(request.CarIDs, request.PlanID); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status": "error",
			"error":  err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Car insurances successfully unmatched from the plan",
	})
}
