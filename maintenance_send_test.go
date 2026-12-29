package zabbix

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// sendMaintenances passes maintenances to MaintenanceCreate and to MaintenanceUpdate, and calls check in a
// subtest for each with the objects that were sent.
func sendMaintenances(t *testing.T, maintenances []Maintenance, check func(t *testing.T, sent []map[string]any)) {
	t.Helper()
	fake, url := newFakeZabbix(t, "7.0.0", "")
	client := authenticatedClient(t, url)

	for method, call := range map[string]func() error{
		"maintenance.create": func() error {
			_, err := client.MaintenanceCreate(t.Context(), maintenances)
			return err
		},
		"maintenance.update": func() error {
			_, err := client.MaintenanceUpdate(t.Context(), maintenances)
			return err
		},
	} {
		t.Run(method, func(t *testing.T) {
			if err := call(); err != nil {
				t.Fatal(err)
			}
			fake.mu.Lock()
			raw := fake.params[method]
			fake.mu.Unlock()
			var sent []map[string]any
			if err := json.Unmarshal(raw, &sent); err != nil {
				t.Fatalf("params are not a list of objects: %s", raw)
			}
			if sent == nil || len(sent) != len(maintenances) {
				t.Fatalf("sent %s, want a list of %d", raw, len(maintenances))
			}
			check(t, sent)
		})
	}
}

// TestMaintenanceListCleanup checks that the values the server rejects are left out of every maintenance in
// the list, and that the caller's maintenances aren't changed.
func TestMaintenanceListCleanup(t *testing.T) {
	fetched := func() Maintenance { // as returned by MaintenanceGet for a maintenance without data collection
		return Maintenance{
			MaintenanceID: "1", MaintenanceType: new(MaintenanceTypeNoData), TagsEvalType: new(MaintenanceTagsEvalTypeAndOr),
			Tags: []MaintenanceProblemTag{}, Triggers: []TriggerRef{}, EventNames: []MaintenanceEventName{},
			TimePeriods:        []MaintenanceTimePeriod{{StartDate: 60, Period: 3600, Every: 1}},
			ReturnedHostGroups: []HostGroup{{GroupID: "2", Name: "Linux servers"}},
		}
	}
	withData := fetched()
	withData.MaintenanceType = new(MaintenanceTypeWithData)
	maintenances := []Maintenance{fetched(), withData, fetched()}

	period := []any{map[string]any{"start_date": 60.0, "period": 3600.0}}
	noData := map[string]any{"maintenanceid": "1", "maintenance_type": 1.0, "timeperiods": period}
	want := []map[string]any{noData, {"maintenanceid": "1", "maintenance_type": 0.0, "timeperiods": period,
		"tags_evaltype": 0.0, "tags": []any{}, "triggers": []any{}, "event_names": []any{}}, noData}

	sendMaintenances(t, maintenances, func(t *testing.T, sent []map[string]any) {
		if !reflect.DeepEqual(sent, want) {
			t.Errorf("sent %v\nwant %v", sent, want)
		}
		if !reflect.DeepEqual(maintenances, []Maintenance{fetched(), withData, fetched()}) || withData.TimePeriods[0].Every != 1 {
			t.Errorf("the caller's maintenances were changed: %+v", maintenances)
		}
	})
}

// TestMaintenanceEmptyList checks that a nil list is sent as an empty one, for which the server's error is
// clearer than for null.
func TestMaintenanceEmptyList(t *testing.T) {
	sendMaintenances(t, nil, func(*testing.T, []map[string]any) {})
}

// TestMaintenanceGetFillsHostGroups checks that the groups MaintenanceGet returns are also in the field
// that create and update send, unless the response has no IDs for them.
func TestMaintenanceGetFillsHostGroups(t *testing.T) {
	for name, tt := range map[string]struct {
		response string
		want     []HostGroupRef
	}{
		"not selected": {`{}`, nil},
		"no groups":    {`{"hostgroups":[]}`, []HostGroupRef{}},
		"groups":       {`{"hostgroups":[{"groupid":"2","name":"a"},{"groupid":"4","name":"b"}]}`, []HostGroupRef{{GroupID: "2"}, {GroupID: "4"}}},
		"names only":   {`{"hostgroups":[{"name":"a"}]}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":[` + tt.response + `]}`))
			}))
			defer srv.Close()
			client, err := NewClient(srv.URL, WithAPIToken("token"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.MaintenanceGet(t.Context(), MaintenanceGetParams{})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got[0].HostGroups, tt.want) {
				t.Errorf("HostGroups = %#v, want %#v", got[0].HostGroups, tt.want)
			}
		})
	}
}
