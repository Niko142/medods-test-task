package task

import "time"

type ScheduleType string

const (
	ScheduleDaily   ScheduleType = "daily"
	ScheduleMonthly ScheduleType = "monthly"
)

type Schedule struct {
	Type       ScheduleType `json:"type"`
	EveryNDays int          `json:"every_n_days,omitempty"`
	DayOfMonth int          `json:"day_of_month,omitempty"`
	StartsAt   time.Time    `json:"starts_at"`
	EndsAt     time.Time    `json:"ends_at"`
}
