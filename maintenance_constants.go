package zabbix

// MaintenanceType is whether data is collected during a maintenance (`maintenance_type`).
type MaintenanceType int

const (
	MaintenanceTypeWithData MaintenanceType = 0
	MaintenanceTypeNoData   MaintenanceType = 1
)

// MaintenanceTagsEvalType is how the problem tags of a maintenance combine (`tags_evaltype`).
type MaintenanceTagsEvalType int

const (
	MaintenanceTagsEvalTypeAndOr MaintenanceTagsEvalType = 0
	MaintenanceTagsEvalTypeOr    MaintenanceTagsEvalType = 2
)

// MaintenanceTimePeriodType is how often a maintenance time period occurs (`timeperiod_type`).
type MaintenanceTimePeriodType int

const (
	MaintenanceTimePeriodOneTime MaintenanceTimePeriodType = 0
	MaintenanceTimePeriodDaily   MaintenanceTimePeriodType = 2
	MaintenanceTimePeriodWeekly  MaintenanceTimePeriodType = 3
	MaintenanceTimePeriodMonthly MaintenanceTimePeriodType = 4
)

// MaintenanceTagOperator compares the tag of a problem with a problem tag of a maintenance (`operator`).
type MaintenanceTagOperator int

const (
	MaintenanceTagOperatorEquals      MaintenanceTagOperator = 0
	MaintenanceTagOperatorNotEquals   MaintenanceTagOperator = 1 // Zabbix 8.0+
	MaintenanceTagOperatorContains    MaintenanceTagOperator = 2
	MaintenanceTagOperatorNotContains MaintenanceTagOperator = 3 // Zabbix 8.0+
)

// MaintenanceEventNameOperator compares the event name of a problem with an event name of a
// maintenance (`operator`, Zabbix 8.0+).
type MaintenanceEventNameOperator int

const (
	MaintenanceEventNameOperatorContains    MaintenanceEventNameOperator = 2
	MaintenanceEventNameOperatorNotContains MaintenanceEventNameOperator = 3
)

// MaintenanceDayOfWeek is a bitmask of the weekdays of a weekly or monthly time period (`dayofweek`),
// e.g. MaintenanceDayMonday | MaintenanceDayFriday.
type MaintenanceDayOfWeek int

const (
	MaintenanceDayMonday    MaintenanceDayOfWeek = 1
	MaintenanceDayTuesday   MaintenanceDayOfWeek = 2
	MaintenanceDayWednesday MaintenanceDayOfWeek = 4
	MaintenanceDayThursday  MaintenanceDayOfWeek = 8
	MaintenanceDayFriday    MaintenanceDayOfWeek = 16
	MaintenanceDaySaturday  MaintenanceDayOfWeek = 32
	MaintenanceDaySunday    MaintenanceDayOfWeek = 64
)

// MaintenanceMonth is a bitmask of the months of a monthly time period (`month`),
// e.g. MaintenanceMonthJanuary | MaintenanceMonthJuly.
type MaintenanceMonth int

const (
	MaintenanceMonthJanuary   MaintenanceMonth = 1
	MaintenanceMonthFebruary  MaintenanceMonth = 2
	MaintenanceMonthMarch     MaintenanceMonth = 4
	MaintenanceMonthApril     MaintenanceMonth = 8
	MaintenanceMonthMay       MaintenanceMonth = 16
	MaintenanceMonthJune      MaintenanceMonth = 32
	MaintenanceMonthJuly      MaintenanceMonth = 64
	MaintenanceMonthAugust    MaintenanceMonth = 128
	MaintenanceMonthSeptember MaintenanceMonth = 256
	MaintenanceMonthOctober   MaintenanceMonth = 512
	MaintenanceMonthNovember  MaintenanceMonth = 1024
	MaintenanceMonthDecember  MaintenanceMonth = 2048
	MaintenanceMonthAll       MaintenanceMonth = 4095
)

// Week of the month for MaintenanceTimePeriod.Every in monthly periods with DayOfWeek. Untyped, because
// Every is a plain number of days or weeks in daily and weekly periods.
const (
	MaintenanceWeekFirst  = 1
	MaintenanceWeekSecond = 2
	MaintenanceWeekThird  = 3
	MaintenanceWeekFourth = 4
	MaintenanceWeekLast   = 5
)

// Default period in seconds used by Zabbix when `period` is omitted.
const (
	MaintenanceDefaultPeriodSeconds = 3600
)
