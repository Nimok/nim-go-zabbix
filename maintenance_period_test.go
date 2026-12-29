//go:build integration

package zabbix_test

import (
	"reflect"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// rawPeriod returns the maintenance's only time period as the server returns it, without the fields that are 0.
func rawPeriod(t *testing.T, api *rawAPI, id string) map[string]string {
	t.Helper()
	var got []struct{ TimePeriods []map[string]string }
	api.call(t, "maintenance.get", map[string]any{"maintenanceids": id, "output": "extend", "selectTimeperiods": "extend"}, &got)
	if len(got) != 1 || len(got[0].TimePeriods) != 1 {
		t.Fatalf("maintenance.get returned %+v, want 1 maintenance with 1 time period", got)
	}
	period := got[0].TimePeriods[0]
	for k, v := range period {
		if v == "0" {
			delete(period, k)
		}
	}
	return period
}

// TestMaintenanceTimePeriodTypes creates a maintenance with each kind of time period, and checks what the
// server stores, what MaintenanceGet returns, and that a copy gets the same period.
func TestMaintenanceTimePeriodTypes(t *testing.T) {
	client, api := newClearClient(t)
	for _, tt := range []struct {
		name   string
		period zabbix.MaintenanceTimePeriod
		want   map[string]string
	}{
		{"one-time", zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodOneTime, StartDate: 1900000020, Period: 7200},
			map[string]string{"start_date": "1900000020", "period": "7200", "every": "1"}},
		{"daily", zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodDaily, Every: 10, StartTime: 3600},
			map[string]string{"timeperiod_type": "2", "every": "10", "start_time": "3600", "period": "3600"}},
		{"weekly", zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodWeekly, Every: 2,
			DayOfWeek: zabbix.MaintenanceDayMonday | zabbix.MaintenanceDayFriday},
			map[string]string{"timeperiod_type": "3", "every": "2", "dayofweek": "17", "period": "3600"}},
		{"monthly by day", zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodMonthly, Day: 31,
			Month: zabbix.MaintenanceMonthAll},
			map[string]string{"timeperiod_type": "4", "every": "1", "day": "31", "month": "4095", "period": "3600"}},
		{"monthly by weekday", zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodMonthly, Every: zabbix.MaintenanceWeekLast,
			DayOfWeek: zabbix.MaintenanceDaySunday, Month: zabbix.MaintenanceMonthJanuary | zabbix.MaintenanceMonthDecember},
			map[string]string{"timeperiod_type": "4", "every": "5", "dayofweek": "64", "month": "2049", "period": "3600"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id := createMaintenances(t, client, api, newTestMaintenance("period", tt.period))[0]
			if got := rawPeriod(t, api, id); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("stored %v, want %v", got, tt.want)
			}

			got := getMaintenances(t, client, zabbix.MaintenanceGetParams{MaintenanceIDs: []string{id},
				GetParams: zabbix.GetParams{Output: zabbix.SelectExtendedOutput}, SelectTimeperiods: zabbix.SelectExtendedOutput,
				SelectHosts: []string{"hostid"}, SelectTags: zabbix.SelectExtendedOutput})[0]
			want := tt.period
			want.Every, want.Period = max(want.Every, 1), max(want.Period, zabbix.MaintenanceDefaultPeriodSeconds) // the defaults
			if !reflect.DeepEqual(got.TimePeriods, []zabbix.MaintenanceTimePeriod{want}) {
				t.Errorf("MaintenanceGet() returned %+v, want %+v", got.TimePeriods, want)
			}

			got.MaintenanceID, got.Name = "", got.Name+" copy"
			if copied := rawPeriod(t, api, createMaintenances(t, client, api, got)[0]); !reflect.DeepEqual(copied, tt.want) {
				t.Errorf("the copy has %v, want %v", copied, tt.want)
			}
		})
	}
}

// TestMaintenanceUpdateTimePeriod checks that an update can set the fields of a time period back to 0.
func TestMaintenanceUpdateTimePeriod(t *testing.T) {
	client, api := newClearClient(t)
	byWeekday := zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodMonthly, StartTime: 3600,
		Every: zabbix.MaintenanceWeekLast, DayOfWeek: zabbix.MaintenanceDayMonday, Month: zabbix.MaintenanceMonthAll}
	id := createMaintenances(t, client, api, newTestMaintenance("update-period", byWeekday))[0]

	atMidnight := byWeekday
	atMidnight.StartTime = 0
	byDay := atMidnight
	byDay.Every, byDay.DayOfWeek, byDay.Day = 0, 0, 1

	for _, tt := range []struct { // each update starts from the previous one
		name   string
		period zabbix.MaintenanceTimePeriod
		want   map[string]string
	}{
		{"start time to midnight", atMidnight,
			map[string]string{"timeperiod_type": "4", "every": "5", "dayofweek": "1", "month": "4095", "period": "3600"}},
		{"weekday to day of the month", byDay,
			map[string]string{"timeperiod_type": "4", "every": "1", "day": "1", "month": "4095", "period": "3600"}},
		{"day of the month to weekday", atMidnight,
			map[string]string{"timeperiod_type": "4", "every": "5", "dayofweek": "1", "month": "4095", "period": "3600"}},
		{"monthly to one-time", zabbix.MaintenanceTimePeriod{TimePeriodType: zabbix.MaintenanceTimePeriodOneTime, StartDate: 1900000020},
			map[string]string{"start_date": "1900000020", "every": "1", "period": "3600"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := client.MaintenanceUpdate(t.Context(), []zabbix.Maintenance{
				{MaintenanceID: id, TimePeriods: []zabbix.MaintenanceTimePeriod{tt.period}}}); err != nil {
				t.Fatalf("MaintenanceUpdate() error: %v", err)
			}
			if got := rawPeriod(t, api, id); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("stored %v, want %v", got, tt.want)
			}
		})
	}
}

// TestMaintenanceTagsEvalType checks that the tag evaluation type is stored and returned.
func TestMaintenanceTagsEvalType(t *testing.T) {
	client, api := newClearClient(t)
	var maintenances []zabbix.Maintenance
	want := []zabbix.MaintenanceTagsEvalType{zabbix.MaintenanceTagsEvalTypeOr, zabbix.MaintenanceTagsEvalTypeAndOr}
	for _, typ := range want {
		m := newTestMaintenance("tags-evaltype")
		m.TagsEvalType = new(typ)
		maintenances = append(maintenances, m)
	}
	ids := createMaintenances(t, client, api, maintenances...)
	got := getMaintenances(t, client, zabbix.MaintenanceGetParams{MaintenanceIDs: ids})
	for i, id := range ids {
		if typ := findMaintenance(t, got, id).TagsEvalType; typ == nil || *typ != want[i] {
			t.Errorf("TagsEvalType = %v, want %d", deref(typ), want[i])
		}
	}
}
