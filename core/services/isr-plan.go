package services

import (
	"context"
	"errors"
	"fmt"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	ports "go-hexagonal-architecture/core/ports/repositories"
	servicesports "go-hexagonal-architecture/core/ports/services"
	"go-hexagonal-architecture/logs"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

type PlanInsuranceService struct {
	planinsuranceRepo ports.PlanInsuranceRepository
	minioClient       *minio.Client
}

func NewPlanInsuranceService(planinsuranceRepo ports.PlanInsuranceRepository) servicesports.PlanInsuranceService {
	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	if planinsuranceRepo == nil {
		log.Fatalf("plan insurance repository is not initialized")
	}

	return &PlanInsuranceService{
		planinsuranceRepo: planinsuranceRepo,
		minioClient:       minioClient,
	}
}

func (s *PlanInsuranceService) CreatePlanInsurance(req models.InsurancePlanResp) error {
	if req.Extras == nil {
		req.Extras = []string{}
	}
	if s.planinsuranceRepo == nil {
		log.Println("PlanInsuranceRepo is nil")
		return fmt.Errorf("plan insurance repository is not initialized")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainISR := domains.InsurancePlan{
		PlanID:                      newID.String(),
		Company:                     req.Company,
		Price:                       req.Price,
		Level:                       req.Level,
		Repair:                      req.Repair,
		Fund:                        req.Fund,
		FirstDamages:                req.FirstDamages,
		InsuranceCompanyID:          req.InsuranceCompanyID,
		Extras:                      pq.StringArray(req.Extras),
		Damaged_car:                 req.Damaged_car,
		Lost_vehicle:                req.Lost_vehicle,
		Ext_Life_Per_Person:         req.Ext_Life_Per_Person,
		Outsider_Life_Per_Time:      req.Outsider_Life_Per_Time,
		Third_Party_Property:        req.Third_Party_Property,
		Deductible_Property_Damage:  req.Deductible_Property_Damage,
		Personal_Accident:           req.Personal_Accident,
		Medical_Expenses_Per_Person: req.Medical_Expenses_Per_Person,
		Driver_Bail:                 req.Driver_Bail,
		CreatedAt:                   req.CreatedAt,
	}

	err := s.planinsuranceRepo.CreatePlan(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance plan: %w", err)
	}

	return nil
}

func (s *PlanInsuranceService) GetAllInsurancePlans() ([]models.InsurancePlanReq, error) {
	domainRequests, err := s.planinsuranceRepo.GetAllPlans()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance plans")
	}

	var requests []models.InsurancePlanReq
	for _, domainRequest := range domainRequests {

		imageUrl, err := s.GenerateSignedUrl(domainRequest.InsuranceCompany.InsuranceCompanyImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for insurance company image")
		}

		request := models.InsurancePlanReq{
			// PlanID:                domainRequest.PlanID,
			Price:                       domainRequest.Price,
			Level:                       domainRequest.Level,
			Repair:                      domainRequest.Repair,
			Fund:                        domainRequest.Fund,
			FirstDamages:                domainRequest.FirstDamages,
			Extras:                      domainRequest.Extras,
			Damaged_car:                 domainRequest.Damaged_car,
			Lost_vehicle:                domainRequest.Lost_vehicle,
			Ext_Life_Per_Person:         domainRequest.Ext_Life_Per_Person,
			Outsider_Life_Per_Time:      domainRequest.Outsider_Life_Per_Time,
			Third_Party_Property:        domainRequest.Third_Party_Property,
			Deductible_Property_Damage:  domainRequest.Deductible_Property_Damage,
			Personal_Accident:           domainRequest.Personal_Accident,
			Medical_Expenses_Per_Person: domainRequest.Medical_Expenses_Per_Person,
			Driver_Bail:                 domainRequest.Driver_Bail,
			InsuranceCompanyName:        domainRequest.InsuranceCompany.InsuranceCompanyName,
			InsuranceCompanyImage:       imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

// func (s *PlanInsuranceService) GetAllInsurancePlans() ([]models.InsurancePlanReq, error) {
// 	domainRequests, err := s.planinsuranceRepo.GetAllPlans()
// 	if err != nil {
// 		logs.Error(err)
// 		return nil, errors.New("failed to get all insurance plans")
// 	}

// 	imageUrlTemplate := viper.GetString("aws.endpoint_url")

// 	var requests []models.InsurancePlanReq
// 	for _, domainRequest := range domainRequests {

// 		imageUrl := fmt.Sprintf(imageUrlTemplate,
// 			viper.GetString("aws.bucket_name"),
// 			domainRequest.InsuranceCompany.InsuranceCompanyImage)

// 		// แปลงข้อมูลจาก domain ไปยัง request
// 		request := models.InsurancePlanReq{
// 			// PlanID:                domainRequest.PlanID,
// 			Price:                 domainRequest.Price,
// 			Level:                 domainRequest.Level,
// 			Repair:                domainRequest.Repair,
// 			Fund:                  domainRequest.Fund,
// 			FirstDamages:          domainRequest.FirstDamages,
// 			Extras:                domainRequest.Extras,
// 			InsuranceCompanyName:  domainRequest.InsuranceCompany.InsuranceCompanyName,
// 			InsuranceCompanyImage: imageUrl,
// 		}
// 		requests = append(requests, request)
// 	}

// 	return requests, nil
// }

func (s *PlanInsuranceService) GetPlanByIDService(planID string) (*models.InsurancePlanReq, error) {
	if len(planID) == 0 {
		return nil, errors.New("planID cannot be empty")
	}

	domainPlan, err := s.planinsuranceRepo.GetPlanByID(planID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get insurance plan by ID")
	}

	imageUrl, err := s.GenerateSignedUrl(domainPlan.InsuranceCompany.InsuranceCompanyImage)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("failed to generate signed URL for image: %w", err)
	}

	request := &models.InsurancePlanReq{
		// PlanID:                      domainPlan.PlanID,
		Price:                       domainPlan.Price,
		Level:                       domainPlan.Level,
		Repair:                      domainPlan.Repair,
		Fund:                        domainPlan.Fund,
		FirstDamages:                domainPlan.FirstDamages,
		Extras:                      domainPlan.Extras,
		Damaged_car:                 domainPlan.Damaged_car,
		Lost_vehicle:                domainPlan.Lost_vehicle,
		Ext_Life_Per_Person:         domainPlan.Ext_Life_Per_Person,
		Outsider_Life_Per_Time:      domainPlan.Outsider_Life_Per_Time,
		Third_Party_Property:        domainPlan.Third_Party_Property,
		Deductible_Property_Damage:  domainPlan.Deductible_Property_Damage,
		Personal_Accident:           domainPlan.Personal_Accident,
		Medical_Expenses_Per_Person: domainPlan.Medical_Expenses_Per_Person,
		Driver_Bail:                 domainPlan.Driver_Bail,
		InsuranceCompanyName:        domainPlan.InsuranceCompany.InsuranceCompanyName,
		InsuranceCompanyImage:       imageUrl,
	}

	return request, nil
}

func (s *PlanInsuranceService) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *PlanInsuranceService) GetPlansByIDs(planIDs []string) ([]models.InsurancePlanReqByID, error) {
	if len(planIDs) == 0 {
		return nil, errors.New("planIDs cannot be empty")
	}

	domainPlans, err := s.planinsuranceRepo.GetPlansByIDs(planIDs)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get insurance plans by IDs")
	}

	var requests []models.InsurancePlanReqByID
	for _, domainPlan := range domainPlans {
		imageUrl, err := s.GenerateSignedUrl(domainPlan.InsuranceCompany.InsuranceCompanyImage)
		if err != nil {
			logs.Error(err)
			return nil, fmt.Errorf("failed to generate signed URL for image: %w", err)
		}

		request := models.InsurancePlanReqByID{
			PlanID:                      domainPlan.PlanID,
			Price:                       domainPlan.Price,
			Level:                       domainPlan.Level,
			Repair:                      domainPlan.Repair,
			Fund:                        domainPlan.Fund,
			FirstDamages:                domainPlan.FirstDamages,
			Extras:                      domainPlan.Extras,
			Damaged_car:                 domainPlan.Damaged_car,
			Lost_vehicle:                domainPlan.Lost_vehicle,
			Ext_Life_Per_Person:         domainPlan.Ext_Life_Per_Person,
			Outsider_Life_Per_Time:      domainPlan.Outsider_Life_Per_Time,
			Third_Party_Property:        domainPlan.Third_Party_Property,
			Deductible_Property_Damage:  domainPlan.Deductible_Property_Damage,
			Personal_Accident:           domainPlan.Personal_Accident,
			Medical_Expenses_Per_Person: domainPlan.Medical_Expenses_Per_Person,
			Driver_Bail:                 domainPlan.Driver_Bail,
			InsuranceCompanyName:        domainPlan.InsuranceCompany.InsuranceCompanyName,
			InsuranceCompanyImage:       imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *PlanInsuranceService) GetAllInsurancePlanAdmin() ([]models.InsurancePlanReqByID, error) {
	domainRequests, err := s.planinsuranceRepo.GetAllPlans()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance plans")
	}

	var requests []models.InsurancePlanReqByID
	for _, domainRequest := range domainRequests {

		imageUrl, err := s.GenerateSignedUrl(domainRequest.InsuranceCompany.InsuranceCompanyImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for insurance company image")
		}

		request := models.InsurancePlanReqByID{
			PlanID:                      domainRequest.PlanID,
			Price:                       domainRequest.Price,
			Level:                       domainRequest.Level,
			Repair:                      domainRequest.Repair,
			Fund:                        domainRequest.Fund,
			FirstDamages:                domainRequest.FirstDamages,
			Extras:                      domainRequest.Extras,
			Damaged_car:                 domainRequest.Damaged_car,
			Lost_vehicle:                domainRequest.Lost_vehicle,
			Ext_Life_Per_Person:         domainRequest.Ext_Life_Per_Person,
			Outsider_Life_Per_Time:      domainRequest.Outsider_Life_Per_Time,
			Third_Party_Property:        domainRequest.Third_Party_Property,
			Deductible_Property_Damage:  domainRequest.Deductible_Property_Damage,
			Personal_Accident:           domainRequest.Personal_Accident,
			Medical_Expenses_Per_Person: domainRequest.Medical_Expenses_Per_Person,
			Driver_Bail:                 domainRequest.Driver_Bail,
			InsuranceCompanyName:        domainRequest.InsuranceCompany.InsuranceCompanyName,
			InsuranceCompanyImage:       imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *PlanInsuranceService) UpdatePlanWithMap(planID string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}
	return s.planinsuranceRepo.UpdatePlanWithMap(planID, updates)
}

func (s *PlanInsuranceService) GetPlanAndCarsByIDService(planID string) (*models.InsurancePlanAndCarsReq, error) {
	if len(planID) == 0 {
		return nil, errors.New("planID cannot be empty")
	}

	domainPlan, err := s.planinsuranceRepo.GetPlanWithCars(planID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get insurance plan by ID")
	}

	imageUrl, err := s.GenerateSignedUrl(domainPlan.InsuranceCompany.InsuranceCompanyImage)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("failed to generate signed URL for image: %w", err)
	}

	var CarIDs []string

	for _, car := range domainPlan.Car_Insurance {
		CarIDs = append(CarIDs, car.CarID)
	}

	request := &models.InsurancePlanAndCarsReq{
		PlanID:                domainPlan.PlanID,
		Price:                 domainPlan.Price,
		Level:                 domainPlan.Level,
		Repair:                domainPlan.Repair,
		Fund:                  domainPlan.Fund,
		FirstDamages:          domainPlan.FirstDamages,
		InsuranceCompanyName:  domainPlan.InsuranceCompany.InsuranceCompanyName,
		CarID:                 CarIDs,
		InsuranceCompanyImage: imageUrl,
	}

	return request, nil
}

func (s *PlanInsuranceService) MatchCarInsuranceToPlanService(carID, planID string) error {
	if carID == "" || planID == "" {
		return errors.New("carID and planID cannot be empty")
	}
	carIDs := []string{carID}

	err := s.planinsuranceRepo.MatchCarInsuranceToPlan(carIDs, planID)
	if err != nil {
		log.Println("Error matching car insurance to plan:", err)
		return fmt.Errorf("failed to match car insurance to plan: %w", err)
	}

	return nil
}

func (s *PlanInsuranceService) MatchCarsAllToPlanService(carIDs []string, planID string) error {
	if len(carIDs) == 0 || planID == "" {
		return fmt.Errorf("carIDs and planID cannot be empty")
	}

	err := s.planinsuranceRepo.MatchCarInsuranceToPlan(carIDs, planID)
	if err != nil {
		log.Println("Error matching cars to plan:", err)
		return fmt.Errorf("failed to match cars to plan: %w", err)
	}

	return nil
}

func (s *PlanInsuranceService) UnmatchCarInsurancesFromPlan(carIDs []string, planID string) error {
	if len(carIDs) == 0 || planID == "" {
		return fmt.Errorf("carIDs and planID cannot be empty")
	}

	if err := s.planinsuranceRepo.UnmatchCarInsuranceFromPlan(carIDs, planID); err != nil {
		return fmt.Errorf("failed to unmatch car insurances from plan in repository: %w", err)
	}

	return nil
}
