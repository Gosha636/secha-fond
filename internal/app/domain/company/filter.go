// Фильтры по выручке, росту показателей, ЭКГ и общественному капиталу.
package company

import (
	"math"
)

// Filters - условия отбора. nil в любом поле, кроме OKVEDs, означает,
// что соответствующий фильтр выключен.
type Filters struct {
	OKVEDs                   []string
	MinRevenue               *float64 // млн руб., включительно
	MaxRevenue               *float64 // млн руб., включительно
	MinProfitGrowth          *float64 // %
	MinRevenueGrowth         *float64 // %
	MinECGScore              *float64 // баллы, включительно
	MaxECGScore              *float64 // баллы, включительно
	PublicCapitalParticipant *bool    // true - только участники реестра
}

// Row - проверенная компания с полученными из источников данными.
type Row struct {
	Company             Company
	GirboSource         Source
	Fin                 Financials
	FinErr              error
	ECG                 *ECG
	ECGSource           Source
	ECGErr              error
	PublicCapital       PublicCapital
	PublicCapitalSource Source
	PublicCapitalErr    error
	Outcome             Outcome
}

// CheckResult - результат проверки одного фильтра.
type CheckResult int

const (
	CheckPassed CheckResult = iota
	CheckFailed
	CheckUnknown // данных для проверки не хватает
)

// Outcome - итог проверки компании по всем фильтрам.
type Outcome int

const (
	OutcomeMatched Outcome = iota
	OutcomeExcluded
	OutcomeNeedsReview
)

// HasRevenueFilter сообщает, включён ли фильтр по выручке.
func (f Filters) HasRevenueFilter() bool {
	return f.MinRevenue != nil || f.MaxRevenue != nil
}

// HasProfitGrowthFilter сообщает, включён ли фильтр роста прибыли.
func (f Filters) HasProfitGrowthFilter() bool {
	return f.MinProfitGrowth != nil
}

// HasRevenueGrowthFilter сообщает, включён ли фильтр роста выручки.
func (f Filters) HasRevenueGrowthFilter() bool {
	return f.MinRevenueGrowth != nil
}

// HasGrowthFilter сообщает, включён ли хотя бы один фильтр роста.
func (f Filters) HasGrowthFilter() bool {
	return f.HasProfitGrowthFilter() || f.HasRevenueGrowthFilter()
}

// HasECGFilter сообщает, включён ли фильтр по ЭКГ-рейтингу.
func (f Filters) HasECGFilter() bool {
	return f.MinECGScore != nil || f.MaxECGScore != nil
}

// HasPublicCapitalFilter сообщает, включён ли фильтр участников
// реестра АНО «Общественный капитал».
func (f Filters) HasPublicCapitalFilter() bool {
	return f.PublicCapitalParticipant != nil && *f.PublicCapitalParticipant
}

// CheckRevenue проверяет выручку (млн руб.) по включённому фильтру.
func (f Filters) CheckRevenue(revenue *float64) CheckResult {
	if !f.HasRevenueFilter() {
		return CheckPassed
	}
	if revenue == nil {
		return CheckUnknown
	}
	if f.MinRevenue != nil && *revenue < *f.MinRevenue {
		return CheckFailed
	}
	if f.MaxRevenue != nil && *revenue > *f.MaxRevenue {
		return CheckFailed
	}

	return CheckPassed
}

func checkMin(value *float64, min *float64) CheckResult {
	if min == nil {
		return CheckPassed
	}
	if value == nil {
		return CheckUnknown
	}
	if *value < *min {
		return CheckFailed
	}

	return CheckPassed
}

// CheckProfitGrowth проверяет рост прибыли (%).
func (f Filters) CheckProfitGrowth(value *float64) CheckResult {
	return checkMin(value, f.MinProfitGrowth)
}

// CheckRevenueGrowth проверяет рост выручки (%).
func (f Filters) CheckRevenueGrowth(value *float64) CheckResult {
	return checkMin(value, f.MinRevenueGrowth)
}

// CheckECG проверяет балл ЭКГ-рейтинга.
func (f Filters) CheckECG(score *float64) CheckResult {
	if !f.HasECGFilter() {
		return CheckPassed
	}
	if score == nil {
		return CheckUnknown
	}
	if f.MinECGScore != nil && *score < *f.MinECGScore {
		return CheckFailed
	}
	if f.MaxECGScore != nil && *score > *f.MaxECGScore {
		return CheckFailed
	}

	return CheckPassed
}

// CheckPublicCapital проверяет участие в реестре общественного капитала.
func (f Filters) CheckPublicCapital(participant *bool) CheckResult {
	if !f.HasPublicCapitalFilter() {
		return CheckPassed
	}
	if participant == nil {
		return CheckUnknown
	}
	if !*participant {
		return CheckFailed
	}

	return CheckPassed
}

// Combine объединяет результаты фильтров: известное непрохождение важнее
// неизвестности, иначе при любой неизвестности нужна ручная проверка.
func Combine(results ...CheckResult) Outcome {
	unknown := false

	for _, result := range results {
		switch result {
		case CheckFailed:
			return OutcomeExcluded
		case CheckUnknown:
			unknown = true
		}
	}

	if unknown {
		return OutcomeNeedsReview
	}

	return OutcomeMatched
}

// CheckRow проверяет компанию по всем включённым фильтрам.
func (f Filters) CheckRow(row Row) Outcome {
	return Combine(
		f.CheckRevenue(row.RevenueValue()),
		f.CheckProfitGrowth(row.ProfitGrowthValue()),
		f.CheckRevenueGrowth(row.RevenueGrowthValue()),
		f.CheckECG(row.ECGValue()),
		f.CheckPublicCapital(row.ParticipantValue()),
	)
}

// Growth считает рост в процентах. ok = false, если посчитать нельзя.
func Growth(now, prev *float64) (percent float64, ok bool) {
	if now == nil || prev == nil || *prev <= 0 {
		return 0, false
	}

	// Оставляем одну цифру после запятой, как в отчёте.
	percent = (*now - *prev) / *prev * 100

	return math.Round(percent*10) / 10, true
}
