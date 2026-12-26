package girbo_provider

import "secha-fond/internal/app/domain/company"

type searchResponse struct {
	Content    []company.Company `json:"content"`
	TotalPages int               `json:"totalPages"`
}

type financialPeriod struct {
	Period          string           `json:"period"`
	TypeCorrections []typeCorrection `json:"typeCorrections"`
}

type typeCorrection struct {
	Type       int `json:"type"`
	Correction struct {
		Result *company.Financials `json:"financialResult"`
	} `json:"correction"`
}
