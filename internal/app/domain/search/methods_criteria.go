package search

import "secha-fond/internal/app/domain/company"

// Includes сообщает, попадает ли компания с таким итогом проверки в ответ.
func (c Criteria) Includes(outcome company.Outcome) bool {
	if outcome == company.OutcomeExcluded {
		return false
	}

	return outcome != company.OutcomeNeedsReview || !c.ExcludeNeedsReview
}
