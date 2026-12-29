package zabbix

import "testing"

func TestMaintenanceConstants(t *testing.T) {
	if MaintenanceTypeWithData != 0 || MaintenanceTypeNoData != 1 {
		t.Fatalf("MaintenanceType constants mismatch: got with_data=%d no_data=%d", MaintenanceTypeWithData, MaintenanceTypeNoData)
	}

	if MaintenanceTagsEvalTypeAndOr != 0 {
		t.Fatalf("MaintenanceTagsEvalTypeAndOr mismatch: got %d", MaintenanceTagsEvalTypeAndOr)
	}
	if MaintenanceTagsEvalTypeOr != 2 {
		t.Fatalf("MaintenanceTagsEvalTypeOr mismatch: got %d", MaintenanceTagsEvalTypeOr)
	}

	if MaintenanceTimePeriodOneTime != 0 ||
		MaintenanceTimePeriodDaily != 2 ||
		MaintenanceTimePeriodWeekly != 3 ||
		MaintenanceTimePeriodMonthly != 4 {
		t.Fatalf(
			"MaintenanceTimePeriod constants mismatch: got one=%d daily=%d weekly=%d monthly=%d",
			MaintenanceTimePeriodOneTime,
			MaintenanceTimePeriodDaily,
			MaintenanceTimePeriodWeekly,
			MaintenanceTimePeriodMonthly,
		)
	}

	if MaintenanceTagOperatorEquals != 0 || MaintenanceTagOperatorContains != 2 {
		t.Fatalf(
			"MaintenanceTagOperator constants mismatch: got equals=%d contains=%d",
			MaintenanceTagOperatorEquals,
			MaintenanceTagOperatorContains,
		)
	}

	if MaintenanceTagOperatorNotEquals != 1 || MaintenanceTagOperatorNotContains != 3 {
		t.Fatalf(
			"MaintenanceTagOperator 8.0 constants mismatch: got not_equals=%d not_contains=%d",
			MaintenanceTagOperatorNotEquals,
			MaintenanceTagOperatorNotContains,
		)
	}

	if MaintenanceEventNameOperatorContains != 2 || MaintenanceEventNameOperatorNotContains != 3 {
		t.Fatalf(
			"MaintenanceEventNameOperator constants mismatch: got contains=%d not_contains=%d",
			MaintenanceEventNameOperatorContains,
			MaintenanceEventNameOperatorNotContains,
		)
	}

	for i, day := range []MaintenanceDayOfWeek{
		MaintenanceDayMonday, MaintenanceDayTuesday, MaintenanceDayWednesday, MaintenanceDayThursday,
		MaintenanceDayFriday, MaintenanceDaySaturday, MaintenanceDaySunday,
	} {
		if day != 1<<i {
			t.Errorf("day %d of the week = %d, want %d", i+1, day, 1<<i)
		}
	}

	var all MaintenanceMonth
	for i, month := range []MaintenanceMonth{
		MaintenanceMonthJanuary, MaintenanceMonthFebruary, MaintenanceMonthMarch, MaintenanceMonthApril,
		MaintenanceMonthMay, MaintenanceMonthJune, MaintenanceMonthJuly, MaintenanceMonthAugust,
		MaintenanceMonthSeptember, MaintenanceMonthOctober, MaintenanceMonthNovember, MaintenanceMonthDecember,
	} {
		if month != 1<<i {
			t.Errorf("month %d = %d, want %d", i+1, month, 1<<i)
		}
		all |= month
	}
	if MaintenanceMonthAll != all {
		t.Errorf("MaintenanceMonthAll = %d, want %d", MaintenanceMonthAll, all)
	}

	if MaintenanceWeekFirst != 1 || MaintenanceWeekLast != 5 {
		t.Fatalf("Maintenance week constants mismatch: got first=%d last=%d", MaintenanceWeekFirst, MaintenanceWeekLast)
	}

	if MaintenanceDefaultPeriodSeconds != 3600 {
		t.Fatalf("MaintenanceDefaultPeriodSeconds mismatch: got %d", MaintenanceDefaultPeriodSeconds)
	}
}
