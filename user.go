package zabbix

import "context"

func (z *zabbixClient) Logout(ctx context.Context) error {
	if z.apiToken != "" {
		return nil
	}

	var ok bool // always true: the server reports a failure as an error
	return z.makeRequest(ctx, "user.logout", []string{}, &ok)
}
