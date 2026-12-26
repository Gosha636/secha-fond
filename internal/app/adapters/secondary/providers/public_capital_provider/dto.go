package public_capital_provider

import "encoding/json"

type registryResponse struct {
	Data []registryItem `json:"data"`
}

type registryItem struct {
	ID  int64           `json:"id"`
	INN json.RawMessage `json:"inn"`
}
