package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type ServiceCenterRepositoryDB struct {
	db *gorm.DB
}

func NewServiceCenterRepositoryDB(db *gorm.DB) ports.ServiceCenterRepository {
	// if err := db.AutoMigrate(&domains.ServiceCenter{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return ServiceCenterRepositoryDB{db: db}
}

func (r ServiceCenterRepositoryDB) CreateServiceCenter(ServiceCenter *domains.ServiceCenter) error {
	return r.db.Create(&ServiceCenter).Error
}

func (r ServiceCenterRepositoryDB) GetAllServiceCenters() ([]domains.ServiceCenter, error) {
	var ServiceCenters []domains.ServiceCenter
	return ServiceCenters, r.db.Find(&ServiceCenters).Error
}

func (r ServiceCenterRepositoryDB) UpdateServiceCentersWithMap(serviceCenterID string, updates map[string]interface{}) error {
	return r.db.Model(&domains.ServiceCenter{}).
		Where("service_center_id = ?", serviceCenterID).
		Updates(updates).
		Error
}
