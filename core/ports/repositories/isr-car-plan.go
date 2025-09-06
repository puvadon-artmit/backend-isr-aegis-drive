package ports

import "go-hexagonal-architecture/core/domains"

type CarInsuranceRepository interface {
	CreatePlanCar(car *domains.Car_Insurance) error
	CheckPlanExists(planID string) (bool, error)
	LinkCarInsuranceToPlan(carID string, planID string) error
	GetAllCarsWithPlans() ([]domains.Car_Insurance, error)
	GetCarsWithPlansByFilters(model, subModel string, year int) ([]domains.Car_Insurance, error)
	GetCarFilters(brand, model, subModel string, year int, car_type string) ([]domains.Car_Insurance, error)
	CheckCarInsuranceExists(model, subModel string, year int) (bool, error)
	CountByCarType() (map[string]int, error)
	GetCarInsuranceByIDs(carID []string) ([]domains.Car_Insurance, error)
}
