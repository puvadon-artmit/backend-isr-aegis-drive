package domains

type Car_Insurance struct {
	CarID          string `gorm:"type:uuid;primaryKey"`
	Model          string
	SubModel       string
	Year           int
	Brand          string
	CarType        string
	InsurancePlans []InsurancePlan `gorm:"many2many:car_insurance_plans"`
}
