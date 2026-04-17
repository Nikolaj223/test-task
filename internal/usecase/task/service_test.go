package task

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type fakeRepository struct {
	created []*taskdomain.Task
}

func (f *fakeRepository) CreateMany(_ context.Context, tasks []*taskdomain.Task) ([]taskdomain.Task, error) {
	f.created = tasks

	result := make([]taskdomain.Task, 0, len(tasks))
	for i, current := range tasks {
		cloned := *current
		cloned.ID = int64(i + 1)
		result = append(result, cloned)
	}

	return result, nil
}

func (f *fakeRepository) GetByID(_ context.Context, _ int64) (*taskdomain.Task, error) {
	return nil, nil
}

func (f *fakeRepository) Update(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (f *fakeRepository) Delete(_ context.Context, _ int64) error {
	return nil
}

func (f *fakeRepository) List(_ context.Context) ([]taskdomain.Task, error) {
	return nil, nil
}

func TestCreateDailyRecurrence(t *testing.T) {
	t.Parallel()

	repo := &fakeRepository{}
	service := NewService(repo)
	service.now = func() time.Time { return time.Date(2026, 4, 17, 8, 0, 0, 0, time.UTC) }

	everyTwoDays := 2
	repeatUntil := "2026-04-15"

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "Call patients",
		Description: "Daily follow-up",
		ScheduledAt: time.Date(2026, 4, 11, 9, 30, 0, 0, time.UTC),
		Recurrence: &taskdomain.Recurrence{
			Type:        taskdomain.RecurrenceTypeDaily,
			EveryNDays:  &everyTwoDays,
			RepeatUntil: &repeatUntil,
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if len(created) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(created))
	}

	expectedDates := []time.Time{
		time.Date(2026, 4, 11, 9, 30, 0, 0, time.UTC),
		time.Date(2026, 4, 13, 9, 30, 0, 0, time.UTC),
		time.Date(2026, 4, 15, 9, 30, 0, 0, time.UTC),
	}

	if created[0].RecurrenceGroupID == nil || *created[0].RecurrenceGroupID == "" {
		t.Fatalf("expected recurrence group id to be set")
	}

	for i := range created {
		if !created[i].ScheduledAt.Equal(expectedDates[i]) {
			t.Fatalf("task %d scheduled_at = %s, want %s", i, created[i].ScheduledAt, expectedDates[i])
		}
		if created[i].RecurrenceGroupID == nil || *created[i].RecurrenceGroupID != *created[0].RecurrenceGroupID {
			t.Fatalf("task %d has unexpected recurrence group id", i)
		}
	}
}

func TestCreateMonthlyRecurrence(t *testing.T) {
	t.Parallel()

	repo := &fakeRepository{}
	service := NewService(repo)

	repeatUntil := "2026-06-20"

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "Inventory",
		ScheduledAt: time.Date(2026, 4, 10, 7, 45, 0, 0, time.UTC),
		Recurrence: &taskdomain.Recurrence{
			Type:        taskdomain.RecurrenceTypeMonthly,
			DaysOfMonth: []int{15, 1, 15},
			RepeatUntil: &repeatUntil,
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	expectedDates := []time.Time{
		time.Date(2026, 4, 15, 7, 45, 0, 0, time.UTC),
		time.Date(2026, 5, 1, 7, 45, 0, 0, time.UTC),
		time.Date(2026, 5, 15, 7, 45, 0, 0, time.UTC),
		time.Date(2026, 6, 1, 7, 45, 0, 0, time.UTC),
		time.Date(2026, 6, 15, 7, 45, 0, 0, time.UTC),
	}

	if len(created) != len(expectedDates) {
		t.Fatalf("expected %d tasks, got %d", len(expectedDates), len(created))
	}

	for i := range created {
		if !created[i].ScheduledAt.Equal(expectedDates[i]) {
			t.Fatalf("task %d scheduled_at = %s, want %s", i, created[i].ScheduledAt, expectedDates[i])
		}
	}
}

func TestCreateSpecificDatesRecurrence(t *testing.T) {
	t.Parallel()

	repo := &fakeRepository{}
	service := NewService(repo)

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "Prepare reports",
		ScheduledAt: time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC),
		Recurrence: &taskdomain.Recurrence{
			Type:          taskdomain.RecurrenceTypeSpecificDates,
			SpecificDates: []string{"2026-04-12", "2026-04-10", "2026-04-12", "2026-04-15"},
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	expectedDates := []time.Time{
		time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 12, 12, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC),
	}

	if len(created) != len(expectedDates) {
		t.Fatalf("expected %d tasks, got %d", len(expectedDates), len(created))
	}

	for i := range created {
		if !created[i].ScheduledAt.Equal(expectedDates[i]) {
			t.Fatalf("task %d scheduled_at = %s, want %s", i, created[i].ScheduledAt, expectedDates[i])
		}
	}
}

func TestCreateOddDayRecurrence(t *testing.T) {
	t.Parallel()

	repo := &fakeRepository{}
	service := NewService(repo)

	repeatUntil := "2026-04-07"

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "Check ward",
		ScheduledAt: time.Date(2026, 4, 2, 6, 15, 0, 0, time.UTC),
		Recurrence: &taskdomain.Recurrence{
			Type:        taskdomain.RecurrenceTypeDayParity,
			DayParity:   taskdomain.DayParityOdd,
			RepeatUntil: &repeatUntil,
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	expectedDates := []time.Time{
		time.Date(2026, 4, 3, 6, 15, 0, 0, time.UTC),
		time.Date(2026, 4, 5, 6, 15, 0, 0, time.UTC),
		time.Date(2026, 4, 7, 6, 15, 0, 0, time.UTC),
	}

	if len(created) != len(expectedDates) {
		t.Fatalf("expected %d tasks, got %d", len(expectedDates), len(created))
	}

	for i := range created {
		if !created[i].ScheduledAt.Equal(expectedDates[i]) {
			t.Fatalf("task %d scheduled_at = %s, want %s", i, created[i].ScheduledAt, expectedDates[i])
		}
	}
}

func TestCreateDailyRecurrenceRequiresRepeatUntil(t *testing.T) {
	t.Parallel()

	repo := &fakeRepository{}
	service := NewService(repo)
	everyDay := 1

	_, err := service.Create(context.Background(), CreateInput{
		Title:       "Missing recurrence end",
		ScheduledAt: time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC),
		Recurrence: &taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceTypeDaily,
			EveryNDays: &everyDay,
		},
	})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}
