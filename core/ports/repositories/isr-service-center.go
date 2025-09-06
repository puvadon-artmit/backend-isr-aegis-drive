package ports

import "go-hexagonal-architecture/core/domains"

type ServiceCenterRepository interface {
	CreateServiceCenter(ServiceCenter *domains.ServiceCenter) error
	GetAllServiceCenters() ([]domains.ServiceCenter, error)
	UpdateServiceCentersWithMap(serviceCenterID string, updates map[string]interface{}) error
}
