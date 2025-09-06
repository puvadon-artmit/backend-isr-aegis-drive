package repositories

import (
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type GeographyRepositoryDB struct {
	db *gorm.DB
}

func NewGeographyRepositoryDB(db *gorm.DB) ports.GeographyRepository {
	return GeographyRepositoryDB{db: db}
}

func (r GeographyRepositoryDB) GetAllGeographies() ([]domains.Geography, error) {
	var geographies []domains.Geography
	return geographies, r.db.Find(&geographies).Error
}

func (r GeographyRepositoryDB) GetProvincesByGeoID(geoID int) ([]domains.Province, error) {
	var provinces []domains.Province
	return provinces, r.db.Where("geo_id = ?", geoID).Find(&provinces).Error
}

func (r GeographyRepositoryDB) GetDistrictsByProvinceID(provinceID int) ([]domains.District, error) {
	var districts []domains.District
	return districts, r.db.Where("province_id = ?", provinceID).Find(&districts).Error
}
