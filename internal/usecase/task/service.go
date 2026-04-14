package task

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	"github.com/jackc/pgx/v5/pgconn"
)

type Service struct {
	repo         TaskRepository
	scheduleRepo ScheduleRepository
	now          func() time.Time

	maxOccurrences int
}

func NewService(repo TaskRepository, scheduleRepo ScheduleRepository) *Service {
	return &Service{
		repo:         repo,
		scheduleRepo: scheduleRepo,
		now:          func() time.Time { return time.Now().UTC() },

		maxOccurrences: 100,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()

	if normalized.Schedule == nil {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		return s.repo.Create(ctx, model)
	}

	// For scheduled tasks, we create the schedule first
	savedSchedule, err := s.scheduleRepo.Create(ctx, normalized.Schedule)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, fmt.Errorf("%w: schedule already exists", ErrInvalidInput)
			}
		}
		return nil, err
	}

	dates, err := generateDates(normalized.Schedule, s.maxOccurrences)
	if err != nil {
		_ = s.scheduleRepo.Delete(ctx, savedSchedule.ID)
		return nil, err
	}

	if len(dates) == 0 {
		_ = s.scheduleRepo.Delete(ctx, savedSchedule.ID)
		return nil, fmt.Errorf("%w: no generated dates", ErrInvalidInput)
	}

	models := make([]taskdomain.Task, 0, len(dates))

	for _, date := range dates {
		models = append(models, taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduleID:  &savedSchedule.ID,
			CreatedAt:   date,
			UpdatedAt:   date,
		})
	}

	if err := s.repo.CreateBatch(ctx, models); err != nil {
		_ = s.scheduleRepo.Delete(ctx, savedSchedule.ID)
		return nil, err
	}

	first := models[0]
	return &first, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetScheduleByID(ctx context.Context, id int64) (*taskdomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: schedule_id must be positive", ErrInvalidInput)
	}
	return s.scheduleRepo.GetByID(ctx, id)
}

func (s *Service) DeleteSchedule(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: schedule_id must be positive", ErrInvalidInput)
	}
	return s.scheduleRepo.Delete(ctx, id)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := validateSchedule(input.Schedule); err != nil {
		return CreateInput{}, err
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateSchedule(s *taskdomain.Schedule) error {
	if s == nil {
		return nil
	}

	switch s.Type {
	case taskdomain.ScheduleDaily:
		if s.EveryNDays <= 0 {
			return fmt.Errorf("%w: every_n_days must be positive for daily schedule", ErrInvalidInput)
		}
	case taskdomain.ScheduleMonthly:
		if s.DayOfMonth < 1 || s.DayOfMonth > 31 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 31", ErrInvalidInput)
		}
	case taskdomain.ScheduleSpecificDays:
		if len(s.SpecificDates) == 0 {
			return fmt.Errorf("%w: specific_dates is required for specific_days schedule", ErrInvalidInput)
		}
	case taskdomain.ScheduleEvenOdd:
		if s.Parity != taskdomain.ParityEven && s.Parity != taskdomain.ParityOdd {
			return fmt.Errorf("%w: parity must be 'even' or 'odd' for even_odd schedule", ErrInvalidInput)
		}

	default:
		return fmt.Errorf("%w: unknown schedule type", ErrInvalidInput)
	}

	if s.StartsAt.IsZero() || s.EndsAt.IsZero() {
		return fmt.Errorf("%w: starts_at and ends_at are required", ErrInvalidInput)
	}

	if !s.EndsAt.After(s.StartsAt) {
		return fmt.Errorf("%w: ends_at must be after starts_at", ErrInvalidInput)
	}

	return nil
}
