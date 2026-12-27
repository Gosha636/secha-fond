package public_capital_provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"secha-fond/internal/pkg/endpoint"
)

func testConfig(host string) Config {
	return Config{
		Host:    host,
		Timeout: time.Second,
		Endpoints: endpoint.Endpoints{
			"Registry":       {Method: http.MethodGet, Path: "/api/portal/registry"},
			"RegistryList":   {Method: http.MethodGet, Path: "/registry"},
			"RegistryRecord": {Method: http.MethodGet, Path: "/registry/{id}"},
		},
	}
}

func TestIsParticipantFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/portal/registry" {
			t.Fatalf("путь = %q", r.URL.Path)
		}
		if r.URL.Query().Get("inn") != "7700000000" {
			t.Fatalf("inn = %q", r.URL.Query().Get("inn"))
		}
		if r.URL.Query().Get("page") != "1" || r.URL.Query().Get("limit") != "10" || r.URL.Query().Get("locale") != "ru" {
			t.Fatalf("неожиданные параметры запроса: %s", r.URL.RawQuery)
		}

		_, _ = w.Write([]byte(`{"data":[{"id":205,"inn":"7700000000","orgName":"Тест"}],"pagination":{"page":1,"limit":10,"total":1,"hasMore":false}}`))
	}))
	defer server.Close()

	client := New(testConfig(server.URL))

	record, err := client.Lookup(context.Background(), "7700000000")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !record.Participant || record.RegistryID != 205 {
		t.Fatalf("ожидалась запись реестра 205, получено %+v", record)
	}
	if record.Source.Type != "external" || record.Source.Name != "Реестр публичного капитала" || record.Source.URL != server.URL+"/registry/205" {
		t.Fatalf("неверный источник записи реестра: %+v", record.Source)
	}
}

func TestIsParticipantNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[],"pagination":{"page":1,"limit":10,"total":0,"hasMore":false}}`))
	}))
	defer server.Close()

	client := New(testConfig(server.URL))

	record, err := client.Lookup(context.Background(), "7700000000")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if record.Participant {
		t.Fatal("не ожидалось участие в реестре")
	}
	if record.Source.URL != server.URL+"/registry" {
		t.Fatalf("для неучастника ожидалась ссылка на список реестра: %+v", record.Source)
	}
}

func TestIsParticipantWrongINNInData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"inn":"7700000001"}]}`))
	}))
	defer server.Close()

	client := New(testConfig(server.URL))

	record, err := client.Lookup(context.Background(), "7700000000")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if record.Participant {
		t.Fatal("чужой ИНН не должен считаться участием")
	}
}
