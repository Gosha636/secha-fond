package company

import (
	"strconv"
	"strings"
)

// Year возвращает год последней отчётности компании.
func (r Row) Year() *int {
	if year := parseYear(r.Fin.Year); year != nil {
		return year
	}

	return parseYear(r.Company.Report.Period)
}

// GrowthYears возвращает годы расчёта динамики: предыдущий и текущий.
func (r Row) GrowthYears() (fromYear, toYear *int) {
	year := r.Year()
	if year == nil {
		return nil, nil
	}

	prev := *year - 1

	return &prev, year
}

// RevenueValue возвращает выручку в млн руб. с fallback на данные поиска.
func (r Row) RevenueValue() *float64 {
	if r.FinErr == nil && r.Fin.Revenue != nil {
		v := *r.Fin.Revenue / 1000

		return &v
	}
	if r.Company.Report.GainSum != nil {
		v := r.Company.Revenue()

		return &v
	}

	return nil
}

// ProfitValue возвращает прибыль в млн руб.
func (r Row) ProfitValue() *float64 {
	if r.FinErr != nil || r.Fin.Profit == nil {
		return nil
	}

	v := *r.Fin.Profit / 1000

	return &v
}

// RevenueGrowthValue возвращает рост выручки в процентах.
func (r Row) RevenueGrowthValue() *float64 {
	return growthValue(r.FinErr, r.Fin.Revenue, r.Fin.RevenuePrev)
}

// ProfitGrowthValue возвращает рост прибыли в процентах.
func (r Row) ProfitGrowthValue() *float64 {
	return growthValue(r.FinErr, r.Fin.Profit, r.Fin.ProfitPrev)
}

// ECGValue возвращает балл ЭКГ-рейтинга.
func (r Row) ECGValue() *float64 {
	if r.ECGErr != nil || r.ECG == nil {
		return nil
	}

	return r.ECG.Score
}

// ParticipantValue возвращает участие в реестре общественного капитала.
func (r Row) ParticipantValue() *bool {
	if r.PublicCapitalErr != nil {
		return nil
	}

	v := r.PublicCapital.Participant

	return &v
}

func growthValue(finErr error, now, prev *float64) *float64 {
	if finErr != nil {
		return nil
	}

	v, ok := Growth(now, prev)
	if !ok {
		return nil
	}

	return &v
}

func parseYear(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	year, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}

	return &year
}
