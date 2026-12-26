package company

import "testing"

func ptr(v float64) *float64 { return &v }

func boolPtr(v bool) *bool { return &v }

func TestGrowth(t *testing.T) {
	percent, ok := Growth(ptr(250), ptr(200))
	if !ok || percent != 25 {
		t.Fatalf("Growth = %v, %v; ожидалось 25, true", percent, ok)
	}

	if _, ok := Growth(nil, ptr(200)); ok {
		t.Fatal("без текущего значения рост не считается")
	}
	if _, ok := Growth(ptr(250), ptr(0)); ok {
		t.Fatal("при нулевой базе рост не считается")
	}
}

func TestFilterChecks(t *testing.T) {
	filters := Filters{
		MinRevenue:               ptr(120),
		MaxRevenue:               ptr(800),
		MinProfitGrowth:          ptr(10),
		MinECGScore:              ptr(51),
		MaxECGScore:              ptr(80),
		PublicCapitalParticipant: boolPtr(true),
	}

	if got := filters.CheckRevenue(ptr(500)); got != CheckPassed {
		t.Fatalf("выручка 500 должна проходить, получено %v", got)
	}
	if got := filters.CheckRevenue(ptr(800.1)); got != CheckFailed {
		t.Fatalf("выручка 800.1 не должна проходить, получено %v", got)
	}
	if got := filters.CheckRevenue(nil); got != CheckUnknown {
		t.Fatalf("без выручки результат должен быть unknown, получено %v", got)
	}

	if got := filters.CheckProfitGrowth(ptr(10)); got != CheckPassed {
		t.Fatalf("рост 10 должен проходить, получено %v", got)
	}
	if got := filters.CheckProfitGrowth(ptr(9.9)); got != CheckFailed {
		t.Fatalf("рост 9.9 не должен проходить, получено %v", got)
	}
	if got := filters.CheckProfitGrowth(nil); got != CheckUnknown {
		t.Fatalf("без роста результат должен быть unknown, получено %v", got)
	}

	if got := filters.CheckECG(ptr(67)); got != CheckPassed {
		t.Fatalf("ЭКГ 67 должна проходить, получено %v", got)
	}
	if got := filters.CheckECG(ptr(81)); got != CheckFailed {
		t.Fatalf("ЭКГ 81 не должна проходить, получено %v", got)
	}
	if got := filters.CheckECG(nil); got != CheckUnknown {
		t.Fatalf("без ЭКГ результат должен быть unknown, получено %v", got)
	}

	if got := filters.CheckPublicCapital(boolPtr(true)); got != CheckPassed {
		t.Fatalf("участник должен проходить, получено %v", got)
	}
	if got := filters.CheckPublicCapital(boolPtr(false)); got != CheckFailed {
		t.Fatalf("не участник не должен проходить, получено %v", got)
	}
	if got := filters.CheckPublicCapital(nil); got != CheckUnknown {
		t.Fatalf("без данных реестра результат должен быть unknown, получено %v", got)
	}
}

func TestDisabledFiltersPass(t *testing.T) {
	filters := Filters{}

	if filters.CheckRevenue(nil) != CheckPassed ||
		filters.CheckProfitGrowth(nil) != CheckPassed ||
		filters.CheckRevenueGrowth(nil) != CheckPassed ||
		filters.CheckECG(nil) != CheckPassed ||
		filters.CheckPublicCapital(nil) != CheckPassed {
		t.Fatal("выключенные фильтры должны пропускать компанию без данных")
	}
}

func TestCombine(t *testing.T) {
	if got := Combine(CheckPassed, CheckPassed); got != OutcomeMatched {
		t.Fatalf("ожидался matched, получено %v", got)
	}
	if got := Combine(CheckPassed, CheckUnknown); got != OutcomeNeedsReview {
		t.Fatalf("ожидался needsReview, получено %v", got)
	}
	if got := Combine(CheckUnknown, CheckFailed); got != OutcomeExcluded {
		t.Fatalf("известное непрохождение должно давать excluded, получено %v", got)
	}
}
