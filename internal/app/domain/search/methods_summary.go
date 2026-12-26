package search

import "secha-fond/internal/app/domain/company"

// Add учитывает результат проверки очередной компании в итогах.
func (s *Summary) Add(outcome company.Outcome) {
	s.Checked++

	switch outcome {
	case company.OutcomeExcluded:
		s.Excluded++
	case company.OutcomeNeedsReview:
		s.NeedsReview++
	default:
		s.Matched++
	}
}
