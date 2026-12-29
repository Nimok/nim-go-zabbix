//go:build integration

package zabbix_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestTokenCreateAndGenerate(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	params := zabbix.Token{
		Name:   "testing-token",
		UserID: "1",
	}

	tokenResp, err := client.TokenCreate(ctx, []zabbix.Token{params})
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.TokenGenerate(ctx, tokenResp.TokenIDs)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.TokenDelete(ctx, tokenResp.TokenIDs)
	if err != nil {
		t.Fatal(err)
	}

}

func TestTokenCreateSeveral(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	suffix := time.Now().Format("20060102150405.000000")
	first, second := "test-batch-z-"+suffix, "test-batch-a-"+suffix // names not in ID order
	created, err := client.TokenCreate(t.Context(), []zabbix.Token{{Name: first}, {Name: second}})
	if err != nil {
		t.Fatalf("TokenCreate() error: %v", err)
	}
	t.Cleanup(func() { api.call(t, "token.delete", created.TokenIDs, nil) })
	names := map[string]string{}
	var tokens []struct{ TokenID, Name string }
	api.call(t, "token.get", map[string]any{"tokenids": created.TokenIDs}, &tokens)
	for _, token := range tokens {
		names[token.TokenID] = token.Name
	}
	if len(created.TokenIDs) != 2 || names[created.TokenIDs[0]] != first || names[created.TokenIDs[1]] != second {
		t.Errorf("TokenCreate() IDs = %v for tokens %v, want those of %s and %s in this order", created.TokenIDs, names, first, second)
	}

	valid := "test-batch-valid-" + suffix
	if _, err := client.TokenCreate(t.Context(), []zabbix.Token{{Name: valid}, {}}); err == nil || !strings.Contains(err.Error(), `"/2"`) {
		t.Errorf("TokenCreate() with a second token without a name: error %v, want one about \"/2\"", err)
	}
	api.call(t, "token.get", map[string]any{"filter": map[string]any{"name": valid}}, &tokens)
	if len(tokens) != 0 {
		t.Errorf("TokenCreate() that failed left %d tokens, want none", len(tokens))
	}
}

// TestTokenUpdateClearsFields checks that token.update takes the 0 values of a Token: a disabled token
// is enabled again and its expiry removed.
func TestTokenUpdateClearsFields(t *testing.T) {
	client := newAuthenticatedClient(t)
	api := newRawAPI(t)
	created, err := client.TokenCreate(t.Context(), []zabbix.Token{{Name: "test-clear-" + time.Now().Format("20060102150405.000000"),
		Status: new(zabbix.TokenStatusDisabled), ExpiresAt: new(time.Now().Add(time.Hour).Unix())}})
	if err != nil {
		t.Fatalf("TokenCreate() error: %v", err)
	}
	t.Cleanup(func() { api.call(t, "token.delete", created.TokenIDs, nil) })
	runClearTests(t, []clearTest[zabbix.Token]{
		{"status", zabbix.Token{Status: new(zabbix.TokenStatusEnabled)}, `"0"`},
		{"expires_at", zabbix.Token{ExpiresAt: new(int64(0))}, `"0"`},
	}, func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		var got []map[string]json.RawMessage
		api.call(t, "token.get", map[string]any{"tokenids": created.TokenIDs}, &got)
		return got[0]
	}, updateRaw(api, "token.update", func(token *zabbix.Token) { token.TokenID = created.TokenIDs[0] }))
}
