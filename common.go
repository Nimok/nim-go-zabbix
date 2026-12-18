package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

// GetParameters are the parameters most get methods share. countOutput and preservekeys are
// left out: they make the server return a count or an object keyed by ID instead of the list
// the Get methods decode. Use the Count method next to each Get method for a count.
type GetParameters struct {
	Output                 any               `json:"output,omitempty"`
	Editable               bool              `json:"editable,omitempty"`
	ExcludeSearch          bool              `json:"excludeSearch,omitempty"`
	Filter                 map[string]any    `json:"filter,omitempty"`
	Limit                  int               `json:"limit,omitempty"`
	Search                 map[string]string `json:"search,omitempty"`
	SearchByAny            bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool              `json:"searchWildcardsEnabled,omitempty"`
	Sortfield              []string          `json:"sortfield,omitempty"`
	Sortorder              any               `json:"sortorder,omitempty"`
	StartSearch            bool              `json:"startSearch,omitempty"`
	SelectHosts            any               `json:"selectHosts,omitempty"`
	SelectItems            any               `json:"selectItems,omitempty"`
	SelectTriggers         any               `json:"selectTriggers,omitempty"`
	// Add other select parameters as needed

}

// Ptr returns a pointer to v.
//
// Deprecated: use the built-in new (Go 1.26+), e.g. Item{Type: new(zabbix.ItemTypeZabbixAgent)}.
// Ptr will be removed in a future release; `go fix` rewrites calls to new.
//
//go:fix inline
func Ptr[T any](v T) *T {
	return new(v)
}

// count calls a get method with countOutput and returns the number of objects it matches.
// params are sent as given, plus countOutput.
func (z *zabbixClient) count(ctx context.Context, method string, params any) (int, error) {
	raw, err := json.Marshal(params)
	if err != nil {
		return 0, err
	}
	request := map[string]any{}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber() // keep large integers such as timestamps exact
	if err := decoder.Decode(&request); err != nil {
		return 0, err
	}
	request["countOutput"] = true

	var result string
	if err := z.makeRequest(ctx, method, request, &result); err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(result)
	if err != nil {
		return 0, fmt.Errorf("%s: count is not a number: %q", method, result)
	}
	return n, nil
}
