package ports

import "go-hexagonal-architecture/core/domains"

type InsuranceCompanyRepository interface {
	CreateInsuranceCompany(InsuranceCompany *domains.InsuranceCompany) error
	GetAll() ([]domains.InsuranceCompany, error)
}
