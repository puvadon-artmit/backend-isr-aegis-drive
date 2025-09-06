package ports

import "go-hexagonal-architecture/core/domains"

type PlanInsuranceRepository interface {
	CreatePlan(Plan *domains.InsurancePlan) error
	GetAllPlans() ([]domains.InsurancePlan, error)
	GetPlansByIDs(planIDs []string) ([]domains.InsurancePlan, error)
	GetPlanByID(planID string) (*domains.InsurancePlan, error)
	UpdatePlanWithMap(planID string, updates map[string]interface{}) error
	GetPlanWithCars(planID string) (*domains.InsurancePlan, error)
	MatchCarInsuranceToPlan(carIDs []string, planID string) error
	UnmatchCarInsuranceFromPlan(carIDs []string, planID string) error
}
