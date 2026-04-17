package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type fakeTaskUsecase struct {
	createResult []taskdomain.Task
	createInput  taskusecase.CreateInput
	createErr    error
}

func (f *fakeTaskUsecase) Create(_ context.Context, input taskusecase.CreateInput) ([]taskdomain.Task, error) {
	f.createInput = input
	return f.createResult, f.createErr
}

func (f *fakeTaskUsecase) GetByID(_ context.Context, _ int64) (*taskdomain.Task, error) {
	return nil, nil
}

func (f *fakeTaskUsecase) Update(_ context.Context, _ int64, _ taskusecase.UpdateInput) (*taskdomain.Task, error) {
	return nil, nil
}

func (f *fakeTaskUsecase) Delete(_ context.Context, _ int64) error {
	return nil
}

func (f *fakeTaskUsecase) List(_ context.Context) ([]taskdomain.Task, error) {
	return nil, nil
}

func TestTaskHandlerCreate_ReturnsCreatedTasks(t *testing.T) {
	t.Parallel()

	groupID := "series-1"
	scheduledAt := time.Date(2026, 4, 17, 9, 0, 0, 0, time.UTC)
	repeatUntil := "2026-04-19"
	everyNDays := 1

	usecase := &fakeTaskUsecase{
		createResult: []taskdomain.Task{
			{
				ID:                1,
				Title:             "Daily calls",
				Description:       "Morning follow-up",
				Status:            taskdomain.StatusNew,
				ScheduledAt:       scheduledAt,
				RecurrenceGroupID: &groupID,
				Recurrence: &taskdomain.Recurrence{
					Type:        taskdomain.RecurrenceTypeDaily,
					EveryNDays:  &everyNDays,
					RepeatUntil: &repeatUntil,
				},
				CreatedAt: scheduledAt,
				UpdatedAt: scheduledAt,
			},
			{
				ID:                2,
				Title:             "Daily calls",
				Description:       "Morning follow-up",
				Status:            taskdomain.StatusNew,
				ScheduledAt:       scheduledAt.AddDate(0, 0, 1),
				RecurrenceGroupID: &groupID,
				Recurrence: &taskdomain.Recurrence{
					Type:        taskdomain.RecurrenceTypeDaily,
					EveryNDays:  &everyNDays,
					RepeatUntil: &repeatUntil,
				},
				CreatedAt: scheduledAt,
				UpdatedAt: scheduledAt,
			},
		},
	}

	handler := NewTaskHandler(usecase)

	body := map[string]any{
		"title":        "Daily calls",
		"description":  "Morning follow-up",
		"status":       "new",
		"scheduled_at": "2026-04-17T09:00:00Z",
		"recurrence": map[string]any{
			"type":         "daily",
			"every_n_days": 1,
			"repeat_until": "2026-04-19",
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(payload))
	recorder := httptest.NewRecorder()

	handler.Create(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}

	if usecase.createInput.Title != "Daily calls" {
		t.Fatalf("title = %q, want %q", usecase.createInput.Title, "Daily calls")
	}
	if usecase.createInput.Recurrence == nil || usecase.createInput.Recurrence.Type != taskdomain.RecurrenceTypeDaily {
		t.Fatalf("expected recurrence type daily, got %+v", usecase.createInput.Recurrence)
	}

	var response createTasksResponseDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if response.Count != 2 {
		t.Fatalf("count = %d, want %d", response.Count, 2)
	}
	if len(response.Items) != 2 {
		t.Fatalf("items len = %d, want %d", len(response.Items), 2)
	}
	if response.Items[0].RecurrenceGroupID == nil || *response.Items[0].RecurrenceGroupID != groupID {
		t.Fatalf("unexpected recurrence_group_id in response")
	}
}

func TestTaskHandlerCreate_BadJSON(t *testing.T) {
	t.Parallel()

	handler := NewTaskHandler(&fakeTaskUsecase{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(`{"title":`))
	recorder := httptest.NewRecorder()

	handler.Create(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestTaskHandlerCreate_RejectsMultipleJSONObjects(t *testing.T) {
	t.Parallel()

	handler := NewTaskHandler(&fakeTaskUsecase{})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/tasks",
		bytes.NewBufferString(`{"title":"One","scheduled_at":"2026-04-17T09:00:00Z"}{"title":"Two"}`),
	)
	recorder := httptest.NewRecorder()

	handler.Create(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
