package public_capital_provider

import (
	"strconv"
	"strings"

	"secha-fond/internal/app/domain/company"
)

func (c *Client) listSource() company.Source {
	ep := c.config.Endpoints.MustGet("RegistryList")

	return c.source(ep.URL(c.config.Host))
}

func (c *Client) recordSource(id int64) company.Source {
	ep := c.config.Endpoints.MustGet("RegistryRecord")
	ep.Path = strings.ReplaceAll(ep.Path, "{id}", strconv.FormatInt(id, 10))

	return c.source(ep.URL(c.config.Host))
}

func (c *Client) source(address string) company.Source {
	return company.Source{
		Type: company.SourceTypeExternal,
		Name: "Реестр публичного капитала",
		URL:  address,
	}
}
