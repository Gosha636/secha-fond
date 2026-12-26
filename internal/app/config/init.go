package config

import (
	"fmt"
	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/parsers/yaml"
)

const configPath = "config.yaml"

func New() (Config, error) {
	return readConfig(configPath)
}

func readConfig(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	values, err := yaml.Parser().Unmarshal(raw)
	if err != nil {
		return Config{}, err
	}

	values, err = resolveBindings(values)
	if err != nil {
		return Config{}, fmt.Errorf("resolve bindings: %w", err)
	}

	var cfg Config
	if err := decode(values, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func decode(values map[string]any, cfg *Config) error {
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:            cfg,
		ErrorUnused:       true,
		ErrorUnset:        true,
		AllowUnsetPointer: true,
		WeaklyTypedInput:  true,
		DecodeHook:        mapstructure.StringToTimeDurationHookFunc(),
	})
	if err != nil {
		return err
	}

	return decoder.Decode(values)
}
