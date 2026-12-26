package search_service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"testing"

	"secha-fond/internal/app/domain/company"
	"secha-fond/internal/app/domain/search"
)

type fakeGirbo struct {
	companies  []company.Company
	financials map[int64]company.Financials
	finErrors  map[int64]error
}

func (f *fakeGirbo) Search(_ context.Context, _ []string) ([]company.Company, error) {
	return f.companies, nil
}

func (f *fakeGirbo) Financials(_ context.Context, id int64) (company.Financials, error) {
	if err := f.finErrors[id]; err != nil {
		return company.Financials{}, err
	}

	return f.financials[id], nil
}

type fakeECG struct {
	ratings map[string]company.ECG
	errs    map[string]error
}

func (f *fakeECG) Rating(_ context.Context, inn string) (company.ECG, error) {
	source := company.Source{
		ID:  "ecg_registry",
		URL: "https://xn----etbbhpfd3axw8i.xn--p1ai/companies/" + inn,
	}
	if err := f.errs[inn]; err != nil {
		return company.ECG{Source: source}, err
	}
	ecg, ok := f.ratings[inn]
	if !ok {
		return company.ECG{Source: source}, company.ErrECGNotFound
	}
	ecg.Source = source

	return ecg, nil
}

type fakePublicCapital struct {
	records map[string]company.PublicCapital
	errs    map[string]error
}

func (f *fakePublicCapital) Lookup(_ context.Context, inn string) (company.PublicCapital, error) {
	source := company.Source{
		ID:  "public_capital_registry",
		URL: "https://ano-capital.ru/registry",
	}
	if err := f.errs[inn]; err != nil {
		return company.PublicCapital{Source: source}, err
	}

	record := f.records[inn]
	if record.Participant && record.RegistryID > 0 {
		source.URL += "/" + strconv.FormatInt(record.RegistryID, 10)
	}
	record.Source = source

	return record, nil
}

func fptr(v float64) *float64 { return &v }

func testCompany(id int64, inn string, gainThousands float64) company.Company {
	c := company.Company{
		ID:    id,
		INN:   inn,
		Name:  "Компания " + inn,
		OKVED: "21.20",
		Source: company.Source{
			ID:  "girbo",
			URL: "https://bo.nalog.gov.ru/organizations-card/" + strconv.FormatInt(id, 10),
		},
	}
	c.Report.GainSum = fptr(gainThousands)

	return c
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
}

func baseCriteria(filters search.FilterCriteria, limit int, exclude bool) search.Criteria {
	return search.Criteria{
		OKVEDs:             []string{"21"},
		Filter:             filters,
		Limit:              limit,
		ExcludeNeedsReview: exclude,
	}
}

func TestSearchContractSummaryAndNeedsReview(t *testing.T) {
	svc, criteria := mainSearchFixture()
	result, err := svc.Search(context.Background(), criteria)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	assertMainSummary(t, result)
	if len(result.Items) != 2 {
		t.Fatalf("ожидалось 2 компании (matched + needsReview), получено %d", len(result.Items))
	}
	if result.Items[0].INN != "100" || result.Items[0].NeedsReview {
		t.Fatalf("первая компания неверная: %+v", result.Items[0])
	}
	if result.Items[1].INN != "300" || !result.Items[1].NeedsReview {
		t.Fatalf("вторая компания должна быть needsReview: %+v", result.Items[1])
	}
	assertNeedsReviewItem(t, result.Items[1])

	criteria.ExcludeNeedsReview = true
	result, err = svc.Search(context.Background(), criteria)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.Summary.NeedsReview != 1 || len(result.Items) != 1 || result.Items[0].INN != "100" {
		t.Fatalf("excludeNeedsReview не должен менять summary и должен исключать needsReview из items: %+v, items=%+v", result.Summary, result.Items)
	}
}

