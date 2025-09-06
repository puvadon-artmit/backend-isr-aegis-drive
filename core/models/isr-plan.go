package models

import (
	"time"
)

type InsurancePlanResp struct {
	PlanID       string   `json:"plan_id"`
	Company      string   `json:"company"`
	Price        float64  `json:"price"`
	Level        int      `json:"level"`
	Repair       string   `json:"repair"`
	Fund         float64  `json:"fund"`
	FirstDamages float64  `json:"first_damages"`
	Extras       []string `gorm:"type:_text" json:"extras"`

	Damaged_car                 int    `json:"damaged_car"`                 //รถเสียหาย
	Lost_vehicle                int    `json:"lost_vehicle"`                // รถสูญหาย/ไฟไหม้
	Ext_Life_Per_Person         int    `json:"ext_life_per_person"`         // ชีวิตบุคคลภายนอกต่อคน
	Outsider_Life_Per_Time      int    `json:"outsider_life_per_time"`      // ชีวิตบุคคลภายนอกต่อครั้ง
	Third_Party_Property        int    `json:"third_party_property"`        // ทรัพย์สินบุคคลภายนอก
	Deductible_Property_Damage  string `json:"deductible_property_damage"`  // ค่าเสียหายส่วนแรก กรณีทรัพย์สิน
	Personal_Accident           string `json:"personal_accident"`           // อุบัติเหตุส่วนบุคคล
	Medical_Expenses_Per_Person string `json:"medical_expenses_per_person"` // ค่ารักษาพยาบาลต่อคน
	Driver_Bail                 int    `json:"driver_bail"`

	CreatedAt time.Time

	InsuranceCompanyID string `json:"insurance_company_id"`
}

type InsurancePlanReq struct {
	// PlanID       string   `json:"plan_id"`
	Price        float64  `json:"price"`
	Level        int      `json:"level"`
	Repair       string   `json:"repair"`
	Fund         float64  `json:"fund"`
	FirstDamages float64  `json:"first_damages"`
	Extras       []string `gorm:"type:_text" json:"extras"`

	Damaged_car                 int    `json:"damaged_car"`                 //รถเสียหาย
	Lost_vehicle                int    `json:"lost_vehicle"`                // รถสูญหาย/ไฟไหม้
	Ext_Life_Per_Person         int    `json:"ext_life_per_person"`         // ชีวิตบุคคลภายนอกต่อคน
	Outsider_Life_Per_Time      int    `json:"outsider_life_per_time"`      // ชีวิตบุคคลภายนอกต่อครั้ง
	Third_Party_Property        int    `json:"third_party_property"`        // ทรัพย์สินบุคคลภายนอก
	Deductible_Property_Damage  string `json:"deductible_property_damage"`  // ค่าเสียหายส่วนแรก กรณีทรัพย์สิน
	Personal_Accident           string `json:"personal_accident"`           // อุบัติเหตุส่วนบุคคล
	Medical_Expenses_Per_Person string `json:"medical_expenses_per_person"` // ค่ารักษาพยาบาลต่อคน
	Driver_Bail                 int    `json:"driver_bail"`                 // ประกันตัวผู้ขับขี่

	InsuranceCompanyName  string `json:"company"`
	InsuranceCompanyImage string `json:"insurance_company_image"`
}

type InsurancePlanReqByID struct {
	PlanID                      string   `json:"plan_id"`
	Price                       float64  `json:"price"`
	Level                       int      `json:"level"`
	Repair                      string   `json:"repair"`
	Fund                        float64  `json:"fund"`
	FirstDamages                float64  `json:"first_damages"`
	Extras                      []string `gorm:"type:_text" json:"extras"`
	Damaged_car                 int      `json:"damaged_car"`
	Lost_vehicle                int      `json:"lost_vehicle"`
	Ext_Life_Per_Person         int      `json:"ext_life_per_person"`
	Outsider_Life_Per_Time      int      `json:"outsider_life_per_time"`
	Third_Party_Property        int      `json:"third_party_property"`
	Deductible_Property_Damage  string   `json:"deductible_property_damage"`
	Personal_Accident           string   `json:"personal_accident"`
	Medical_Expenses_Per_Person string   `json:"medical_expenses_per_person"`
	Driver_Bail                 int      `json:"driver_bail"`
	InsuranceCompanyName        string   `json:"company"`
	InsuranceCompanyImage       string   `json:"insurance_company_image"`
}

type InsurancePlanAndCarsReq struct {
	PlanID                string   `json:"plan_id"`
	Price                 float64  `json:"price"`
	Level                 int      `json:"level"`
	Repair                string   `json:"repair"`
	Fund                  float64  `json:"fund"`
	FirstDamages          float64  `json:"first_damages"`
	InsuranceCompanyName  string   `json:"company"`
	InsuranceCompanyImage string   `json:"insurance_company_image"`
	Models                []string `json:"models"`
	SubModels             []string `json:"sub_models"`
	CarID                 []string `json:"car_id"`
}

type MatchCarInsuranceRequest struct {
	CarID  string `json:"car_id" validate:"required,uuid"`
	PlanID string `json:"plan_id" validate:"required,uuid"`
}

type MatchCarsToPlanRequest struct {
	CarIDs []string `json:"car_ids"`
	PlanID string   `json:"plan_id"`
}
