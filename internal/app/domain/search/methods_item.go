package search

import "secha-fond/internal/app/domain/company"

// BuildItem собирает компанию в ответ API с показателями и ссылками на источники.
func BuildItem(row company.Row) Item {
	sources := buildSources(row)
	girboRefs := sourceRefs(row.GirboSource)

	return Item{
		CompanyID:                row.Company.ID,
		INN:                      row.Company.INN,
		Name:                     row.Company.Name,
		OKVED:                    row.Company.OKVED,
		Region:                   row.Company.Region,
		URL:                      row.GirboSource.URL,
		Sources:                  sources,
		Revenue:                  revenueIndicator(row, girboRefs),
		RevenueGrowth:            revenueGrowthIndicator(row, girboRefs),
		Profit:                   profitIndicator(row, girboRefs),
		ProfitGrowth:             profitGrowthIndicator(row, girboRefs),
		ECG:                      ecgIndicator(row, sourceRefs(row.ECGSource)),
		PublicCapitalParticipant: publicCapitalIndicator(row, sourceRefs(row.PublicCapitalSource)),
		NeedsReview:              row.Outcome == company.OutcomeNeedsReview,
	}
}

func sourceRefs(source company.Source) []string {
	if source.ID == "" {
		return nil
	}

	return []string{source.ID}
}
