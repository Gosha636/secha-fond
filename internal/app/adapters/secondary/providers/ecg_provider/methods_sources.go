package ecg_provider

import (
	"strings"

	"secha-fond/internal/app/domain/company"
)

const sourceID = "ecg_registry"

func (c *Client) source(inn string) company.Source {
	ep := c.config.Endpoints.MustGet("CompanyCard")
	ep.Path = strings.ReplaceAll(ep.Path, "{inn}", inn)

	return company.Source{
		ID:  sourceID,
		URL: ep.URL(c.config.Host),
	}
}
