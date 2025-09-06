package models

type InsuranceCompanyReq struct {
	InsuranceCompanyName  string
	InsuranceCompanyImage string
}

type InsuranceCompanyAdminReq struct {
	InsuranceCompanyID    string
	InsuranceCompanyName  string
	InsuranceCompanyImage string
}

type InsuranceCompanyResp struct {
	InsuranceCompanyID    string
	InsuranceCompanyName  string
	InsuranceCompanyImage string
}
