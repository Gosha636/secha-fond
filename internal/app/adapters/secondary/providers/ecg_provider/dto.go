package ecg_provider

import "encoding/json"

const companiesListQuery = `query CompaniesList(
    $page: Int!,
    $limit: Int!,
    $filters: CompanyFilterInput,
    $sort: SortInput
) {
    list: companies(
        page: $page,
        limit: $limit,
        filter: $filters,
        sort: $sort
    ) {
        items {
            id
            inn
            name
            ecology_points
            staff_points
            government_points
            result_points
            is_application_completed
            company_category {
                id
                name
            }
            display_rating {
                application_source
                has_application_score
                has_legacy_application_score
            }
        }
        meta {
            per_page
            last_page
            current_page
            total
        }
    }
}`

type graphQLRequest struct {
	Query     string    `json:"query"`
	Variables variables `json:"variables"`
}

type variables struct {
	Page    int          `json:"page"`
	Limit   int          `json:"limit"`
	Filters filterParams `json:"filters"`
}

type filterParams struct {
	Search string `json:"search"`
}

type graphQLResponse struct {
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
	Data struct {
		List struct {
			Items []ecgItem `json:"items"`
		} `json:"list"`
	} `json:"data"`
}

type ecgItem struct {
	ID              int64    `json:"id"`
	INN             string   `json:"inn"`
	Name            string   `json:"name"`
	EcologyPoints   *float64 `json:"ecology_points"`
	StaffPoints     *float64 `json:"staff_points"`
	GovernmentPoint *float64 `json:"government_points"`
	ResultPoints    *float64 `json:"result_points"`
	Completed       *bool    `json:"is_application_completed"`
	Category        *struct {
		ID   json.RawMessage `json:"id"`
		Name string          `json:"name"`
	} `json:"company_category"`
	DisplayRating json.RawMessage `json:"display_rating"`
}
