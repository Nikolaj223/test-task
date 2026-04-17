package task

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const (
	dateLayout             = "2006-01-02"
	maxGeneratedTasksCount = 366
)

func normalizeScheduledAt(scheduledAt time.Time) (time.Time, error) {
	if scheduledAt.IsZero() {
		return time.Time{}, fmt.Errorf("%w: scheduled_at is required", ErrInvalidInput)
	}

	return scheduledAt.UTC(), nil
}

func normalizeRecurrence(recurrence *taskdomain.Recurrence) (*taskdomain.Recurrence, error) {
	if recurrence == nil {
		return nil, nil
	}

	normalized := *recurrence
	if !normalized.Type.Valid() {
		return nil, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch normalized.Type {
	case taskdomain.RecurrenceTypeDaily:
		if normalized.EveryNDays == nil || *normalized.EveryNDays <= 0 {
			return nil, fmt.Errorf("%w: every_n_days must be positive", ErrInvalidInput)
		}
		if normalized.RepeatUntil == nil {
			return nil, fmt.Errorf("%w: repeat_until is required for daily recurrence", ErrInvalidInput)
		}
		normalized.DaysOfMonth = nil
		normalized.SpecificDates = nil
		normalized.DayParity = ""
	case taskdomain.RecurrenceTypeMonthly:
		if len(normalized.DaysOfMonth) == 0 {
			return nil, fmt.Errorf("%w: days_of_month is required for monthly recurrence", ErrInvalidInput)
		}
		if normalized.RepeatUntil == nil {
			return nil, fmt.Errorf("%w: repeat_until is required for monthly recurrence", ErrInvalidInput)
		}

		days := make([]int, 0, len(normalized.DaysOfMonth))
		seen := make(map[int]struct{}, len(normalized.DaysOfMonth))
		for _, day := range normalized.DaysOfMonth {
			if day < 1 || day > 30 {
				return nil, fmt.Errorf("%w: monthly day must be between 1 and 30", ErrInvalidInput)
			}
			if _, ok := seen[day]; ok {
				continue
			}
			seen[day] = struct{}{}
			days = append(days, day)
		}
		slices.Sort(days)
		normalized.DaysOfMonth = days
		normalized.EveryNDays = nil
		normalized.SpecificDates = nil
		normalized.DayParity = ""
	case taskdomain.RecurrenceTypeSpecificDates:
		if len(normalized.SpecificDates) == 0 {
			return nil, fmt.Errorf("%w: specific_dates is required for specific_dates recurrence", ErrInvalidInput)
		}
		dates := make([]string, 0, len(normalized.SpecificDates))
		seen := make(map[string]struct{}, len(normalized.SpecificDates))
		for _, raw := range normalized.SpecificDates {
			dateValue, err := parseDate(strings.TrimSpace(raw))
			if err != nil {
				return nil, fmt.Errorf("%w: invalid specific date %q", ErrInvalidInput, raw)
			}
			key := dateValue.Format(dateLayout)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			dates = append(dates, key)
		}
		slices.Sort(dates)
		normalized.SpecificDates = dates
		normalized.EveryNDays = nil
		normalized.DaysOfMonth = nil
		normalized.DayParity = ""
		normalized.RepeatUntil = nil
	case taskdomain.RecurrenceTypeDayParity:
		if !normalized.DayParity.Valid() {
			return nil, fmt.Errorf("%w: invalid day_parity", ErrInvalidInput)
		}
		if normalized.RepeatUntil == nil {
			return nil, fmt.Errorf("%w: repeat_until is required for day_parity recurrence", ErrInvalidInput)
		}
		normalized.EveryNDays = nil
		normalized.DaysOfMonth = nil
		normalized.SpecificDates = nil
	}

	if normalized.RepeatUntil != nil {
		repeatUntil, err := parseDate(strings.TrimSpace(*normalized.RepeatUntil))
		if err != nil {
			return nil, fmt.Errorf("%w: invalid repeat_until", ErrInvalidInput)
		}
		formatted := repeatUntil.Format(dateLayout)
		normalized.RepeatUntil = &formatted
	}

	return &normalized, nil
}

func buildOccurrences(scheduledAt time.Time, recurrence *taskdomain.Recurrence) ([]time.Time, error) {
	if recurrence == nil {
		return []time.Time{scheduledAt}, nil
	}

	startDate := dateOnly(scheduledAt)
	occurrences := make([]time.Time, 0, 16)

	switch recurrence.Type {
	case taskdomain.RecurrenceTypeDaily:
		repeatUntil := mustParseDate(*recurrence.RepeatUntil)
		current := scheduledAt
		for !dateOnly(current).After(repeatUntil) {
			occurrences = append(occurrences, current)
			current = current.AddDate(0, 0, *recurrence.EveryNDays)
		}
	case taskdomain.RecurrenceTypeMonthly:
		repeatUntil := mustParseDate(*recurrence.RepeatUntil)
		year, month, _ := scheduledAt.Date()
		for cursor := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC); !cursor.After(repeatUntil); cursor = cursor.AddDate(0, 1, 0) {
			for _, day := range recurrence.DaysOfMonth {
				candidate := time.Date(
					cursor.Year(),
					cursor.Month(),
					day,
					scheduledAt.Hour(),
					scheduledAt.Minute(),
					scheduledAt.Second(),
					scheduledAt.Nanosecond(),
					time.UTC,
				)
				if candidate.Month() != cursor.Month() || candidate.Day() != day {
					continue
				}
				if candidate.Before(scheduledAt) || dateOnly(candidate).After(repeatUntil) {
					continue
				}
				occurrences = append(occurrences, candidate)
			}
		}
	case taskdomain.RecurrenceTypeSpecificDates:
		for _, rawDate := range recurrence.SpecificDates {
			dateValue := mustParseDate(rawDate)
			if dateValue.Before(startDate) {
				continue
			}
			occurrences = append(occurrences, withTime(dateValue, scheduledAt))
		}
	case taskdomain.RecurrenceTypeDayParity:
		repeatUntil := mustParseDate(*recurrence.RepeatUntil)
		for currentDate := startDate; !currentDate.After(repeatUntil); currentDate = currentDate.AddDate(0, 0, 1) {
			isEvenDay := currentDate.Day()%2 == 0
			if recurrence.DayParity == taskdomain.DayParityEven && !isEvenDay {
				continue
			}
			if recurrence.DayParity == taskdomain.DayParityOdd && isEvenDay {
				continue
			}
			occurrences = append(occurrences, withTime(currentDate, scheduledAt))
		}
	default:
		return nil, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}

	slices.SortFunc(occurrences, func(a, b time.Time) int {
		return a.Compare(b)
	})

	if len(occurrences) == 0 {
		return nil, fmt.Errorf("%w: recurrence does not produce any tasks", ErrInvalidInput)
	}
	if len(occurrences) > maxGeneratedTasksCount {
		return nil, fmt.Errorf("%w: recurrence produces too many tasks (max %d)", ErrInvalidInput, maxGeneratedTasksCount)
	}

	return occurrences, nil
}

func newRecurrenceGroupID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw[:]), nil
}

func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, err
	}

	return parsed.UTC(), nil
}

func mustParseDate(value string) time.Time {
	parsed, err := parseDate(value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func withTime(dateValue, template time.Time) time.Time {
	return time.Date(
		dateValue.Year(),
		dateValue.Month(),
		dateValue.Day(),
		template.Hour(),
		template.Minute(),
		template.Second(),
		template.Nanosecond(),
		time.UTC,
	)
}
