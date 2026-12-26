// Контракт и доменные типы поиска компаний.
package search

import (
	"errors"
	"strings"

	"secha-fond/internal/app/domain/company"
)

const (
	DefaultLimit = 20
)

// Criteria - параметры поиска компаний.
// Все фильтры, кроме OKVEDs, необязательные: nil/не передано - фильтр выключен.
type Criteria struct {
	OKVEDs             []string       `json:"okveds"`
	Filter             FilterCriteria `json:"filters"`
	Limit              int            `json:"limit"`              // 0 - значение по умолчанию
	ExcludeNeedsReview bool           `json:"excludeNeedsReview"` // исключать needsReview из items
}

// FilterCriteria - условия отбора из запроса.
type FilterCriteria struct {
	Revenue                  *RangeFilter `json:"revenue,omitempty"`
	ProfitGrowth             *MinFilter   `json:"profitGrowth,omitempty"`
	RevenueGrowth            *MinFilter   `json:"revenueGrowth,omitempty"`
	ECGScore                 *RangeFilter `json:"ecgScore,omitempty"`
	PublicCapitalParticipant *bool        `json:"publicCapitalParticipant,omitempty"`
}

type RangeFilter struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

type MinFilter struct {
	Min *float64 `json:"min,omitempty"`
}

// OKVEDCodes возвращает список кодов ОКВЭД без пустых значений и дублей.
func (c Criteria) OKVEDCodes() []string {
	codes := make([]string, 0, len(c.OKVEDs))
	seen := make(map[string]bool, len(c.OKVEDs))

	for _, code := range c.OKVEDs {
		code = strings.TrimSpace(code)
		if code == "" || seen[code] {
			continue
		}

		seen[code] = true
		codes = append(codes, code)
	}

	return codes
}

func (c Criteria) Validate() error {
	if len(c.OKVEDCodes()) == 0 {
		return errors.New("укажите хотя бы один код в okveds")
	}

	if c.Filter.Revenue != nil {
		if err := validateRange("revenue", c.Filter.Revenue); err != nil {
			return err
		}
	}

	if c.Filter.ECGScore != nil {
		if err := validateRange("ecgScore", c.Filter.ECGScore); err != nil {
			return err
		}
	}

	if c.Limit < 0 {
		return errors.New("limit не может быть отрицательным")
	}

	return nil
}

func validateRange(name string, r *RangeFilter) error {
	if r.Min != nil && *r.Min < 0 {
		return errors.New(name + ".min не может быть отрицательным")
	}
	if r.Max != nil && *r.Max < 0 {
		return errors.New(name + ".max не может быть отрицательным")
	}
	if r.Min != nil && r.Max != nil && *r.Min > *r.Max {
		return errors.New(name + ".min не может быть больше " + name + ".max")
	}

	return nil
}

// WithDefaults заполняет значения по умолчанию.
func (c Criteria) WithDefaults() Criteria {
	if c.Limit == 0 {
		c.Limit = DefaultLimit
	}

	return c
}

// Filters переводит критерии поиска в доменные фильтры.
func (c Criteria) Filters() company.Filters {
	f := company.Filters{
		OKVEDs:                   c.OKVEDCodes(),
		PublicCapitalParticipant: c.Filter.PublicCapitalParticipant,
	}

	if c.Filter.Revenue != nil {
		f.MinRevenue = c.Filter.Revenue.Min
		f.MaxRevenue = c.Filter.Revenue.Max
	}
	if c.Filter.ProfitGrowth != nil {
		f.MinProfitGrowth = c.Filter.ProfitGrowth.Min
	}
	if c.Filter.RevenueGrowth != nil {
		f.MinRevenueGrowth = c.Filter.RevenueGrowth.Min
	}
	if c.Filter.ECGScore != nil {
		f.MinECGScore = c.Filter.ECGScore.Min
		f.MaxECGScore = c.Filter.ECGScore.Max
	}

	return f
}

const (
	ErrCodeDataNotFound               = "data_not_found"
	ErrCodeInsufficientHistoricalData = "insufficient_historical_data"
	ErrCodeSourceUnavailable          = "source_unavailable"
)

// Source - источник данных компании.
// Показатели ссылаются на него по id из Item.Sources.
type Source = company.Source

type RevenueIndicator struct {
	Value   *float64 `json:"value"`
	Sources []string `json:"sources"`
	Year    *int     `json:"year,omitempty"`
	Error   string   `json:"error,omitempty"`
}

type GrowthIndicator struct {
	Value   *float64 `json:"value"`
	Sources []string `json:"sources"`
	Years   []int    `json:"years,omitempty"` // [предыдущий, текущий]
	Error   string   `json:"error,omitempty"`
}

type ECGIndicator struct {
	Value   *float64 `json:"value"`
	Sources []string `json:"sources"`
	Error   string   `json:"error,omitempty"`
}

type PublicCapitalIndicator struct {
	Value   *bool    `json:"value"`
	Sources []string `json:"sources"`
	Error   string   `json:"error,omitempty"`
}

// Item - одна компания в ответе API.
type Item struct {
	CompanyID                int64                  `json:"companyId"`
	INN                      string                 `json:"inn"`
	Name                     string                 `json:"name"`
	OKVED                    string                 `json:"okved"`
	Region                   string                 `json:"region"`
	URL                      string                 `json:"url"`
	Sources                  []Source               `json:"sources"`
	Revenue                  RevenueIndicator       `json:"revenue"`
	RevenueGrowth            GrowthIndicator        `json:"revenueGrowth"`
	Profit                   RevenueIndicator       `json:"profit"`
	ProfitGrowth             GrowthIndicator        `json:"profitGrowth"`
	ECG                      ECGIndicator           `json:"ecg"`
	PublicCapitalParticipant PublicCapitalIndicator `json:"publicCapitalParticipant"`
	NeedsReview              bool                   `json:"needsReview"`
}

// Summary - итоги проверки до применения excludeNeedsReview.
type Summary struct {
	FoundByOkved int `json:"foundByOkved"`
	Checked      int `json:"checked"`
	Matched      int `json:"matched"`
	Excluded     int `json:"excluded"`
	NeedsReview  int `json:"needsReview"`
}

// Result - результат поиска.
type Result struct {
	Summary Summary `json:"summary"`
	Items   []Item  `json:"items"`
}
