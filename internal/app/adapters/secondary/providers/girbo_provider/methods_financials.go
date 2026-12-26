package girbo_provider

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"secha-fond/internal/app/domain/company"
)

const annualReportType = 12

// Financials возвращает самую свежую годовую отчётность организации.
func (c *Client) Financials(ctx context.Context, id int64) (company.Financials, error) {
	var periods []financialPeriod

	ep := c.config.Endpoints.MustGet(requiredEndpoints[1])
	ep.Path = strings.ReplaceAll(ep.Path, "{id}", strconv.FormatInt(id, 10))

	if err := c.get(ctx, ep.Method, ep.URL(c.config.Host), &periods); err != nil {
		return company.Financials{}, err
	}

	return latestAnnual(periods)
}

func latestAnnual(periods []financialPeriod) (company.Financials, error) {
	var latest company.Financials

	for _, period := range periods {
		for _, correction := range period.TypeCorrections {
			if correction.Type == annualReportType &&
				correction.Correction.Result != nil &&
				period.Period > latest.Year {
				latest = *correction.Correction.Result
				latest.Year = period.Period
			}
		}
	}

	if latest.Year == "" {
		return latest, errors.New("нет годовой отчётности")
	}

	return latest, nil
}
