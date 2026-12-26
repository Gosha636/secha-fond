package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func resolveBindings(value any) (map[string]any, error) {
	resolved, err := resolveValue(value)
	if err != nil {
		return nil, err
	}

	result, ok := resolved.(map[string]any)
	if !ok {
		return nil, errors.New("корень конфигурации должен быть объектом")
	}

	return result, nil
}

func resolveValue(value any) (any, error) {
	switch node := value.(type) {
	case map[string]any:
		if _, ok := node["env"]; ok {
			return resolveEnv(node)
		}

		for key, item := range node {
			resolved, err := resolveValue(item)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}

			node[key] = resolved
		}

		return node, nil
	case []any:
		for i, item := range node {
			resolved, err := resolveValue(item)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}

			node[i] = resolved
		}

		return node, nil
	default:
		return value, nil
	}
}

func resolveEnv(node map[string]any) (string, error) {
	if len(node) != 1 {
		return "", errors.New("у env-binding допустим только ключ env")
	}

	name, ok := node["env"].(string)
	if !ok || strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("binding.env должен быть непустой строкой")
	}

	value, ok := os.LookupEnv(name)
	if !ok {
		return "", fmt.Errorf("переменная окружения %s не задана", name)
	}

	return strings.TrimSpace(value), nil
}
