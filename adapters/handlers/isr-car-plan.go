package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type CarInsuranceHandler struct {
	CarInsuranceSrv services.CarInsuranceService
}

func NewCarInsuranceHandler(insSrv services.CarInsuranceService) *CarInsuranceHandler {
	return &CarInsuranceHandler{CarInsuranceSrv: insSrv}
}

func (h *CarInsuranceHandler) GetCarFiltersHandler(c *fiber.Ctx) error {
	brand := c.Query("brand")
	model := c.Query("model")
	subModel := c.Query("sub_model")
	year := c.Query("year")
	car_type := c.Query("car_type")

	var yearInt int
	if year != "" { // ตรวจสอบว่าปีถูกส่งมา
		var err error
		yearInt, err = strconv.Atoi(year)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid year format",
			})
		}
	}

	carsWithPlans, err := h.CarInsuranceSrv.GetCarFilters(brand, model, subModel, yearInt, car_type)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get cars with plans",
		})
	}

	return c.JSON(carsWithPlans)
}

func (h *CarInsuranceHandler) GetCarFiltersMatchHandler(c *fiber.Ctx) error {
	brand := c.Query("brand")
	model := c.Query("model")
	subModel := c.Query("sub_model")
	year := c.Query("year")
	car_type := c.Query("car_type")

	var yearInt int
	if year != "" { // ตรวจสอบว่าปีถูกส่งมา
		var err error
		yearInt, err = strconv.Atoi(year)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid year format",
			})
		}
	}

	carsWithPlans, err := h.CarInsuranceSrv.GetCarFiltersMatch(brand, model, subModel, yearInt, car_type)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get cars with plans",
		})
	}

	return c.JSON(carsWithPlans)
}

func (h *CarInsuranceHandler) ImportCarInsuranceHandler(c *fiber.Ctx) error {
	if h.CarInsuranceSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	var carInsuranceReq models.CarInsuranceRequest
	if err := c.BodyParser(&carInsuranceReq); err != nil {
		log.Println("Failed to parse request body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	brand := c.Query("brand")
	if brand == "" {
		log.Println("Brand is required")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Brand is required",
		})
	}

	err := h.CarInsuranceSrv.ImportCarInsurance(carInsuranceReq, brand)
	if err != nil {
		log.Println("Error creating Car insurance with plans:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Car insurance with plans",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance Car created successfully",
	})
}

func (h *CarInsuranceHandler) ImportEVCarInsuranceHandler(c *fiber.Ctx) error {
	if h.CarInsuranceSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	var carInsuranceReq models.CarInsuranceRequest
	if err := c.BodyParser(&carInsuranceReq); err != nil {
		log.Println("Failed to parse request body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	brand := c.Query("brand")
	if brand == "" {
		log.Println("Brand is required")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Brand is required",
		})
	}

	err := h.CarInsuranceSrv.ImportEVCarInsurance(carInsuranceReq, brand)
	if err != nil {
		log.Println("Error creating Car insurance with plans:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Car insurance with plans",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance Car created successfully",
	})
}

func (h *CarInsuranceHandler) ImportVanInsuranceHandler(c *fiber.Ctx) error {
	if h.CarInsuranceSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	var carInsuranceReq models.CarInsuranceRequest
	if err := c.BodyParser(&carInsuranceReq); err != nil {
		log.Println("Failed to parse request body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	brand := c.Query("brand")
	if brand == "" {
		log.Println("Brand is required")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Brand is required",
		})
	}

	err := h.CarInsuranceSrv.ImportVanInsurance(carInsuranceReq, brand)
	if err != nil {
		log.Println("Error creating Car insurance with plans:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Car insurance with plans",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance Car created successfully",
	})
}

func (h *CarInsuranceHandler) CreateCarInsuranceHandler(c *fiber.Ctx) error {
	var req struct {
		models.Car_InsuranceResp
		PlanIDs []string `json:"plan_ids"`
	}

	// ดึงข้อมูลจาก request body
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	// ตรวจสอบว่า service สามารถใช้งานได้หรือไม่
	if h.CarInsuranceSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.CarInsuranceSrv.CreateCarInsuranceWithPlans(req.Car_InsuranceResp, req.PlanIDs)
	if err != nil {
		log.Println("Error creating Car insurance with plans:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Car insurance with plans",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance Car created successfully",
	})
}

func (h *CarInsuranceHandler) GetAllCarsWithPlansHandler(c *fiber.Ctx) error {
	cars, err := h.CarInsuranceSrv.GetAllCarsWithPlansServices()
	if err != nil {
		log.Println("Error fetching cars with plans:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch cars with plans",
		})
	}

	return c.Status(fiber.StatusOK).JSON(cars)
}

func (h *CarInsuranceHandler) GetCarsWithPlansByFilters(c *fiber.Ctx) error {
	model := c.Query("model")
	subModel := c.Query("sub_model")
	year := c.Query("year")

	yearInt, err := strconv.Atoi(year)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid year format",
		})
	}

	carsWithPlans, err := h.CarInsuranceSrv.GetCarsWithPlansByFilters(model, subModel, yearInt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get cars with plans",
		})
	}

	return c.JSON(carsWithPlans)
}

func (h *CarInsuranceHandler) GetCarTypeCount(c *fiber.Ctx) error {
	countMap, err := h.CarInsuranceSrv.GetCountByCarType()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"car_type_count": countMap,
	})
}

func (h *CarInsuranceHandler) GetCarByIDsHandler(c *fiber.Ctx) error {
	var req struct {
		CarIDs []string `json:"car_ids"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if len(req.CarIDs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "CarIDs cannot be empty",
		})
	}

	plans, err := h.CarInsuranceSrv.GetCarByIDs(req.CarIDs)
	if err != nil {
		log.Println("Error fetching cars by IDs:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch car insurances by IDs",
		})
	}

	return c.JSON(plans)
}
