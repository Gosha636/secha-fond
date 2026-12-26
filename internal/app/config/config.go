package config

import (
	"errors"

	"secha-fond/internal/app/adapters/primary/http_adapter"
	"secha-fond/internal/app/adapters/secondary/providers/ecg_provider"
	"secha-fond/internal/app/adapters/secondary/providers/girbo_provider"
	"secha-fond/internal/app/adapters/secondary/providers/public_capital_provider"
)

type Config struct {
	Application Application
	Adapters    Adapters
}

type Application struct {
	Name    string
	Version string
}

type Adapters struct {
	Primary   Primary
	Secondary Secondary
}

type Primary struct {
	HttpAdapter http_adapter.Config
}

type Secondary struct {
	Providers Providers
}

type Providers struct {
	GirboProvider         girbo_provider.Config
	ECGProvider           ecg_provider.Config
	PublicCapitalProvider public_capital_provider.Config
}

func (c Config) Validate() error {
	if c.Adapters.Primary.HttpAdapter.Server.Addr == "" {
		return errors.New("не задан Adapters.Primary.HttpAdapter.Server.Addr")
	}
	if err := c.Adapters.Secondary.Providers.GirboProvider.Validate(); err != nil {
		return err
	}
	if err := c.Adapters.Secondary.Providers.ECGProvider.Validate(); err != nil {
		return err
	}
	if err := c.Adapters.Secondary.Providers.PublicCapitalProvider.Validate(); err != nil {
		return err
	}

	return nil
}
