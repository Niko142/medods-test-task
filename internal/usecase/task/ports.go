package task

import (
	"context"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type TaskRepository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	CreateBatch(ctx context.Context, tasks []taskdomain.Task) error
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type ScheduleRepository interface {
	Create(ctx context.Context, task *taskdomain.Schedule) (*taskdomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	GetScheduleByID(ctx context.Context, id int64) (*taskdomain.Schedule, error)
	DeleteSchedule(ctx context.Context, id int64) error
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Schedule    *taskdomain.Schedule
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}
