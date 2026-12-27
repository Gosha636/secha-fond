package search

import "secha-fond/internal/app/domain/company"

// BuildItem собирает компанию в ответ API с показателями и ссылками на источники.
func BuildItem(row company.Row) Item {
	return Item{
		CompanyID:                row.Company.ID,
		INN:                      row.Company.INN,
		Name:                     row.Company.Name,
		OKVED:                    row.Company.OKVED,
		Region:                   row.Company.Region,
		Source:                   row.GirboSource,
		Revenue:                  revenueIndicator(row, row.GirboSource),
		RevenueGrowth:            revenueGrowthIndicator(row, row.GirboSource),
		Profit:                   profitIndicator(row, row.GirboSource),
		ProfitGrowth:             profitGrowthIndicator(row, row.GirboSource),
		ECG:                      ecgIndicator(row, row.ECGSource),
		PublicCapitalParticipant: publicCapitalIndicator(row, row.PublicCapitalSource),
		NeedsReview:              row.Outcome == company.OutcomeNeedsReview,
	}
}
