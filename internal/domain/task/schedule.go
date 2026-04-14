package task

import (
	"fmt"
	"time"
)

type ScheduleType string

const (
	ScheduleDaily        ScheduleType = "daily"
	ScheduleMonthly      ScheduleType = "monthly"
	ScheduleSpecificDays ScheduleType = "specific_days"
	ScheduleEvenOdd      ScheduleType = "even_odd"
)

type ParityType string

const (
	ParityEven ParityType = "even"
	ParityOdd  ParityType = "odd"
)

type Schedule struct {
	ID            int64        `json:"id"`
	Type          ScheduleType `json:"type"`
	EveryNDays    int          `json:"every_n_days,omitempty"`
	DayOfMonth    int          `json:"day_of_month,omitempty"`
	SpecificDates []time.Time  `json:"specific_dates,omitempty"`
	Parity        ParityType   `json:"parity,omitempty"`
	StartsAt      time.Time    `json:"starts_at"`
	EndsAt        time.Time    `json:"ends_at"`
	CreatedAt     time.Time    `json:"created_at"`
}

func (s *Schedule) Signature() string {
	return fmt.Sprintf(
		"%s|%d|%d|%v|%s|%s|%s",
		s.Type,
		s.EveryNDays,
		s.DayOfMonth,
		s.SpecificDates,
		s.Parity,
		s.StartsAt.UTC().String(),
		s.EndsAt.UTC().String(),
	)
}
