package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type MediaContentRepositoryDB struct {
	db *gorm.DB
}

func NewMediaContentRepositoryDB(db *gorm.DB) ports.MediaContentRepository {
	// if err := db.AutoMigrate(&domains.MediaContent{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return MediaContentRepositoryDB{db: db}
}

func (r MediaContentRepositoryDB) CreateMediaContent(MediaContent *domains.MediaContent) error {
	return r.db.Create(&MediaContent).Error
}

func (r MediaContentRepositoryDB) GetAll() ([]domains.MediaContent, error) {
	isr := []domains.MediaContent{}
	tx := r.db.Find(&isr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return isr, nil
}

// func (r MediaContentRepositoryDB) GetByTypeCar(typeCar string) ([]domains.MediaContent, error) {
// 	var cars []domains.MediaContent
// 	tx := r.db.Where("type_car = ?", typeCar).Find(&cars)
// 	if tx.Error != nil {
// 		return nil, tx.Error
// 	}
// 	return cars, nil
// }
