package ports

import "go-hexagonal-architecture/core/domains"

type GeographyRepository interface {
	GetAllGeographies() ([]domains.Geography, error)
	GetProvincesByGeoID(geoID int) ([]domains.Province, error)
	GetDistrictsByProvinceID(provinceID int) ([]domains.District, error)
}
