package search

import (
	"errors"

	"secha-fond/internal/app/domain/company"
)

func revenueIndicator(row company.Row, source Source) RevenueIndicator {
	ind := RevenueIndicator{
		Value:  row.RevenueValue(),
		Year:   row.Year(),
		Source: source,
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

func profitIndicator(row company.Row, source Source) RevenueIndicator {
	ind := RevenueIndicator{
		Value:  row.ProfitValue(),
		Year:   row.Year(),
		Source: source,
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

func revenueGrowthIndicator(row company.Row, source Source) GrowthIndicator {
	fromYear, toYear := row.GrowthYears()
	ind := GrowthIndicator{
		Value:    row.RevenueGrowthValue(),
		FromYear: fromYear,
		ToYear:   toYear,
		Source:   source,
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

func profitGrowthIndicator(row company.Row, source Source) GrowthIndicator {
	fromYear, toYear := row.GrowthYears()
	ind := GrowthIndicator{
		Value:    row.ProfitGrowthValue(),
		FromYear: fromYear,
		ToYear:   toYear,
		Source:   source,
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

func ecgIndicator(row company.Row, source Source) ECGIndicator {
	ind := ECGIndicator{
		Value:  row.ECGValue(),
		Source: source,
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

func publicCapitalIndicator(row company.Row, source Source) PublicCapitalIndicator {
	ind := PublicCapitalIndicator{
		Value:  row.ParticipantValue(),
		Source: source,
	}

	if row.PublicCapitalErr != nil {
		ind.Error = ErrCodeSourceUnavailable
	}

	return ind
}
