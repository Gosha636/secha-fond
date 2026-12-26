package public_capital_provider

import (
	"context"
	"encoding/json"
	"strings"

	"secha-fond/internal/app/domain/company"
)

// Lookup находит компанию с указанным ИНН в реестре
// АНО «Общественный капитал» и возвращает её запись.
func (c *Client) Lookup(ctx context.Context, inn string) (company.PublicCapital, error) {
	inn = strings.TrimSpace(inn)
	source := c.listSource()
	if inn == "" {
		return company.PublicCapital{Source: source}, nil
	}

	response, err := c.fetchRegistry(ctx, inn)
	if err != nil {
		return company.PublicCapital{Source: source}, err
	}

	if record, ok := findRecord(response.Data, inn); ok {
		record.Source = c.recordSource(record.RegistryID)

		return record, nil
	}

	return company.PublicCapital{Source: source}, nil
}

func findRecord(items []registryItem, inn string) (company.PublicCapital, bool) {
	for _, item := range items {
		if rawINN(item.INN) != inn {
			continue
		}

		return company.PublicCapital{Participant: true, RegistryID: item.ID}, true
	}

	return company.PublicCapital{}, false
}

func rawINN(value json.RawMessage) string {
	return strings.Trim(strings.TrimSpace(string(value)), `"`)
}
