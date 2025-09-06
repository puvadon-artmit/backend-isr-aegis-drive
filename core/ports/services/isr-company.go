package ports

import (
	"go-hexagonal-architecture/core/models"
	"io"
)

type InsuranceCompanyService interface {
	GetAllInsuranceCompanies() ([]models.InsuranceCompanyReq, error)
	CreateInsuranceCompany(req models.InsuranceCompanyResp) error
	UploadSignedUrlInsuranceCompanyImage(fileName string, file io.Reader) (string, error)
	GetAllInsuranceCompanieAdmin() ([]models.InsuranceCompanyAdminReq, error)
}
