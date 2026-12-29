package zabbix

import (
	"context"
	"testing"
)

// TestOneTimePeriodEvery checks that only the every value MaintenanceGet returns for one-time periods
// is left out, and that the caller's periods aren't changed.
func TestOneTimePeriodEvery(t *testing.T) {
	fake, url := newFakeZabbix(t, "7.0.0", "")
	client := authenticatedClient(t, url)

	periods := []MaintenanceTimePeriod{
		{TimePeriodType: MaintenanceTimePeriodOneTime, StartDate: 1, Every: 1},
		{TimePeriodType: MaintenanceTimePeriodOneTime, StartDate: 1, Every: 2}, // a mistake: the server must see it
		{Every: 1}, // the type was forgotten: the server must see it
		{TimePeriodType: MaintenanceTimePeriodDaily, Every: 1},
	}
	want := []any{nil, 2.0, 1.0, 1.0}

	for method, call := range map[string]func() error{
		"maintenance.create": func() error {
			_, err := client.MaintenanceCreate(context.Background(), MaintenanceCreateParams{Maintenance{TimePeriods: periods}})
			return err
		},
		"maintenance.update": func() error {
			_, err := client.MaintenanceUpdate(context.Background(), MaintenanceUpdateParams{Maintenance{TimePeriods: periods}})
			return err
		},
	} {
		t.Run(method, func(t *testing.T) {
			if err := call(); err != nil {
				t.Fatal(err)
			}
			sent := fake.sentParams(t, method)["timeperiods"].([]any)
			for i, p := range sent {
				if got := p.(map[string]any)["every"]; got != want[i] {
					t.Errorf("period %d: every sent = %v, want %v", i, got, want[i])
				}
			}
			if periods[0].Every != 1 {
				t.Error("the caller's period was changed")
			}
		})
	}
}
