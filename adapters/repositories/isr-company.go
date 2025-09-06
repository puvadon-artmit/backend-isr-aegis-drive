package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type InsuranceCompanyRepositoryDB struct {
	db *gorm.DB
}

func NewInsuranceCompanyRepositoryDB(db *gorm.DB) ports.InsuranceCompanyRepository {
	// if err := db.AutoMigrate(&domains.InsuranceCompany{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return InsuranceCompanyRepositoryDB{db: db}
}

func (r InsuranceCompanyRepositoryDB) CreateInsuranceCompany(InsuranceCompany *domains.InsuranceCompany) error {
	return r.db.Create(&InsuranceCompany).Error
}

func (r InsuranceCompanyRepositoryDB) GetAll() ([]domains.InsuranceCompany, error) {
	isr := []domains.InsuranceCompany{}
	tx := r.db.Find(&isr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return isr, nil
}
