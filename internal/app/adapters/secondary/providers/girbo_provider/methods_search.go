package girbo_provider

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"secha-fond/internal/app/domain/company"
)

// Search листает все страницы поиска по каждому коду ОКВЭД.
// Дубли компаний между кодами убираются по ID.
func (c *Client) Search(ctx context.Context, okveds []string) ([]company.Company, error) {
	var found []company.Company
	seen := map[int64]bool{}

	for _, okved := range okveds {
		okved = strings.TrimSpace(okved)
		if okved == "" {
			continue
		}

		part, err := c.searchByOKVED(ctx, okved, seen)
		found = append(found, part...)
		if err != nil {
			return found, fmt.Errorf("ОКВЭД %s: %w", okved, err)
		}
	}

	return found, nil
}

func (c *Client) searchByOKVED(
	ctx context.Context,
	okved string,
	seen map[int64]bool,
) ([]company.Company, error) {
	var found []company.Company

	for page := 0; ; page++ {
		result, err := c.searchPage(ctx, okved, page)
		if err != nil {
			return found, fmt.Errorf("страница %d: %w", page, err)
		}

		for _, item := range result.Content {
			item = cleanCompany(item)
			if !seen[item.ID] && strings.HasPrefix(item.OKVED, okved) {
				item.Source = c.source(item.ID)
				seen[item.ID] = true
				found = append(found, item)
			}
		}

		if len(result.Content) == 0 || page+1 >= result.TotalPages {
			break
		}
	}

	return found, nil
}

func (c *Client) searchPage(ctx context.Context, okved string, page int) (searchResponse, error) {
	params := url.Values{
		"allFieldsMatch": {"false"},
		"okved":          {okved},
		"page":           {strconv.Itoa(page)},
		"size":           {"20"},
	}

	var result searchResponse

	ep := c.config.Endpoints.MustGet(requiredEndpoints[0])
	err := c.get(ctx, ep.Method, ep.URL(c.config.Host)+"?"+params.Encode(), &result)
	if err != nil {
		return searchResponse{}, err
	}

	return result, nil
}

// cleanCompany убирает подсветку совпадений тегами <strong>.
func cleanCompany(item company.Company) company.Company {
	item.INN = stripTags(item.INN)
	item.Name = stripTags(item.Name)
	item.OKVED = stripTags(item.OKVED)

	return item
}
