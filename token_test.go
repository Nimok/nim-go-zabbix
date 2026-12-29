//go:build integration

package zabbix_test

import (
	"context"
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
