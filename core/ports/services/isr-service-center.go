package ports

import (
	"go-hexagonal-architecture/core/models"
)

type ServiceCenterService interface {
	CreateServiceCenterService(req models.ServiceCenterResp) error
	GetAllService() ([]models.ServiceCenterReq, error)
	GetAllAdminService() ([]models.ServiceCenterAdminReq, error)
	UpdateServiceCenterWithMapService(serviceCenterID string, updates map[string]interface{}) error
}
