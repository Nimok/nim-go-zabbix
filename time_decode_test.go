package zabbix

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestTimeDecoding checks the time fields of results that the live tests don't get, such as log entries
// and suppressed problems. The server sends the numbers as text.
func TestTimeDecoding(t *testing.T) {
	results := map[string]string{
		"history.get": `[{"itemid":"1","clock":"1767000000","ns":"123456789","value":"a","timestamp":"1766999999"}]`,
		"problem.get": `[{"eventid":"1","clock":"1767000000","ns":"999999999","r_clock":"1767000060","r_ns":"5",
			"acknowledges":[{"clock":"1767000030","suppress_until":"1767003600"}],
			"suppression_data":[{"maintenanceid":"1","suppress_until":"1767007200"}],
			"tags":[{"tag":"service","value":"database"}]}]`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":`+results[request.Method]+`}`)
	}))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}

	history, err := client.HistoryGet(t.Context(), HistoryGetParams{})
	if err != nil || len(history) != 1 {
		t.Fatalf("HistoryGet() = %+v, error %v; want 1 value", history, err)
	}
	if h := history[0]; h.Clock != 1767000000 || h.Ns != 123456789 || h.Timestamp != 1766999999 {
		t.Errorf("HistoryGet() decoded %+v", h)
	}

	problems, err := client.ProblemGet(t.Context(), ProblemGetParams{})
	if err != nil || len(problems) != 1 {
		t.Fatalf("ProblemGet() = %+v, error %v; want 1 problem", problems, err)
	}
	p := problems[0]
	if p.Clock != 1767000000 || p.Ns != 999999999 || p.RClock != 1767000060 || p.RNs != 5 ||
		len(p.Acknowledges) != 1 || p.Acknowledges[0].Clock != 1767000030 || p.Acknowledges[0].SuppressUntil != 1767003600 ||
		len(p.SuppressionData) != 1 || p.SuppressionData[0].SuppressUntil != 1767007200 ||
		len(p.Tags) != 1 || p.Tags[0] != (Tag{Tag: "service", Value: "database"}) {
		t.Errorf("ProblemGet() decoded %+v", p)
	}
}