func mainSearchFixture() (*Service, search.Criteria) {
	girbo := &fakeGirbo{
		companies: []company.Company{
			testCompany(1, "100", 500000),
			testCompany(2, "200", 1000000),
			testCompany(3, "300", 400000),
			testCompany(4, "400", 300000),
			testCompany(5, "500", 200000), // не должна проверяться из-за limit=4
		},
		financials: map[int64]company.Financials{
			1: {Year: "2025", Revenue: fptr(500000), RevenuePrev: fptr(400000), Profit: fptr(250000), ProfitPrev: fptr(200000)},
			2: {Year: "2025", Revenue: fptr(1000000), RevenuePrev: fptr(400000), Profit: fptr(250000), ProfitPrev: fptr(200000)},
			3: {Year: "2025", Revenue: fptr(400000), RevenuePrev: fptr(400000), Profit: fptr(220000), ProfitPrev: fptr(200000)},
			4: {Year: "2025", Revenue: fptr(300000), RevenuePrev: fptr(400000), Profit: fptr(100000), ProfitPrev: fptr(200000)},
			5: {Year: "2025", Revenue: fptr(200000), RevenuePrev: fptr(100000), Profit: fptr(300000), ProfitPrev: fptr(200000)},
		},
	}
	ecg := &fakeECG{
		ratings: map[string]company.ECG{
			"100": {Score: fptr(67)},
			"200": {Score: fptr(60)},
			"400": {Score: fptr(60)},
			"500": {Score: fptr(60)},
		},
		errs: map[string]error{},
	}
	publicCapital := &fakePublicCapital{
		records: map[string]company.PublicCapital{
			"100": {Participant: true, RegistryID: 42},
			"200": {Participant: true, RegistryID: 43},
			"300": {Participant: true, RegistryID: 44},
			"400": {Participant: true, RegistryID: 45},
			"500": {Participant: true, RegistryID: 46},
		},
		errs: map[string]error{},
	}

	svc := New(testLogger(), girbo, ecg, publicCapital)
	criteria := baseCriteria(search.FilterCriteria{
		Revenue:      &search.RangeFilter{Min: fptr(120), Max: fptr(800)},
		ProfitGrowth: &search.MinFilter{Min: fptr(10)},
		ECGScore:     &search.RangeFilter{Min: fptr(51), Max: fptr(80)},
	}, 4, false)

	return svc, criteria
}

func assertMainSummary(t *testing.T, result search.Result) {
	t.Helper()

	if result.Summary.FoundByOkved != 5 ||
		result.Summary.Checked != 4 ||
		result.Summary.Matched != 1 ||
		result.Summary.Excluded != 2 ||
		result.Summary.NeedsReview != 1 {
		t.Fatalf("неожиданный summary: %+v", result.Summary)
	}
}

func findSource(sources []search.Source, id string) (search.Source, bool) {
	for _, source := range sources {
		if source.ID == id {
			return source, true
		}
	}

	return search.Source{}, false
}

func assertNeedsReviewItem(t *testing.T, item search.Item) {
	t.Helper()

	if item.ECG.Value != nil || item.ECG.Error != search.ErrCodeDataNotFound {
		t.Fatalf("ожидалась ошибка data_not_found для ЭКГ: %+v", item.ECG)
	}
	if len(item.RevenueGrowth.Sources) != 1 {
		t.Fatalf("sources должен быть массивом из одного источника: %+v", item.RevenueGrowth.Sources)
	}
	if got, ok := findSource(item.Sources, "girbo"); !ok || got.URL != "https://bo.nalog.gov.ru/organizations-card/3" {
		t.Fatalf("в источниках неверный URL ГИР БО: %+v", got)
	}
	if got, ok := findSource(item.Sources, "ecg_registry"); !ok || got.URL != "https://xn----etbbhpfd3axw8i.xn--p1ai/companies/300" {
		t.Fatalf("неверный URL карточки ЭКГ: %+v", got)
	}
	if got, ok := findSource(item.Sources, "public_capital_registry"); !ok || got.URL != "https://ano-capital.ru/registry/44" {
		t.Fatalf("неверный URL записи реестра общественного капитала: %+v", got)
	}
	if len(item.ProfitGrowth.Years) != 2 || item.ProfitGrowth.Years[0] != 2024 || item.ProfitGrowth.Years[1] != 2025 {
		t.Fatalf("profitGrowth должен содержать два года расчёта [2024, 2025]: %v", item.ProfitGrowth.Years)
	}
	if len(item.RevenueGrowth.Years) != 2 || item.RevenueGrowth.Years[0] != 2024 || item.RevenueGrowth.Years[1] != 2025 {
		t.Fatalf("revenueGrowth должен содержать два года расчёта [2024, 2025]: %v", item.RevenueGrowth.Years)
	}
	if item.Profit.Year == nil || *item.Profit.Year != 2025 {
		t.Fatalf("у profit должен остаться один год отчётности: %v", item.Profit.Year)
	}
	for _, id := range []string{
		item.Revenue.Sources[0],
		item.RevenueGrowth.Sources[0],
		item.Profit.Sources[0],
		item.ProfitGrowth.Sources[0],
		item.ECG.Sources[0],
		item.PublicCapitalParticipant.Sources[0],
	} {
		if _, ok := findSource(item.Sources, id); !ok {
			t.Fatalf("показатель ссылается на неизвестный источник %q", id)
		}
	}
	if item.ECG.Sources[0] == item.Revenue.Sources[0] {
		t.Fatal("ЭКГ должен ссылаться на отдельный источник")
	}
}

