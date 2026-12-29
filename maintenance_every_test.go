package zabbix

import "testing"

// TestOneTimePeriodEvery checks that only the every value MaintenanceGet returns for one-time periods
// is left out, and that the caller's periods aren't changed.
func TestOneTimePeriodEvery(t *testing.T) {
	periods := []MaintenanceTimePeriod{
		{TimePeriodType: MaintenanceTimePeriodOneTime, StartDate: 1, Every: 1},
		{TimePeriodType: MaintenanceTimePeriodOneTime, StartDate: 1, Every: 2}, // a mistake: the server must see it
		{Every: 1}, // the type was forgotten: the server must see it
		{TimePeriodType: MaintenanceTimePeriodDaily, Every: 1},
	}
	want := []any{nil, 2.0, 1.0, 1.0}

	sendMaintenances(t, []Maintenance{{TimePeriods: periods}}, func(t *testing.T, sent []map[string]any) {
		for i, p := range sent[0]["timeperiods"].([]any) {
			if got := p.(map[string]any)["every"]; got != want[i] {
				t.Errorf("period %d: every sent = %v, want %v", i, got, want[i])
			}
		}
		if periods[0].Every != 1 {
			t.Error("the caller's period was changed")
		}
	})
}
