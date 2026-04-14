package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) Create(ctx context.Context, s *taskdomain.Schedule) (*taskdomain.Schedule, error) {
	const query = `
        INSERT INTO schedules (type, every_n_days, day_of_month, specific_dates, parity, starts_at, ends_at, signature, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id, type, every_n_days, day_of_month, specific_dates, parity, starts_at, ends_at, signature, created_at
    `

	row := r.pool.QueryRow(ctx, query, s.Type,
		nullableInt(s.EveryNDays),
		nullableInt(s.DayOfMonth), s.SpecificDates,
		nullableString(string(s.Parity)),
		nullableTime(s.StartsAt),
		nullableTime(s.EndsAt),
		s.Signature(),
		time.Now().UTC(),
	)

	return scanSchedule(row)
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id int64) (*taskdomain.Schedule, error) {
	const query = `
		SELECT id, type, every_n_days, day_of_month, specific_dates, parity, starts_at, ends_at, created_at
		FROM schedules
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	return scanSchedule(row)
}

func (r *ScheduleRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM schedules WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func scanSchedule(row taskScanner) (*taskdomain.Schedule, error) {
	var s taskdomain.Schedule
	var (
		everyNDays    *int
		dayOfMonth    *int
		specificDates []time.Time
		parity        *string
		startsAt      *time.Time
		endsAt        *time.Time
	)

	if err := row.Scan(
		&s.ID,
		&s.Type,
		&everyNDays,
		&dayOfMonth,
		&specificDates,
		&parity,
		&startsAt,
		&endsAt,
		&s.CreatedAt,
	); err != nil {
		return nil, err
	}

	if everyNDays != nil {
		s.EveryNDays = *everyNDays
	}
	if dayOfMonth != nil {
		s.DayOfMonth = *dayOfMonth
	}
	if parity != nil {
		s.Parity = taskdomain.ParityType(*parity)
	}
	if startsAt != nil {
		s.StartsAt = *startsAt
	}
	if endsAt != nil {
		s.EndsAt = *endsAt
	}

	s.SpecificDates = specificDates

	return &s, nil
}

func nullableInt(value int) *int {
	if value == 0 {
		return nil
	}
	return &value
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func nullableTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}