func TestSearchMissingOptionalECGDoesNotNeedsReview(t *testing.T) {
	girbo := &fakeGirbo{
		companies: []company.Company{testCompany(1, "100", 500000)},
		financials: map[int64]company.Financials{
			1: {Year: "2025", Revenue: fptr(500000), RevenuePrev: fptr(400000), Profit: fptr(250000), ProfitPrev: fptr(200000)},
		},
	}
	ecg := &fakeECG{ratings: map[string]company.ECG{}, errs: map[string]error{}}
	publicCapital := &fakePublicCapital{records: map[string]company.PublicCapital{}, errs: map[string]error{}}

	svc := New(testLogger(), girbo, ecg, publicCapital)
	result, err := svc.Search(context.Background(), baseCriteria(search.FilterCriteria{}, 20, false))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if result.Summary.Matched != 1 || result.Summary.NeedsReview != 0 || len(result.Items) != 1 {
		t.Fatalf("без фильтра ЭКГ отсутствие рейтинга не должно давать needsReview: %+v, items=%d", result.Summary, len(result.Items))
	}
	if result.Items[0].NeedsReview {
		t.Fatal("needsReview должен быть false")
	}
	if result.Items[0].ECG.Error != search.ErrCodeDataNotFound {
		t.Fatalf("ожидалась ошибка data_not_found: %+v", result.Items[0].ECG)
	}
}

func TestSearchSourceUnavailable(t *testing.T) {
	girbo := &fakeGirbo{
		companies:  []company.Company{testCompany(1, "100", 500000)},
		financials: map[int64]company.Financials{},
		finErrors:  map[int64]error{1: errors.New("boom")},
	}
	ecg := &fakeECG{ratings: map[string]company.ECG{}, errs: map[string]error{"100": errors.New("ecg down")}}
	publicCapital := &fakePublicCapital{records: map[string]company.PublicCapital{}, errs: map[string]error{"100": errors.New("registry down")}}

	svc := New(testLogger(), girbo, ecg, publicCapital)
	criteria := baseCriteria(search.FilterCriteria{
		ProfitGrowth: &search.MinFilter{Min: fptr(10)},
	}, 20, false)

	result, err := svc.Search(context.Background(), criteria)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.Summary.Checked != 1 || result.Summary.NeedsReview != 1 || len(result.Items) != 1 {
		t.Fatalf("неожиданный результат: %+v, items=%d", result.Summary, len(result.Items))
	}
	item := result.Items[0]
	if item.ProfitGrowth.Error != search.ErrCodeSourceUnavailable ||
		item.Profit.Error != search.ErrCodeSourceUnavailable ||
		item.ECG.Error != search.ErrCodeSourceUnavailable ||
		item.PublicCapitalParticipant.Error != search.ErrCodeSourceUnavailable {
		t.Fatalf("ожидались ошибки source_unavailable: %+v", item)
	}
}
