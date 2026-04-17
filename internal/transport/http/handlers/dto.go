package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type createTaskRequestDTO struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      taskdomain.Status      `json:"status"`
	ScheduledAt time.Time              `json:"scheduled_at"`
	Recurrence  *taskdomain.Recurrence `json:"recurrence,omitempty"`
}

type updateTaskRequestDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt time.Time         `json:"scheduled_at"`
}

type createTasksResponseDTO struct {
	Items []taskDTO `json:"items"`
	Count int       `json:"count"`
}

type taskDTO struct {
	ID                int64                  `json:"id"`
	Title             string                 `json:"title"`
	Description       string                 `json:"description"`
	Status            taskdomain.Status      `json:"status"`
	ScheduledAt       time.Time              `json:"scheduled_at"`
	RecurrenceGroupID *string                `json:"recurrence_group_id,omitempty"`
	Recurrence        *taskdomain.Recurrence `json:"recurrence,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:                task.ID,
		Title:             task.Title,
		Description:       task.Description,
		Status:            task.Status,
		ScheduledAt:       task.ScheduledAt,
		RecurrenceGroupID: task.RecurrenceGroupID,
		Recurrence:        task.Recurrence,
		CreatedAt:         task.CreatedAt,
		UpdatedAt:         task.UpdatedAt,
	}
}
