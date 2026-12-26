package ecg_provider

import (
	"context"
	"strings"

	"secha-fond/internal/app/domain/company"
)

// Rating возвращает ЭКГ-рейтинг организации по ИНН.
func (c *Client) Rating(ctx context.Context, inn string) (company.ECG, error) {
	inn = strings.TrimSpace(inn)
	source := c.source(inn)
	if inn == "" {
		return company.ECG{Source: source}, company.ErrECGNotFound
	}

	response, err := c.query(ctx, inn)
	if err != nil {
		return company.ECG{Source: source}, err
	}

	for _, item := range response.Data.List.Items {
		if strings.TrimSpace(item.INN) != inn {
			continue
		}

		return company.ECG{
			Score:  item.ResultPoints,
			Source: source,
		}, nil
	}

	return company.ECG{Source: source}, company.ErrECGNotFound
}
