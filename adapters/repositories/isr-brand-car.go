package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type Brand_CarRepositoryDB struct {
	db *gorm.DB
}

func NewBrand_CarRepositoryDB(db *gorm.DB) ports.Brand_CarRepository {
	// if err := db.AutoMigrate(&domains.Brand_Car{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return Brand_CarRepositoryDB{db: db}
}

func (r Brand_CarRepositoryDB) CreateBrand_Car(Brand_Car *domains.Brand_Car) error {
	return r.db.Create(&Brand_Car).Error
}

func (r Brand_CarRepositoryDB) GetAll() ([]domains.Brand_Car, error) {
	isr := []domains.Brand_Car{}
	tx := r.db.Find(&isr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return isr, nil
}

func (r Brand_CarRepositoryDB) GetByTypeCar(typeCar string) ([]domains.Brand_Car, error) {
	var cars []domains.Brand_Car
	tx := r.db.Where("type_car = ?", typeCar).Find(&cars)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return cars, nil
}
