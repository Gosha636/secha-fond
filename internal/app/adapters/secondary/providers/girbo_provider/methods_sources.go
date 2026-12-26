package girbo_provider

import (
	"strconv"
	"strings"

	"secha-fond/internal/app/domain/company"
)

const sourceID = "girbo"

func (c *Client) source(id int64) company.Source {
	ep := c.config.Endpoints.MustGet("CompanyCard")
	ep.Path = strings.ReplaceAll(ep.Path, "{id}", strconv.FormatInt(id, 10))

	return company.Source{
		ID:  sourceID,
		URL: ep.URL(c.config.Host),
	}
}
