package zabbix

import "context"

// Token is an API token of a user.
type Token struct {
	TokenID    string       `json:"tokenid,omitempty"`    // ID of the token; read-only
	Name       string       `json:"name,omitempty"`       // required for create operations; unique per user
	UserID     string       `json:"userid,omitempty"`     // user the token belongs to; defaults to the user of the client
	Token      string       `json:"token,omitempty"`      // read-only; get it with TokenGenerate
	Status     *TokenStatus `json:"status,omitempty"`     // TokenStatusEnabled (default) or TokenStatusDisabled
	LastAccess int64        `json:"lastaccess,omitempty"` // unix ts; read-only
	ExpiresAt  *int64       `json:"expires_at,omitempty"` // unix ts; 0 (default) never expires
}

// TokenStatus is whether a token can be used (`status`).
type TokenStatus int

const (
	TokenStatusEnabled  TokenStatus = 0
	TokenStatusDisabled TokenStatus = 1
)

type TokenCreateResponse struct {
	TokenIDs []string `json:"tokenids"`
}

type TokenGenerateResponse struct {
	TokenID string `json:"tokenid"`
	Token   string `json:"token"`
}

type TokenDeleteResponse struct {
	TokenIDs []string `json:"tokenids"`
}

// TokenCreate creates the tokens in one request and returns their IDs in the same order. If the
// server rejects one of them, it creates none. Get the secrets with TokenGenerate.
func (z *zabbixClient) TokenCreate(ctx context.Context, params []Token) (*TokenCreateResponse, error) {

	var result TokenCreateResponse

	err := z.makeRequest(ctx, "token.create", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// TokenGenerate generates a new secret for each of the tokens with the given IDs.
func (z *zabbixClient) TokenGenerate(ctx context.Context, params []string) ([]TokenGenerateResponse, error) {

	var result []TokenGenerateResponse

	err := z.makeRequest(ctx, "token.generate", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// TokenDelete deletes the tokens with the given IDs.
func (z *zabbixClient) TokenDelete(ctx context.Context, params []string) (*TokenDeleteResponse, error) {

	var result TokenDeleteResponse

	err := z.makeRequest(ctx, "token.delete", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
