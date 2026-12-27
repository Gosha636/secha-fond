// Доменная модель организации и её отчётности (данные ГИР БО ФНС).
package company

import "errors"

// ErrAccessBlocked - сайт ограничил доступ, продолжать запросы не нужно.
var ErrAccessBlocked = errors.New("сайт ограничил доступ")

// ErrECGNotFound - организация не найдена в ЭКГ-рейтинге.
var ErrECGNotFound = errors.New("ЭКГ-рейтинг не найден")

// ECG - рейтинг организации по данным ЭКГ-рейтинга.
type ECG struct {
	Score  *float64
	Source Source
}

// PublicCapital - запись организации в реестре общественного капитала.
type PublicCapital struct {
	Participant bool
	RegistryID  int64
	Source      Source
}

const SourceTypeExternal = "external"

// Source - источник данных компании.
type Source struct {
	Type string `json:"type"`
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

// Company - организация из результатов поиска.
type Company struct {
	ID     int64  `json:"id"`
	INN    string `json:"inn"`
	Name   string `json:"shortName"`
	OKVED  string `json:"okved2"`
	Region string `json:"region"`
	Report struct {
		Period  string   `json:"period"`
		GainSum *float64 `json:"gainSum"` // выручка, тыс. руб.
	} `json:"bfo"`
	Source Source `json:"-"`
}

// Financials - строки отчёта о финансовых результатах.
// nil означает, что значения в отчётности нет.
type Financials struct {
	Year        string
	Revenue     *float64 `json:"current2110"`
	RevenuePrev *float64 `json:"previous2110"`
	Profit      *float64 `json:"current2400"`
	ProfitPrev  *float64 `json:"previous2400"`
}
