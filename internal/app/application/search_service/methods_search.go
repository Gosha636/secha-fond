package search_service

import (
	"context"
	"errors"

	"secha-fond/internal/app/domain/company"
	"secha-fond/internal/app/domain/search"
)

// Search находит компании по ОКВЭД, проверяет до limit компаний и применяет фильтры.
func (svc *Service) Search(ctx context.Context, criteria search.Criteria) (search.Result, error) {
	criteria = criteria.WithDefaults()
	filters := criteria.Filters()

	found, err := svc.provider.Search(ctx, criteria.OKVEDCodes())
	if err != nil {
		svc.logger.Warn("поиск прерван, работаем с тем, что собрали", "error", err)
	}

	summary := search.Summary{FoundByOkved: len(found)}
	checked := company.TopByRevenue(found, criteria.Limit)
	items := make([]search.Item, 0, len(checked))

	for i, companyItem := range checked {
		if err := ctx.Err(); err != nil {
			return search.Result{}, err
		}

		svc.logger.Info("проверка компании", "index", i+1, "total", len(checked), "name", companyItem.Name)

		row, err := svc.loadRow(ctx, companyItem)
		if errors.Is(err, company.ErrAccessBlocked) {
			svc.logger.Warn("останавливаемся: сайт ограничил доступ", "error", err)

			break
		}
		if err != nil {
			return search.Result{}, err
		}

		row.Outcome = filters.CheckRow(row)
		summary.Add(row.Outcome)

		if !criteria.Includes(row.Outcome) {
			continue
		}

		items = append(items, search.BuildItem(row))
	}

	svc.logSummary(criteria.OKVEDCodes(), summary)

	return search.Result{Summary: summary, Items: items}, nil
}

func (svc *Service) logSummary(okveds []string, summary search.Summary) {
	svc.logger.Info("поиск по ОКВЭД выполнен",
		"okveds", okveds,
		"foundByOkved", summary.FoundByOkved,
		"checked", summary.Checked,
		"matched", summary.Matched,
		"excluded", summary.Excluded,
		"needsReview", summary.NeedsReview,
	)
}
