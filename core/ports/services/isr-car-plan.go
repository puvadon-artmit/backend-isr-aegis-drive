package ports

import (
	"go-hexagonal-architecture/core/models"
)

type CarInsuranceService interface {
	CreateCarInsuranceWithPlans(req models.Car_InsuranceResp, planIDs []string) error
	GetAllCarsWithPlansServices() ([]models.Car_InsuranceReq, error)
	GetCarsWithPlansByFilters(model, subModel string, year int) ([]models.Car_InsuranceReq, error)
	ImportCarInsurance(req models.CarInsuranceRequest, brand string) error
	GetCarFilters(brand, model, subModel string, year int, car_type string) ([]models.Car_InsuranceFilterReq, error)
	ImportEVCarInsurance(req models.CarInsuranceRequest, queryBrand string) error
	ImportVanInsurance(req models.CarInsuranceRequest, queryBrand string) error
	GetCountByCarType() (map[string]int, error)
	GetCarByIDs(carID []string) ([]models.Car_InsuranceAdminReq, error)
	GetCarFiltersMatch(brand, model, subModel string, year int, car_type string) ([]models.Car_InsuranceFilterMatchReq, error)
}
