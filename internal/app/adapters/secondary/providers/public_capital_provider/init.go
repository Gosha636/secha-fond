// Secondary-адаптер: проверка участия компании в реестре
// АНО «Общественный капитал бизнеса».
package public_capital_provider

import (
	"errors"
	"net/http"
	"time"

	"secha-fond/internal/pkg/endpoint"
)

type Config struct {
	Host      string
	Timeout   time.Duration
	Endpoints endpoint.Endpoints
}

var requiredEndpoints = []endpoint.Name{
	"Registry",
	"RegistryList",
	"RegistryRecord",
}

func (c Config) Validate() error {
	if c.Host == "" {
		return errors.New("host не может быть пустым")
	}
	if c.Timeout <= 0 {
		return errors.New("timeout должен быть больше нуля")
	}

	return c.Endpoints.Validate(requiredEndpoints)
}

type Client struct {
	http   *http.Client
	config Config
}

func New(cfg Config) *Client {
	return &Client{
		http: &http.Client{
			Timeout: cfg.Timeout,
		},
		config: cfg,
	}
}
