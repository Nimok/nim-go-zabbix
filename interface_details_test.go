package zabbix

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Zabbix 8.0 accepts user macros in details.max_repetitions and details.retries, so the
// API returns them as strings that are not always numbers. Decoding must not depend on
// the server version, so this runs without a live Zabbix.
func TestHostInterfaceGetDecodesMacroDetails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[{"interfaceid":"1","type":"2",` +
			`"details":{"version":"2","bulk":"1","community":"public",` +
			`"max_repetitions":"{$SNMP.REPS}","retries":"{$SNMP.RETRIES}"}}]}`))
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, WithAPIToken("secret-token"))
	if err != nil {
		t.Fatal(err)
	}

	ifaces, err := client.HostInterfaceGet(context.Background(), HostInterfaceGetParams{})
	if err != nil {
		t.Fatalf("HostInterfaceGet() error: %v", err)
	}
	if len(ifaces) != 1 {
		t.Fatalf("got %d interfaces, want 1", len(ifaces))
	}
	d := ifaces[0].Details
	if d.MaxRepetitions != "{$SNMP.REPS}" || d.Retries != "{$SNMP.RETRIES}" {
		t.Fatalf("details = {MaxRepetitions:%q Retries:%q}, want {{$SNMP.REPS} {$SNMP.RETRIES}}", d.MaxRepetitions, d.Retries)
	}
}
