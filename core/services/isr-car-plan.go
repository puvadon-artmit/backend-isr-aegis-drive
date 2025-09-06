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
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

type carInsuranceService struct {
	carisrRepo  ports.CarInsuranceRepository
	minioClient *minio.Client
}

func NewCarInsuranceService(carisrRepo ports.CarInsuranceRepository) servicesports.CarInsuranceService {
	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	return &carInsuranceService{
		carisrRepo:  carisrRepo,
		minioClient: minioClient,
	}
}

func (s *carInsuranceService) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *carInsuranceService) GetCarFilters(brand, model, subModel string, year int, car_type string) ([]models.Car_InsuranceFilterReq, error) {
	carInsurances, err := s.carisrRepo.GetCarFilters(brand, model, subModel, year, car_type)
	if err != nil {
		return nil, err
	}

	var filters []models.Car_InsuranceFilterReq
	for _, carInsurance := range carInsurances {
		filter := models.Car_InsuranceFilterReq{
			// CarID:    carInsurance.CarID,
			Model:    carInsurance.Model,
			SubModel: carInsurance.SubModel,
			Year:     carInsurance.Year,
			Brand:    carInsurance.Brand,
		}

		filters = append(filters, filter)
	}

	return filters, nil
}

func (s *carInsuranceService) GetCarFiltersMatch(brand, model, subModel string, year int, car_type string) ([]models.Car_InsuranceFilterMatchReq, error) {
	carInsurances, err := s.carisrRepo.GetCarFilters(brand, model, subModel, year, car_type)
	if err != nil {
		return nil, err
	}

	var filters []models.Car_InsuranceFilterMatchReq
	for _, carInsurance := range carInsurances {
		filter := models.Car_InsuranceFilterMatchReq{
			CarID:    carInsurance.CarID,
			Model:    carInsurance.Model,
			SubModel: carInsurance.SubModel,
			Year:     carInsurance.Year,
			Brand:    carInsurance.Brand,
		}

		filters = append(filters, filter)
	}

	return filters, nil
}

func (s *carInsuranceService) ImportCarInsurance(req models.CarInsuranceRequest, queryBrand string) error {
	for brand, years := range req {
		for yearStr, data := range years {
			year, err := strconv.Atoi(yearStr[:4])
			if err != nil {
				log.Printf("Invalid year format: %s\n", yearStr)
				return fmt.Errorf("invalid year format: %w", err)
			}

			for _, subModel := range data.SubModels {
				exists, err := s.carisrRepo.CheckCarInsuranceExists(brand, subModel.Name, year)
				if err != nil {
					return fmt.Errorf("failed to check existing car insurance: %w", err)
				}
				if exists {
					continue
				}

				domainISR := domains.Car_Insurance{
					CarID:    uuid.New().String(),
					Model:    brand,
					SubModel: subModel.Name,
					Year:     year,
					CarType:  "car",
					Brand:    queryBrand,
				}

				err = s.carisrRepo.CreatePlanCar(&domainISR)
				if err != nil {
					return fmt.Errorf("failed to create car insurance: %w", err)
				}
			}
		}
	}
	return nil
}

func (s *carInsuranceService) ImportEVCarInsurance(req models.CarInsuranceRequest, queryBrand string) error {
	for brand, years := range req {
		for yearStr, data := range years {
			year, err := strconv.Atoi(yearStr[:4])
			if err != nil {
				log.Printf("Invalid year format: %s\n", yearStr)
				return fmt.Errorf("invalid year format: %w", err)
			}

			for _, subModel := range data.SubModels {
				exists, err := s.carisrRepo.CheckCarInsuranceExists(brand, subModel.Name, year)
				if err != nil {
					return fmt.Errorf("failed to check existing car insurance: %w", err)
				}
				if exists {
					continue
				}

				domainISR := domains.Car_Insurance{
					CarID:    uuid.New().String(),
					Model:    brand,
					SubModel: subModel.Name,
					Year:     year,
					CarType:  "ev",
					Brand:    queryBrand,
				}

				err = s.carisrRepo.CreatePlanCar(&domainISR)
				if err != nil {
					return fmt.Errorf("failed to create car insurance: %w", err)
				}
			}
		}
	}
	return nil
}

func (s *carInsuranceService) ImportVanInsurance(req models.CarInsuranceRequest, queryBrand string) error {
	for brand, years := range req {
		for yearStr, data := range years {
			year, err := strconv.Atoi(yearStr[:4])
			if err != nil {
				log.Printf("Invalid year format: %s\n", yearStr)
				return fmt.Errorf("invalid year format: %w", err)
			}

			for _, subModel := range data.SubModels {
				exists, err := s.carisrRepo.CheckCarInsuranceExists(brand, subModel.Name, year)
				if err != nil {
					return fmt.Errorf("failed to check existing car insurance: %w", err)
				}
				if exists {
					continue
				}

				domainISR := domains.Car_Insurance{
					CarID:    uuid.New().String(),
					Model:    brand,
					SubModel: subModel.Name,
					Year:     year,
					CarType:  "van",
					Brand:    queryBrand,
				}

				err = s.carisrRepo.CreatePlanCar(&domainISR)
				if err != nil {
					return fmt.Errorf("failed to create car insurance: %w", err)
				}
			}
		}
	}
	return nil
}

