package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Schedule    *scheduleDTO      `json:"schedule,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduleID  *int64            `json:"schedule_id,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type scheduleDTO struct {
	Type          taskdomain.ScheduleType `json:"type"`
	EveryNDays    int                     `json:"every_n_days,omitempty"`
	DayOfMonth    int                     `json:"day_of_month,omitempty"`
	SpecificDates []time.Time             `json:"specific_dates,omitempty"`
	Parity        taskdomain.ParityType   `json:"parity,omitempty"`
	StartsAt      time.Time               `json:"starts_at,omitempty"`
	EndsAt        time.Time               `json:"ends_at,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduleID:  task.ScheduleID,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}
