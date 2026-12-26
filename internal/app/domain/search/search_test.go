package search

import (
	"reflect"
	"strings"
	"testing"
)

func ptr(v float64) *float64 { return &v }

func TestOKVEDCodes(t *testing.T) {
	criteria := Criteria{
		OKVEDs: []string{" 21 ", "", "62", "21", "63", "62"},
	}

	got := criteria.OKVEDCodes()
	want := []string{"21", "62", "63"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("OKVEDCodes() = %v, ожидалось %v", got, want)
	}
}

func TestValidateOKVEDs(t *testing.T) {
	err := (Criteria{OKVEDs: []string{" ", ""}}).Validate()
	if err == nil || !strings.Contains(err.Error(), "okved") {
		t.Fatalf("ожидалась ошибка про okved, получено %v", err)
	}

	if err := (Criteria{OKVEDs: []string{"62"}}).Validate(); err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}
}

func TestFiltersMapping(t *testing.T) {
	enabled := true
	criteria := Criteria{
		OKVEDs: []string{"21", "62"},
		Filter: FilterCriteria{
			Revenue:                  &RangeFilter{Min: ptr(120), Max: ptr(800)},
			ProfitGrowth:             &MinFilter{Min: ptr(10)},
			RevenueGrowth:            &MinFilter{Min: ptr(5)},
			ECGScore:                 &RangeFilter{Min: ptr(51), Max: ptr(80)},
			PublicCapitalParticipant: &enabled,
		},
	}

	filters := criteria.Filters()
	if !reflect.DeepEqual(filters.OKVEDs, []string{"21", "62"}) {
		t.Fatalf("filters.OKVEDs = %v", filters.OKVEDs)
	}
	if filters.MinRevenue == nil || *filters.MinRevenue != 120 || filters.MaxRevenue == nil || *filters.MaxRevenue != 800 {
		t.Fatalf("неверный диапазон выручки: %v..%v", filters.MinRevenue, filters.MaxRevenue)
	}
	if filters.MinProfitGrowth == nil || *filters.MinProfitGrowth != 10 {
		t.Fatalf("неверный фильтр роста прибыли: %v", filters.MinProfitGrowth)
	}
	if filters.MinRevenueGrowth == nil || *filters.MinRevenueGrowth != 5 {
		t.Fatalf("неверный фильтр роста выручки: %v", filters.MinRevenueGrowth)
	}
	if filters.MinECGScore == nil || *filters.MinECGScore != 51 || filters.MaxECGScore == nil || *filters.MaxECGScore != 80 {
		t.Fatalf("неверный диапазон ЭКГ: %v..%v", filters.MinECGScore, filters.MaxECGScore)
	}
	if filters.PublicCapitalParticipant == nil || !*filters.PublicCapitalParticipant {
		t.Fatalf("неверный флаг общественного капитала: %v", filters.PublicCapitalParticipant)
	}
}

func TestValidateRanges(t *testing.T) {
	if err := (Criteria{
		OKVEDs: []string{"21"},
		Filter: FilterCriteria{Revenue: &RangeFilter{Min: ptr(801), Max: ptr(800)}},
	}).Validate(); err == nil {
		t.Fatal("ожидалась ошибка revenue.min > revenue.max")
	}

	if err := (Criteria{
		OKVEDs: []string{"21"},
		Filter: FilterCriteria{ECGScore: &RangeFilter{Min: ptr(81), Max: ptr(80)}},
	}).Validate(); err == nil {
		t.Fatal("ожидалась ошибка ecgScore.min > ecgScore.max")
	}

	if err := (Criteria{
		OKVEDs: []string{"21"},
		Filter: FilterCriteria{
			Revenue:  &RangeFilter{Min: ptr(120), Max: ptr(800)},
			ECGScore: &RangeFilter{Min: ptr(51), Max: ptr(80)},
		},
	}).Validate(); err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}
}
