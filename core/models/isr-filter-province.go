package models

type Geography struct {
	GeoID   int    `json:"geo_id"`
	GeoName string `json:"geo_name"`
}

type Province struct {
	ProvinceID   int    `json:"province_id"`
	ProvinceName string `json:"province_name"`
}

type District struct {
	DistrictID   int    `json:"district_id"`
	DistrictName string `json:"district_name"`
}
