package repositories

import (
	"fmt"
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type CarRepositoryDB struct {
	db *gorm.DB
}

func NewCarRepositoryDB(db *gorm.DB) ports.CarInsuranceRepository {
	// if err := db.AutoMigrate(&domains.Car_Insurance{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	// คืนค่าเป็น pointer ของ CarRepositoryDB
	return &CarRepositoryDB{db: db}
}

func (r *CarRepositoryDB) GetCarFilters(brand, model, subModel string, year int, car_type string) ([]domains.Car_Insurance, error) {
	var carInsurances []domains.Car_Insurance

	// สร้างคำสั่ง query โดยใช้ map
	query := r.db.Model(&domains.Car_Insurance{})

	if brand != "" {
		query = query.Where("brand = ?", brand)
	}
	if model != "" {
		query = query.Where("model = ?", model)
	}
	if subModel != "" {
		query = query.Where("sub_model = ?", subModel)
	}
	if year != 0 {
		query = query.Where("year = ?", year)
	}
	if car_type != "" {
		query = query.Where("car_type =?", car_type)
	}

	err := query.Find(&carInsurances).Error
	if err != nil {
		return nil, err
	}

	return carInsurances, nil
}

func (r *CarRepositoryDB) GetCarsWithPlansByFilters(model, subModel string, year int) ([]domains.Car_Insurance, error) {
	var cars []domains.Car_Insurance

	if err := r.db.
		Where("model = ? AND sub_model = ? AND year = ?", model, subModel, year).
		Preload("InsurancePlans.InsuranceCompany").
		Find(&cars).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch cars with plans by filters: %w", err)
	}
	return cars, nil
}

func (r *CarRepositoryDB) CreatePlanCar(car *domains.Car_Insurance) error {
	if car == nil {
		return fmt.Errorf("car cannot be nil")
	}
	return r.db.Create(car).Error
}

func (r *CarRepositoryDB) CheckPlanExists(planID string) (bool, error) {
	var count int64
	err := r.db.Model(&domains.InsurancePlan{}).Where("plan_id = ?", planID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CarRepositoryDB) GetAllCarsWithPlans() ([]domains.Car_Insurance, error) {
	var cars []domains.Car_Insurance

	if err := r.db.Preload("InsurancePlans.InsuranceCompany").Find(&cars).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch cars with plans: %w", err)
	}
	return cars, nil
}

func (r *CarRepositoryDB) LinkCarInsuranceToPlan(carID string, planID string) error {
	query := `
        INSERT INTO public.car_insurance_plans (car_insurance_car_id, insurance_plan_plan_id) 
        VALUES (?, ?)`

	result := r.db.Exec(query, carID, planID)
	if result.Error != nil {
		return fmt.Errorf("failed to link car insurance to plan: %w", result.Error)
	}

	return nil
}

func (r *CarRepositoryDB) CheckCarInsuranceExists(model, subModel string, year int) (bool, error) {
	var count int64
	err := r.db.Model(&domains.Car_Insurance{}).
		Where("model = ? AND sub_model = ? AND year = ?", model, subModel, year).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r CarRepositoryDB) GetCarInsuranceByIDs(carID []string) ([]domains.Car_Insurance, error) {
	var plans []domains.Car_Insurance
	if len(carID) == 0 {
		return nil, fmt.Errorf("carID cannot be empty")
	}

	if err := r.db.Where("car_id IN ?", carID).Find(&plans).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch car by IDs: %w", err)
	}

	return plans, nil
}

func (r *CarRepositoryDB) CountByCarType() (map[string]int, error) {
	var results []struct {
		CarType string
		Count   int
	}

	tx := r.db.Model(&domains.Car_Insurance{}).
		Select("car_type, COUNT(*) as count").
		Group("car_type").
		Scan(&results)

	if tx.Error != nil {
		return nil, tx.Error
	}

	countMap := make(map[string]int)
	for _, result := range results {
		countMap[result.CarType] = result.Count
	}

	return countMap, nil
}
