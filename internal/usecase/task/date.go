package task

import (
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func generateDates(s *taskdomain.Schedule) ([]time.Time, error) {
	switch s.Type {
	case taskdomain.ScheduleDaily:
		return generateDailyDates(s)
	case taskdomain.ScheduleMonthly:
		return generateMonthlyDates(s)
	default:
		return nil, fmt.Errorf("%w: unsupported schedule type: ", ErrInvalidInput)
	}
}

func generateDailyDates(s *taskdomain.Schedule) ([]time.Time, error) {
	var dates []time.Time
	current := s.StartsAt

	for !current.After(s.EndsAt) {
		dates = append(dates, current)
		current = current.AddDate(0, 0, s.EveryNDays)
	}

	return dates, nil
}

func generateMonthlyDates(s *taskdomain.Schedule) ([]time.Time, error) {
	var dates []time.Time
	current := time.Date(
		s.StartsAt.Year(),
		s.StartsAt.Month(),
		s.DayOfMonth,
		0, 0, 0, 0,
		time.UTC,
	)

	if current.Before(s.StartsAt) {
		current = current.AddDate(0, 1, 0)
	}
	for !current.After(s.EndsAt) {
		dates = append(dates, current)
		current = current.AddDate(0, 1, 0)
	}

	return dates, nil
}
