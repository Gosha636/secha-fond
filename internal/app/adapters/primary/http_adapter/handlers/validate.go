package handlers

import (
	"secha-fond/internal/app/domain/search"
)

func validateSearchCriteria(criteria search.Criteria) error {
	return criteria.Validate()
}
