package zabbix

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestEnumValues(t *testing.T) {
	for _, tt := range []struct {
		name      string
		got, want []int
	}{
		{"Severity", []int{int(SeverityNotClassified), int(SeverityInformation), int(SeverityWarning), int(SeverityAverage), int(SeverityHigh), int(SeverityDisaster)}, []int{0, 1, 2, 3, 4, 5}},
		{"EventSource", []int{int(EventSourceTrigger), int(EventSourceInternal), int(EventSourceService)}, []int{0, 3, 4}},
		{"EventObject", []int{int(EventObjectTrigger), int(EventObjectItem), int(EventObjectLLDRule), int(EventObjectService)}, []int{0, 4, 5, 6}},
		{"TagEvalType", []int{int(TagEvalTypeAndOr), int(TagEvalTypeOr)}, []int{0, 2}},
		{"TagFilterOperator", []int{int(TagFilterOperatorContains), int(TagFilterOperatorEquals), int(TagFilterOperatorNotContains),
			int(TagFilterOperatorNotEquals), int(TagFilterOperatorExists), int(TagFilterOperatorNotExists)}, []int{0, 1, 2, 3, 4, 5}},
		{"TLSMode", []int{int(TLSNoEncryption), int(TLSPSK), int(TLSCert)}, []int{1, 2, 4}},
		{"EventUpdateAction", []int{int(EventUpdateClose), int(EventUpdateAcknowledge), int(EventUpdateMessage), int(EventUpdateSeverity),
			int(EventUpdateUnacknowledge), int(EventUpdateSuppress), int(EventUpdateUnsuppress), int(EventUpdateRankToCause),
			int(EventUpdateRankToSymptom), int(EventUpdateMaintenanceSuppress), int(EventUpdateMaintenanceUnsuppress), int(EventUpdateCEP)},
			[]int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048}},
	} {
		if !reflect.DeepEqual(tt.got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

// TestProblemGetTypes checks the filters ProblemGet sends and how it decodes the numbers the server
// returns as strings.
func TestProblemGetTypes(t *testing.T) {
	var params map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Params map[string]any }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		params = request.Params
		io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":[
			{"eventid":"1","source":"3","object":"5","severity":"4","acknowledged":"1","suppressed":"0",
			 "acknowledges":[{"acknowledgeid":"7","action":"10","old_severity":"0","new_severity":"4"}]},
			{"eventid":"2","source":"0","object":"0","severity":"0","acknowledged":"0","suppressed":"1"}
		]}`)
	}))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, WithAPIToken("token"))
	if err != nil {
		t.Fatal(err)
	}

	problems, err := client.ProblemGet(context.Background(), ProblemGetParams{
		Source:     new(EventSourceTrigger),
		Object:     new(EventObjectTrigger),
		Action:     EventUpdateAcknowledge | EventUpdateSuppress,
		Severities: []Severity{SeverityNotClassified, SeverityHigh},
		EvalType:   new(TagEvalTypeAndOr),
		Tags:       []TagFilter{{Tag: "a", Operator: new(TagFilterOperatorContains)}},
	})
	if err != nil {
		t.Fatal(err)
	}

	wantParams := map[string]any{"source": 0.0, "object": 0.0, "action": 34.0, "severities": []any{0.0, 4.0},
		"evaltype": 0.0, "tags": []any{map[string]any{"tag": "a", "operator": 0.0}}}
	if !reflect.DeepEqual(params, wantParams) {
		t.Errorf("sent %v, want %v", params, wantParams)
	}
	want := []Problem{
		{EventID: "1", Source: EventSourceInternal, Object: EventObjectLLDRule, Severity: SeverityHigh, Acknowledged: true,
			Acknowledges: []ProblemAcknowledge{{AcknowledgeID: "7", Action: EventUpdateAcknowledge | EventUpdateSeverity, NewSeverity: SeverityHigh}}},
		{EventID: "2", Suppressed: true},
	}
	if !reflect.DeepEqual(problems, want) {
		t.Errorf("got %+v, want %+v", problems, want)
	}
}

// TestTagFilterRequests checks the tag filters each get method sends.
func TestTagFilterRequests(t *testing.T) {
	tags := []TagFilter{{Tag: "a", Value: "b", Operator: new(TagFilterOperatorContains)}, {Tag: "c"}}
	for _, params := range []any{
		ProblemGetParams{EvalType: new(TagEvalTypeAndOr), Tags: tags},
		ItemGetParams{EvalType: new(TagEvalTypeAndOr), Tags: tags},
		TemplateGetParameters{EvalType: new(TagEvalTypeAndOr), Tags: tags},
	} {
		got, err := json.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"evaltype":0,"tags":[{"tag":"a","value":"b","operator":0},{"tag":"c"}]}`; string(got) != want {
			t.Errorf("%T sends %s, want %s", params, got, want)
		}
	}
}
