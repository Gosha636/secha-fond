package search

import (
	"errors"

	"secha-fond/internal/app/domain/company"
)

func revenueIndicator(row company.Row, sources []string) RevenueIndicator {
	ind := RevenueIndicator{
		Value:   row.RevenueValue(),
		Sources: sources,
		Year:    row.Year(),
	}

	if ind.Value != nil {
		return ind
	}
	if row.FinErr != nil {
		ind.Error = ErrCodeSourceUnavailable
	} else {
		ind.Error = ErrCodeDataNotFound
	}

	return ind
}

func profitIndicator(row company.Row, sources []string) RevenueIndicator {
	ind := RevenueIndicator{
		Value:   row.ProfitValue(),
		Sources: sources,
		Year:    row.Year(),
	}

	if ind.Value != nil {
		return ind
	}
	if row.FinErr != nil {
		ind.Error = ErrCodeSourceUnavailable
	} else {
		ind.Error = ErrCodeDataNotFound
	}

	return ind
}

func revenueGrowthIndicator(row company.Row, sources []string) GrowthIndicator {
	ind := GrowthIndicator{
		Value:   row.RevenueGrowthValue(),
		Sources: sources,
		Years:   row.GrowthYears(),
	}

	if ind.Value != nil {
		return ind
	}
	if row.FinErr != nil {
		ind.Error = ErrCodeSourceUnavailable
	} else {
		ind.Error = ErrCodeInsufficientHistoricalData
	}

	return ind
}

func profitGrowthIndicator(row company.Row, sources []string) GrowthIndicator {
	ind := GrowthIndicator{
		Value:   row.ProfitGrowthValue(),
		Sources: sources,
		Years:   row.GrowthYears(),
	}

	if ind.Value != nil {
		return ind
	}
	if row.FinErr != nil {
		ind.Error = ErrCodeSourceUnavailable
	} else {
		ind.Error = ErrCodeInsufficientHistoricalData
	}

	return ind
}

func ecgIndicator(row company.Row, sources []string) ECGIndicator {
	ind := ECGIndicator{
		Value:   row.ECGValue(),
		Sources: sources,
	}

	if row.ECGErr != nil {
		if errors.Is(row.ECGErr, company.ErrECGNotFound) {
			ind.Error = ErrCodeDataNotFound
		} else {
			ind.Error = ErrCodeSourceUnavailable
		}

		return ind
	}
	if ind.Value == nil {
		ind.Error = ErrCodeDataNotFound

		return ind
	}

	return ind
}

func publicCapitalIndicator(row company.Row, sources []string) PublicCapitalIndicator {
	ind := PublicCapitalIndicator{
		Value:   row.ParticipantValue(),
		Sources: sources,
	}

	if row.PublicCapitalErr != nil {
		ind.Error = ErrCodeSourceUnavailable
	}

	return ind
}
