package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"secha-fond/internal/pkg/endpoint"
)

const testYAML = `
Application:
  Name: "secha-fond"
  Version: "1.0.0"

Adapters:
  Primary:
    HttpAdapter:
      Server:
        Addr: ":8080"

  Secondary:
    Providers:
      GirboProvider:
        Host: "https://bo.nalog.gov.ru"
        Timeout: "30s"
        Pause: "1s"
        Endpoints:
          SearchOrganizations:
            Method: "GET"
            Path: "/advanced-search/organizations"
          Financials:
            Method: "GET"
            Path: "/nbo/organizations/{id}/bfo/"
          CompanyCard:
            Method: "GET"
            Path: "/organizations-card/{id}"

      ECGProvider:
        Host: "https://xn----etbbhpfd3axw8i.xn--p1ai"
        Timeout: "15s"
        Endpoints:
          Rating:
            Method: "POST"
            Path: "/graphql/public"
          CompanyCard:
            Method: "GET"
            Path: "/companies/{inn}"

      PublicCapitalProvider:
        Host: "https://ano-capital.ru"
        Timeout: "15s"
        Endpoints:
          Registry:
            Method: "GET"
            Path: "/api/portal/registry"
          RegistryList:
            Method: "GET"
            Path: "/registry"
          RegistryRecord:
            Method: "GET"
            Path: "/registry/{id}"

`

const envBindingYAML = `
Application:
  Name: "secha-fond"
  Version: "1.0.0"

Adapters:
  Primary:
    HttpAdapter:
      Server:
        Addr: {env: "HTTP_ADDR"}

  Secondary:
    Providers:
      GirboProvider:
        Host: {env: "GIRBO_HOST"}
        Timeout: "30s"
        Pause: "1s"
        Endpoints:
          SearchOrganizations:
            Method: "GET"
            Path: "/advanced-search/organizations"
          Financials:
            Method: "GET"
            Path: "/nbo/organizations/{id}/bfo/"
          CompanyCard:
            Method: "GET"
            Path: "/organizations-card/{id}"

      ECGProvider:
        Host: "https://example.test"
        Timeout: "15s"
        Endpoints:
          Rating:
            Method: "POST"
            Path: "/graphql/public"
          CompanyCard:
            Method: "GET"
            Path: "/companies/{inn}"

      PublicCapitalProvider:
        Host: "https://example.test"
        Timeout: "15s"
        Endpoints:
          Registry:
            Method: "GET"
            Path: "/api/portal/registry"
          RegistryList:
            Method: "GET"
            Path: "/registry"
          RegistryRecord:
            Method: "GET"
            Path: "/registry/{id}"

`

const envBindingMissingYAML = `
Application:
  Name: "secha-fond"
  Version: "1.0.0"

Adapters:
  Primary:
    HttpAdapter:
      Server:
        Addr: ":8080"

  Secondary:
    Providers:
      GirboProvider:
        Host: {env: "MISSING_GIRBO_HOST_FOR_TEST"}
        Timeout: "30s"
        Pause: "1s"
        Endpoints:
          SearchOrganizations:
            Method: "GET"
            Path: "/advanced-search/organizations"
          Financials:
            Method: "GET"
            Path: "/nbo/organizations/{id}/bfo/"
          CompanyCard:
            Method: "GET"
            Path: "/organizations-card/{id}"

      ECGProvider:
        Host: "https://example.test"
        Timeout: "15s"
        Endpoints:
          Rating:
            Method: "POST"
            Path: "/graphql/public"
          CompanyCard:
            Method: "GET"
            Path: "/companies/{inn}"

      PublicCapitalProvider:
        Host: "https://example.test"
        Timeout: "15s"
        Endpoints:
          Registry:
            Method: "GET"
            Path: "/api/portal/registry"
          RegistryList:
            Method: "GET"
            Path: "/registry"
          RegistryRecord:
            Method: "GET"
            Path: "/registry/{id}"

`

func writeTestConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("не удалось записать конфиг: %v", err)
	}

	return path
}

func readTestConfig(t *testing.T, content string) (Config, error) {
	t.Helper()

	return readConfig(writeTestConfig(t, content))
}

func TestReadConfig(t *testing.T) {
	cfg, err := readTestConfig(t, testYAML)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if cfg.Application.Name != "secha-fond" || cfg.Application.Version != "1.0.0" {
		t.Fatalf("неверные данные Application: %+v", cfg.Application)
	}

	providers := cfg.Adapters.Secondary.Providers
	if got := cfg.Adapters.Primary.HttpAdapter.Server.Addr; got != ":8080" {
		t.Fatalf("Adapters.Primary.HttpAdapter.Server.Addr = %q", got)
	}
	if providers.GirboProvider.Timeout != 30*time.Second || providers.GirboProvider.Pause != time.Second {
		t.Fatalf("неверные таймауты GirboProvider: timeout=%v pause=%v",
			providers.GirboProvider.Timeout, providers.GirboProvider.Pause)
	}
	if got := providers.GirboProvider.Endpoints.MustGet("Financials"); got.Method != "GET" || got.Path != "/nbo/organizations/{id}/bfo/" {
		t.Fatalf("неверный эндпоинт Financials: %+v", got)
	}
	if got := providers.ECGProvider.Endpoints.MustGet("Rating"); got.Method != "POST" || got.Path != "/graphql/public" {
		t.Fatalf("неверный эндпоинт Rating: %+v", got)
	}
	if got := providers.PublicCapitalProvider.Endpoints.MustGet("Registry"); got.Method != "GET" || got.Path != "/api/portal/registry" {
		t.Fatalf("неверный эндпоинт Registry: %+v", got)
	}
	if got := providers.ECGProvider.Endpoints.MustGet("CompanyCard"); got.Method != "GET" || got.Path != "/companies/{inn}" {
		t.Fatalf("неверный эндпоинт CompanyCard ЭКГ: %+v", got)
	}
	if got := providers.GirboProvider.Endpoints.MustGet("CompanyCard"); got.Method != "GET" || got.Path != "/organizations-card/{id}" {
		t.Fatalf("неверный эндпоинт CompanyCard ГИР БО: %+v", got)
	}
}

func TestEnvBinding(t *testing.T) {
	t.Setenv("GIRBO_HOST", "https://girbo.example.test")
	t.Setenv("HTTP_ADDR", ":9090")

	cfg, err := readTestConfig(t, envBindingYAML)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if cfg.Adapters.Primary.HttpAdapter.Server.Addr != ":9090" {
		t.Fatalf("Addr не подставился из env: %q", cfg.Adapters.Primary.HttpAdapter.Server.Addr)
	}
	if cfg.Adapters.Secondary.Providers.GirboProvider.Host != "https://girbo.example.test" {
		t.Fatalf("Host не подставился из env: %q", cfg.Adapters.Secondary.Providers.GirboProvider.Host)
	}
}

func TestEnvBindingMissing(t *testing.T) {
	if _, err := readTestConfig(t, envBindingMissingYAML); err == nil {
		t.Fatal("ожидалась ошибка незаданной env-переменной")
	}
}

func TestValidate(t *testing.T) {
	cfg, err := readTestConfig(t, testYAML)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	cfg.Adapters.Secondary.Providers.ECGProvider.Host = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("ожидалась ошибка о незаданном Host")
	}
}

func TestEndpointValidate(t *testing.T) {
	cfg, err := readTestConfig(t, testYAML)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	provider := cfg.Adapters.Secondary.Providers.PublicCapitalProvider
	provider.Endpoints["Registry"] = endpoint.Endpoint{Method: "FETCH", Path: "/"}
	if err := provider.Validate(); err == nil {
		t.Fatal("ожидалась ошибка неверного HTTP-метода")
	}
}
