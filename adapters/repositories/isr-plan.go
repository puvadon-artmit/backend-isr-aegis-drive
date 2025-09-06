package repositories

import (
	"errors"
	"fmt"
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type PlanRepositoryDB struct {
	db *gorm.DB
}

func NewPlanRepositoryDB(db *gorm.DB) ports.PlanInsuranceRepository {
	// if err := db.AutoMigrate(&domains.InsurancePlan{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return PlanRepositoryDB{db: db}
}

func (r PlanRepositoryDB) CreatePlan(plan *domains.InsurancePlan) error {
	if plan == nil {
		return fmt.Errorf("plan cannot be nil")
	}
	return r.db.Create(plan).Error
}

func (r PlanRepositoryDB) UpdatePlanWithMap(planID string, updates map[string]interface{}) error {
	return r.db.Model(&domains.InsurancePlan{}).
		Where("plan_id = ?", planID).
		Updates(updates).
		Error
}

func (r PlanRepositoryDB) GetAllPlans() ([]domains.InsurancePlan, error) {
	var plans []domains.InsurancePlan

	if err := r.db.Preload("InsuranceCompany").Find(&plans).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch insurance plans: %w", err)
	}

	return plans, nil
}

func (r PlanRepositoryDB) GetPlansByIDs(planIDs []string) ([]domains.InsurancePlan, error) {
	var plans []domains.InsurancePlan

	if len(planIDs) == 0 {
		return nil, fmt.Errorf("planIDs cannot be empty")
	}

	if err := r.db.Where("plan_id IN ?", planIDs).Preload("InsuranceCompany").Find(&plans).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch insurance plans by IDs: %w", err)
	}

	return plans, nil
}

func (r PlanRepositoryDB) GetPlanByID(planID string) (*domains.InsurancePlan, error) {
	var plan domains.InsurancePlan

	if err := r.db.Preload("InsuranceCompany").First(&plan, "plan_id = ?", planID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("plan with id %s not found", planID)
		}
		return nil, fmt.Errorf("failed to fetch insurance plan: %w", err)
	}

	return &plan, nil
}

func (r PlanRepositoryDB) GetPlanWithCars(planID string) (*domains.InsurancePlan, error) {
	var plan domains.InsurancePlan

	if err := r.db.Preload("Car_Insurance").Preload("InsuranceCompany").First(&plan, "plan_id = ?", planID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("plan with id %s not found", planID)
		}
		return nil, fmt.Errorf("failed to fetch insurance plan with cars: %w", err)
	}

	return &plan, nil
}

func (r PlanRepositoryDB) MatchCarInsuranceToPlan(carIDs []string, planID string) error {
	if len(carIDs) == 0 || planID == "" {
		return fmt.Errorf("carIDs and planID cannot be empty")
	}

	var existingRecords []domains.CarInsurancePlan
	if err := r.db.Where("car_insurance_car_id IN ? AND insurance_plan_plan_id = ?", carIDs, planID).Find(&existingRecords).Error; err != nil {
		return fmt.Errorf("error fetching existing records: %w", err)
	}

	existingMap := make(map[string]bool)
	for _, record := range existingRecords {
		existingMap[record.CarInsuranceCarID] = true
	}

	var carInsurancePlans []domains.CarInsurancePlan
	for _, carID := range carIDs {
		if _, exists := existingMap[carID]; !exists {
			carInsurancePlans = append(carInsurancePlans, domains.CarInsurancePlan{
				CarInsuranceCarID:   carID,
				InsurancePlanPlanID: planID,
			})
		}
	}

	if len(carInsurancePlans) > 0 {
		// Log รายการที่กำลังจะเพิ่มลงฐานข้อมูล
		fmt.Println("Adding the following records to the database:")
		for _, plan := range carInsurancePlans {
			fmt.Printf("CarInsuranceCarID: %s, InsurancePlanPlanID: %s\n", plan.CarInsuranceCarID, plan.InsurancePlanPlanID)
		}

		if err := r.db.Create(&carInsurancePlans).Error; err != nil {
			return fmt.Errorf("failed to add car insurances to plan: %w", err)
		}
	}

	return nil
}

func (r PlanRepositoryDB) UnmatchCarInsuranceFromPlan(carIDs []string, planID string) error {
	if len(carIDs) == 0 || planID == "" {
		return fmt.Errorf("carIDs and planID cannot be empty")
	}

	if err := r.db.Where("car_insurance_car_id IN ? AND insurance_plan_plan_id = ?", carIDs, planID).Delete(&domains.CarInsurancePlan{}).Error; err != nil {
		return fmt.Errorf("failed to unmatch car insurances from plan: %w", err)
	}

	return nil
}
