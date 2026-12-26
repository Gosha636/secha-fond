package search

import "secha-fond/internal/app/domain/company"

func buildSources(row company.Row) []Source {
	sources := make([]Source, 0, 3)

	for _, source := range []company.Source{
		row.GirboSource,
		row.ECGSource,
		row.PublicCapitalSource,
	} {
		if source.ID == "" {
			continue
		}

		sources = append(sources, source)
	}

	return sources
}
