package integrations

import (
	"context"
	"nantty/modules/payments/src/interfaces"
	"net/http"
	"net/url"
	"strings"
)

func (provider *BachsProvider) ListBusinessStructures(ctx context.Context, countryCode string) ([]interfaces.BusinessStructure, error) {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if !countryCodePattern.MatchString(countryCode) {
		return nil, interfaces.ErrCurrencyNotSupported
	}
	var response struct {
		Items      []map[string]any `json:"items"`
		Structures []map[string]any `json:"business_structures"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/reference/business-structures", query: url.Values{"country": {countryCode}}}, &response); err != nil {
		return nil, err
	}
	var structures []interfaces.BusinessStructure
	for _, item := range append(response.Items, response.Structures...) {
		code := bachsDetailText(item, "code", "value", "id")
		name := bachsDetailText(item, "name", "label")
		if code != "" && name != "" {
			structures = append(structures, interfaces.BusinessStructure{Code: code, Name: name})
		}
	}
	return structures, nil
}
