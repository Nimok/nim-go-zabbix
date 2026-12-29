package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

// GetParams are the parameters most get methods share. countOutput and preservekeys are
// left out: they make the server return a count or an object keyed by ID instead of the list
// the Get methods decode. Use the Count method next to each Get method for a count.
//
// Select parameters differ per method, so they belong in the method's own parameters. Those must
// not redeclare a parameter from here: encoding/json would silently drop the one set here.
type GetParams struct {
	Output                 any               `json:"output,omitempty"`
	Editable               bool              `json:"editable,omitempty"`
	ExcludeSearch          bool              `json:"excludeSearch,omitempty"`
	Filter                 map[string]any    `json:"filter,omitempty"`
	Limit                  int               `json:"limit,omitempty"`
	Search                 map[string]string `json:"search,omitempty"`
	SearchByAny            bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool              `json:"searchWildcardsEnabled,omitempty"`
	SortField              []string          `json:"sortfield,omitempty"`
	SortOrder              any               `json:"sortorder,omitempty"`
	StartSearch            bool              `json:"startSearch,omitempty"`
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
