package services

import (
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
)

type ServiceCenterService struct {
	ServiceCenterRepo ports.ServiceCenterRepository
}

func NewServiceCenterService(ServiceCenterRepo ports.ServiceCenterRepository) servicesports.ServiceCenterService {
	return &ServiceCenterService{
		ServiceCenterRepo: ServiceCenterRepo,
	}
}

func (s *ServiceCenterService) CreateServiceCenterService(req models.ServiceCenterResp) error {

	if s.ServiceCenterRepo == nil {
		log.Println("ServiceCenterRepo is nil")
		return fmt.Errorf("plan insurance repository is not initialized")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainISR := domains.ServiceCenter{
		ServiceCenterID:   newID.String(),
		ServiceCenterName: req.ServiceCenterName,
		TypeRepair:        req.TypeRepair,
		Address:           req.Address,
		Location:          req.Location,
		Status:            req.Status,
		BusinessHours:     req.BusinessHours,
		PhoneNumber:       req.PhoneNumber,
		CreatedAt:         req.CreatedAt,
	}

	err := s.ServiceCenterRepo.CreateServiceCenter(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance plan: %w", err)
	}

	return nil
}

func (s *ServiceCenterService) GetAllService() ([]models.ServiceCenterReq, error) {
	domainRequests, err := s.ServiceCenterRepo.GetAllServiceCenters()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all")
	}

	var requests []models.ServiceCenterReq
	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "Disable" {
			continue
		}
		request := models.ServiceCenterReq{
			ServiceCenterName: domainRequest.ServiceCenterName,
			TypeRepair:        domainRequest.TypeRepair,
			Address:           domainRequest.Address,
			Location:          domainRequest.Location,
			Status:            domainRequest.Status,
			BusinessHours:     domainRequest.BusinessHours,
			PhoneNumber:       domainRequest.PhoneNumber,
			CreatedAt:         domainRequest.CreatedAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *ServiceCenterService) GetAllAdminService() ([]models.ServiceCenterAdminReq, error) {
	domainRequests, err := s.ServiceCenterRepo.GetAllServiceCenters()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all")
	}

	var requests []models.ServiceCenterAdminReq
	for _, domainRequest := range domainRequests {
		request := models.ServiceCenterAdminReq{
			ServiceCenterID:   domainRequest.ServiceCenterID,
			ServiceCenterName: domainRequest.ServiceCenterName,
			TypeRepair:        domainRequest.TypeRepair,
			Address:           domainRequest.Address,
			Location:          domainRequest.Location,
			Status:            domainRequest.Status,
			BusinessHours:     domainRequest.BusinessHours,
			PhoneNumber:       domainRequest.PhoneNumber,
			CreatedAt:         domainRequest.CreatedAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *ServiceCenterService) UpdateServiceCenterWithMapService(serviceCenterID string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}
	return s.ServiceCenterRepo.UpdateServiceCentersWithMap(serviceCenterID, updates)
}
