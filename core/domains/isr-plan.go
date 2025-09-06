package domains

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type InsurancePlan struct {
	PlanID                      string         `gorm:"type:uuid;primaryKey" json:"plan_id"`
	Company                     string         `json:"company"`
	Price                       float64        `json:"price"`
	Level                       int            `json:"level"`
	Repair                      string         `json:"repair"`
	Fund                        float64        `json:"fund"`
	FirstDamages                float64        `json:"first_damages"`
	Extras                      pq.StringArray `gorm:"type:_text" json:"extras"`
	Damaged_car                 int            `json:"damaged_car"`                 //รถเสียหาย
	Lost_vehicle                int            `json:"lost_vehicle"`                // รถสูญหาย/ไฟไหม้
	Ext_Life_Per_Person         int            `json:"ext_life_per_person"`         // ชีวิตบุคคลภายนอกต่อคน
	Outsider_Life_Per_Time      int            `json:"outsider_life_per_time"`      // ชีวิตบุคคลภายนอกต่อครั้ง
	Third_Party_Property        int            `json:"third_party_property"`        // ทรัพย์สินบุคคลภายนอก
	Deductible_Property_Damage  string         `json:"deductible_property_damage"`  // ค่าเสียหายส่วนแรก กรณีทรัพย์สิน
	Personal_Accident           string         `json:"personal_accident"`           // อุบัติเหตุส่วนบุคคล
	Medical_Expenses_Per_Person string         `json:"medical_expenses_per_person"` // ค่ารักษาพยาบาลต่อคน
	Driver_Bail                 int            `json:"driver_bail"`                 // ประกันตัวผู้ขับขี่
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
	DeletedAt                   gorm.DeletedAt
	InsuranceCompanyID          string `json:"insurance_company_id"`
	InsuranceCompany            InsuranceCompany
	Car_Insurance               []Car_Insurance `gorm:"many2many:car_insurance_plans"`
}

type CarInsurancePlan struct {
	CarInsuranceCarID   string `gorm:"type:uuid;primaryKey" json:"car_insurance_car_id"`
	InsurancePlanPlanID string `gorm:"type:uuid;primaryKey" json:"insurance_plan_plan_id"`
}
