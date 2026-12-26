package ecg_provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (c *Client) query(ctx context.Context, inn string) (graphQLResponse, error) {
	body, err := json.Marshal(newGraphQLRequest(inn))
	if err != nil {
		return graphQLResponse{}, err
	}

	resp, err := c.post(ctx, body)
	if err != nil {
		return graphQLResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return graphQLResponse{}, fmt.Errorf("ЭКГ-рейтинг ответил %s", resp.Status)
	}

	var result graphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return graphQLResponse{}, err
	}
	if len(result.Errors) > 0 {
		return graphQLResponse{}, graphQLError(result)
	}

	return result, nil
}

func newGraphQLRequest(inn string) graphQLRequest {
	return graphQLRequest{
		Query: companiesListQuery,
		Variables: variables{
			Page:    1,
			Limit:   5,
			Filters: filterParams{Search: inn},
		},
	}
}

func (c *Client) post(ctx context.Context, body []byte) (*http.Response, error) {
	ep := c.config.Endpoints.MustGet(requiredEndpoints[0])
	req, err := http.NewRequestWithContext(ctx, ep.Method, ep.URL(c.config.Host), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")

	return c.http.Do(req)
}

func graphQLError(result graphQLResponse) error {
	messages := make([]string, 0, len(result.Errors))
	for _, e := range result.Errors {
		messages = append(messages, e.Message)
	}

	return fmt.Errorf("ошибка GraphQL ЭКГ-рейтинга: %s", strings.Join(messages, "; "))
}
