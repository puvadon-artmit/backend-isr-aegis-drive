package models

type Car_InsuranceResp struct {
	CarID    string `json:"car_id"`
	Model    string `json:"model"`
	SubModel string `json:"sub_model"`
	Year     int    `json:"year"`
	Brand    string `json:"brand"`
}

type Car_InsuranceReq struct {
	// CarID                 string   `json:"car_id"`
	Model                 string   `json:"model"`
	SubModel              string   `json:"sub_model"`
	Year                  int      `json:"year"`
	Price                 float64  `json:"price"`
	Level                 int      `json:"level"`
	Repair                string   `json:"repair"`
	Fund                  float64  `json:"fund"`
	FirstDamages          float64  `json:"first_damages"`
	CarType               string   `json:"car_type"`
	Extras                []string `gorm:"type:_text" json:"extras"`
	InsuranceCompanyName  string   `json:"company"`
	InsuranceCompanyImage string   `json:"insurance_company_image"`
	PlanID                string   `json:"plan_id"`
}

type Car_InsuranceFilterReq struct {
	Model    string `json:"model"`
	SubModel string `json:"sub_model"`
	Year     int    `json:"year"`
	Brand    string `json:"brand"`
}

type Car_InsuranceFilterMatchReq struct {
	CarID    string `json:"car_id"`
	Model    string `json:"model"`
	SubModel string `json:"sub_model"`
	Year     int    `json:"year"`
	Brand    string `json:"brand"`
}

type SubModel struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	SumInsure string `json:"suminsure"`
}

type YearModel struct {
	SubModels []SubModel `json:"submodels"`
}

// CarInsuranceRequest เป็นโมเดลหลักที่เก็บข้อมูลแบรนด์และปีของรถ
type CarInsuranceRequest map[string]map[string]YearModel

type Car_InsuranceAdminReq struct {
	CarID    string `json:"car_id"`
	Model    string `json:"model"`
	SubModel string `json:"sub_model"`
	Year     int    `json:"year"`
	Brand    string `json:"brand"`
	CarType  string `json:"car_type"`
}