func (s *carInsuranceService) GetCarsWithPlansByFilters(model, subModel string, year int) ([]models.Car_InsuranceReq, error) {
	domainRequests, err := s.carisrRepo.GetCarsWithPlansByFilters(model, subModel, year)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get cars with plans by filters")
	}

	var requests []models.Car_InsuranceReq
	for _, domainRequest := range domainRequests {
		for _, plan := range domainRequest.InsurancePlans {
			imageSignedUrl, err := s.GenerateSignedUrl(plan.InsuranceCompany.InsuranceCompanyImage)
			if err != nil {
				logs.Error(err)
				return nil, errors.New("failed to generate signed URL for insurance company image")
			}

			request := models.Car_InsuranceReq{
				// CarID:                 domainRequest.CarID,
				Model:                 domainRequest.Model,
				SubModel:              domainRequest.SubModel,
				Year:                  domainRequest.Year,
				Price:                 plan.Price,
				Level:                 plan.Level,
				Repair:                plan.Repair,
				Fund:                  plan.Fund,
				FirstDamages:          plan.FirstDamages,
				Extras:                plan.Extras,
				PlanID:                plan.PlanID,
				InsuranceCompanyName:  plan.InsuranceCompany.InsuranceCompanyName,
				InsuranceCompanyImage: imageSignedUrl,
			}
			requests = append(requests, request)
		}
	}

	return requests, nil
}

func (s *carInsuranceService) CreateCarInsuranceWithPlans(req models.Car_InsuranceResp, planIDs []string) error {
	newID := uuid.New()

	for _, planID := range planIDs {
		exists, err := s.carisrRepo.CheckPlanExists(planID)
		if err != nil {
			return fmt.Errorf("failed to check if plan exists: %w", err)
		}
		if !exists {
			return fmt.Errorf("invalid plan ID: %s", planID)
		}
	}

	domainISR := domains.Car_Insurance{
		CarID:    newID.String(),
		Model:    req.Model,
		SubModel: req.SubModel,
		Year:     req.Year,
		Brand:    req.Brand,
	}

	err := s.carisrRepo.CreatePlanCar(&domainISR)
	if err != nil {
		return fmt.Errorf("failed to create car insurance: %w", err)
	}

	for _, planID := range planIDs {
		log.Printf("Adding Plan ID: %s to Car Insurance with CarID: %s\n", planID, domainISR.CarID)
		err := s.carisrRepo.LinkCarInsuranceToPlan(domainISR.CarID, planID)
		if err != nil {
			return fmt.Errorf("failed to link car insurance to plan: %w", err)
		}
	}

	return nil
}

func (s *carInsuranceService) GetAllCarsWithPlansServices() ([]models.Car_InsuranceReq, error) {
	domainRequests, err := s.carisrRepo.GetAllCarsWithPlans()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance plans")
	}

	var requests []models.Car_InsuranceReq
	for _, domainRequest := range domainRequests {
		for _, plan := range domainRequest.InsurancePlans {
			request := models.Car_InsuranceReq{
				Model:                 domainRequest.Model,
				SubModel:              domainRequest.SubModel,
				Year:                  domainRequest.Year,
				Price:                 plan.Price,
				Level:                 plan.Level,
				Repair:                plan.Repair,
				Fund:                  plan.Fund,
				FirstDamages:          plan.FirstDamages,
				Extras:                plan.Extras,
				InsuranceCompanyName:  plan.InsuranceCompany.InsuranceCompanyName,
				InsuranceCompanyImage: plan.InsuranceCompany.InsuranceCompanyImage,
			}
			requests = append(requests, request)
		}
	}

	return requests, nil
}

func (s *carInsuranceService) GetCarByIDs(carID []string) ([]models.Car_InsuranceAdminReq, error) {
	if len(carID) == 0 {
		return nil, errors.New("CarID cannot be empty")
	}

	domainPlans, err := s.carisrRepo.GetCarInsuranceByIDs(carID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get car insurance by IDs")
	}

	var requests []models.Car_InsuranceAdminReq
	for _, domainPlan := range domainPlans {
		request := models.Car_InsuranceAdminReq{
			CarID:    domainPlan.CarID,
			Model:    domainPlan.Model,
			SubModel: domainPlan.SubModel,
			Year:     domainPlan.Year,
			Brand:    domainPlan.Brand,
			CarType:  domainPlan.CarType,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

// func (s *carInsuranceService) GetCarsWithPlansByFilters(model, subModel string, year int) ([]models.Car_InsuranceReq, error) {
// 	domainRequests, err := s.carisrRepo.GetCarsWithPlansByFilters(model, subModel, year)
// 	if err != nil {
// 		logs.Error(err)
// 		return nil, errors.New("failed to get cars with plans by filters")
// 	}

// 	imageUrlTemplate := viper.GetString("aws.endpoint_url")

// 	var requests []models.Car_InsuranceReq
// 	for _, domainRequest := range domainRequests {
// 		for _, plan := range domainRequest.InsurancePlans {

// 			imageUrl := fmt.Sprintf(imageUrlTemplate,
// 				viper.GetString("aws.bucket_name"),
// 				plan.InsuranceCompany.InsuranceCompanyImage)

// 			request := models.Car_InsuranceReq{
// 				CarID:                 domainRequest.CarID,
// 				Model:                 domainRequest.Model,
// 				SubModel:              domainRequest.SubModel,
// 				Year:                  domainRequest.Year,
// 				Price:                 plan.Price,
// 				Level:                 plan.Level,
// 				Repair:                plan.Repair,
// 				Fund:                  plan.Fund,
// 				FirstDamages:          plan.FirstDamages,
// 				Extras:                plan.Extras,
// 				InsuranceCompanyName:  plan.InsuranceCompany.InsuranceCompanyName,
// 				InsuranceCompanyImage: imageUrl,
// 			}
// 			requests = append(requests, request)
// 		}
// 	}

// 	return requests, nil
// }

func (s *carInsuranceService) GetCountByCarType() (map[string]int, error) {
	countMap, err := s.carisrRepo.CountByCarType()
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("failed to count cars by CarType: %w", err)
	}

	return countMap, nil
}
