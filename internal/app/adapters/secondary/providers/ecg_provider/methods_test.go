package ecg_provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"secha-fond/internal/app/domain/company"
	"secha-fond/internal/pkg/endpoint"
)

func testConfig(host string) Config {
	return Config{
		Host:    host,
		Timeout: time.Second,
		Endpoints: endpoint.Endpoints{
			"Rating":      {Method: http.MethodPost, Path: "/graphql/public"},
			"CompanyCard": {Method: http.MethodGet, Path: "/companies/{inn}"},
		},
	}
}

func TestRatingFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("метод = %s, ожидался POST", r.Method)
		}
		if r.URL.Path != "/graphql/public" {
			t.Fatalf("путь = %s, ожидался /graphql/public", r.URL.Path)
		}

		var req graphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("не удалось разобрать запрос: %v", err)
		}
		if req.Variables.Filters.Search != "7700000000" {
			t.Fatalf("search = %q, ожидался ИНН", req.Variables.Filters.Search)
		}
		if req.Variables.Limit != 5 || req.Variables.Page != 1 {
			t.Fatalf("неожиданные page/limit: %d/%d", req.Variables.Page, req.Variables.Limit)
		}

		_, _ = w.Write([]byte(`{
			"data": {
				"list": {
					"items": [
						{"id": 1, "inn": "7700000001", "name": "Другая", "result_points": 10},
						{"id": 2, "inn": "7700000000", "name": "Нужная", "result_points": 67}
					],
					"meta": {"per_page": 5, "last_page": 1, "current_page": 1, "total": 2}
				}
			}
		}`))
	}))
	defer server.Close()

	client := New(testConfig(server.URL))

	ecg, err := client.Rating(context.Background(), "7700000000")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if ecg.Score == nil || *ecg.Score != 67 {
		t.Fatalf("балл = %v, ожидалось 67", ecg.Score)
	}
	if ecg.Source.Type != company.SourceTypeExternal || ecg.Source.Name != "ЭКГ-рейтинг" || ecg.Source.URL != server.URL+"/companies/7700000000" {
		t.Fatalf("неверный источник ЭКГ: %+v", ecg.Source)
	}
}

func TestRatingNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"list":{"items":[{"id":1,"inn":"7700000001","result_points":10}]}}}`))
	}))
	defer server.Close()

	client := New(testConfig(server.URL))

	_, err := client.Rating(context.Background(), "7700000000")
	if !errors.Is(err, company.ErrECGNotFound) {
		t.Fatalf("ожидалась ErrECGNotFound, получено %v", err)
	}
}

func TestRatingGraphQLError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"bad request"}]}`))
	}))
	defer server.Close()

	client := New(testConfig(server.URL))

	_, err := client.Rating(context.Background(), "7700000000")
	if err == nil {
		t.Fatal("ожидалась ошибка GraphQL")
	}
}
