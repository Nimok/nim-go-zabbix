package zabbix

// SessionToken returns the token the client currently sends, for tests in zabbix_test.
func SessionToken(c Client) string {
	zc := c.(*zabbixClient)
	zc.bearerTokenLock.RLock()
	defer zc.bearerTokenLock.RUnlock()
	return zc.bearerToken
}
