package task

import (
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func generateDates(s *taskdomain.Schedule, limit int) ([]time.Time, error) {
	switch s.Type {
	case taskdomain.ScheduleDaily:
		return generateDailyDates(s, limit)
	case taskdomain.ScheduleMonthly:
		return generateMonthlyDates(s, limit)
	case taskdomain.ScheduleSpecificDays:
		return generateSpecificDates(s, limit)
	case taskdomain.ScheduleEvenOdd:
		return generateEvenOddDates(s, limit)
	default:
		return nil, fmt.Errorf("%w: unsupported schedule type: ", ErrInvalidInput)
	}
}

func generateDailyDates(s *taskdomain.Schedule, limit int) ([]time.Time, error) {
	var dates []time.Time
	current := s.StartsAt

	for !current.After(s.EndsAt) && len(dates) < limit {
		dates = append(dates, current)
		current = current.AddDate(0, 0, s.EveryNDays)
	}

	return dates, nil
}

func generateMonthlyDates(s *taskdomain.Schedule, limit int) ([]time.Time, error) {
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

	for !current.After(s.EndsAt) && len(dates) < limit {
		if current.Day() == s.DayOfMonth {
			dates = append(dates, current)
		}
		current = current.AddDate(0, 1, 0)
	}

	return dates, nil
}

func generateSpecificDates(s *taskdomain.Schedule, limit int) ([]time.Time, error) {
	if len(s.SpecificDates) == 0 {
		return nil, fmt.Errorf("%w: no specific dates", ErrInvalidInput)
	}

	if len(s.SpecificDates) > limit {
		return s.SpecificDates[:limit], nil
	}

	return s.SpecificDates, nil
}

func generateEvenOddDates(s *taskdomain.Schedule, limit int) ([]time.Time, error) {
	var dates []time.Time
	current := s.StartsAt

	for !current.After(s.EndsAt) && len(dates) < limit {
		day := current.Day()
		isEven := day%2 == 0

		if (s.Parity == taskdomain.ParityEven && isEven) || (s.Parity == taskdomain.ParityOdd && !isEven) {
			dates = append(dates, current)
		}

		current = current.AddDate(0, 0, 1)
	}

	return dates, nil
}
