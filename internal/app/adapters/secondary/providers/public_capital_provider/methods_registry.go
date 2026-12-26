package public_capital_provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) fetchRegistry(ctx context.Context, inn string) (registryResponse, error) {
	params := url.Values{
		"page":   {"1"},
		"limit":  {"10"},
		"locale": {"ru"},
		"inn":    {inn},
	}

	req, err := c.newRegistryRequest(ctx, params)
	if err != nil {
		return registryResponse{}, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return registryResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return registryResponse{}, fmt.Errorf("реестр общественного капитала ответил %s", resp.Status)
	}

	var result registryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return registryResponse{}, err
	}

	return result, nil
}

func (c *Client) newRegistryRequest(ctx context.Context, params url.Values) (*http.Request, error) {
	ep := c.config.Endpoints.MustGet("Registry")
	req, err := http.NewRequestWithContext(ctx, ep.Method, ep.URL(c.config.Host)+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")

	return req, nil
}
