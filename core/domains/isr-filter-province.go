package domains

func (Geography) TableName() string {
	return "geography"
}

type Geography struct {
	GeoID   int    `json:"geo_id"`
	GeoName string `json:"geo_name"`
}

func (Province) TableName() string {
	return "province"
}

type Province struct {
	ProvinceID   int    `json:"province_id"`
	ProvinceName string `json:"province_name"`
}

func (District) TableName() string {
	return "district"
}

type District struct {
	DistrictID   int    `json:"district_id"`
	DistrictName string `json:"district_name"`
}
