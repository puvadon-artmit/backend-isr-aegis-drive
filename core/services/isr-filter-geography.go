package services

import (
	"go-hexagonal-architecture/core/domains"
	repositories "go-hexagonal-architecture/core/ports/repositories"
)

type GeographyService struct {
	repo repositories.GeographyRepository
}

func NewGeographyService(repo repositories.GeographyRepository) *GeographyService {
	return &GeographyService{repo: repo}
}

func (s *GeographyService) GetAllGeographies() ([]domains.Geography, error) {
	return s.repo.GetAllGeographies()
}

func (s *GeographyService) GetProvincesByGeoID(geoID int) ([]domains.Province, error) {
	return s.repo.GetProvincesByGeoID(geoID)
}

func (s *GeographyService) GetDistrictsByProvinceID(provinceID int) ([]domains.District, error) {
	return s.repo.GetDistrictsByProvinceID(provinceID)
}
