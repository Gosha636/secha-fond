package api_service

import (
	"context"

	"secha-fond/internal/app/domain/search"
)

// SearchCompanies ищет компании по ОКВЭД с фильтрами по выручке и росту.
func (svc *ApiService) SearchCompanies(ctx context.Context, criteria search.Criteria) (search.Result, error) {
	return svc.searchService.Search(ctx, criteria)
}
