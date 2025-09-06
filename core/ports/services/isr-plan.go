package ports

import "go-hexagonal-architecture/core/models"

type PlanInsuranceService interface {
	CreatePlanInsurance(req models.InsurancePlanResp) error
	GetAllInsurancePlans() ([]models.InsurancePlanReq, error)
	GetPlansByIDs(planIDs []string) ([]models.InsurancePlanReqByID, error)
	GetPlanByIDService(planID string) (*models.InsurancePlanReq, error)
	GetAllInsurancePlanAdmin() ([]models.InsurancePlanReqByID, error)
	UpdatePlanWithMap(planID string, updates map[string]interface{}) error
	GetPlanAndCarsByIDService(planID string) (*models.InsurancePlanAndCarsReq, error)
	MatchCarInsuranceToPlanService(carID, planID string) error
	MatchCarsAllToPlanService(carIDs []string, planID string) error
	UnmatchCarInsurancesFromPlan(carIDs []string, planID string) error
}
