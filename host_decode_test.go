package zabbix

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHostEnumDecoding checks the typed fields against a host.get response, in which numbers are
// text. Several of the values only appear once a server has monitored the host for a while.
func TestHostEnumDecoding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[{"hostid":"1","flags":"4","status":"1","inventory_mode":"-1",
			"ipmi_authtype":"-1","ipmi_privilege":"4","maintenance_status":"1","maintenance_type":"1","monitored_by":"2",
			"active_available":"2","tls_accept":"6",
			"hostDiscovery":{"parent_hostid":"2","status":"1","disable_source":"1"}}]}`))
	}))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := client.HostGet(t.Context(), HostGetParams{})
	if err != nil || len(hosts) != 1 {
		t.Fatalf("HostGet() = %+v, error %v; want 1 host", hosts, err)
	}
	h := hosts[0]
	if h.Flags != ObjectOriginDiscovered || *h.Status != HostStatusUnmonitored || *h.InventoryMode != InventoryDisabled ||
		*h.IPMIAuthType != IPMIAuthDefault || h.IPMIPrivilege != IPMIPrivilegeAdmin || h.MaintenanceStatus != HostMaintenanceStatusActive ||
		h.MaintenanceType != MaintenanceTypeNoData || *h.MonitoredBy != MonitoredByProxyGroup ||
		h.ActiveAvailable != AvailabilityUnavailable || h.TLSAccept != TLSPSK|TLSCert {
		t.Errorf("HostGet() decoded %+v", h)
	}
	if d := h.HostDiscovery; d.Status != DiscoveryStatusLost || d.DisableSource != DisableSourceLLD {
		t.Errorf("HostGet() decoded the discovery data %+v", *d)
	}
}
