package ecg_provider

import (
	"strings"

	"secha-fond/internal/app/domain/company"
)

func (c *Client) source(inn string) company.Source {
	ep := c.config.Endpoints.MustGet("CompanyCard")
	ep.Path = strings.ReplaceAll(ep.Path, "{inn}", inn)

	return company.Source{
		Type: company.SourceTypeExternal,
		Name: "ЭКГ-рейтинг",
		URL:  ep.URL(c.config.Host),
	}
}
