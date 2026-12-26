package girbo_provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"

	"secha-fond/internal/app/domain/company"
)

// get выполняет HTTP-запрос и разбирает JSON в target.
func (c *Client) get(ctx context.Context, method, address string, target any) error {
	req, err := http.NewRequestWithContext(ctx, method, address, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return decodeResponse(resp, req.URL.String(), target)
}

func decodeResponse(resp *http.Response, requestURL string, target any) error {
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("%w: %s", company.ErrAccessBlocked, resp.Status)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("сайт ответил %s на запрос %s", resp.Status, requestURL)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

var htmlTag = regexp.MustCompile(`<[^>]*>`)

func stripTags(s string) string {
	return htmlTag.ReplaceAllString(s, "")
}
