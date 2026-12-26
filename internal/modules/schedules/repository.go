package schedules

import (
	schedules "api/internal/modules/schedules/db"
	"api/internal/platform/database"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateSchedule(ctx context.Context, input CreateScheduleInput) (Schedule, error)
	CreateDefaultOnlineMeetingLink(ctx context.Context, scheduleId int64, link string) (string, error)
	CreateDefaultAddress(ctx context.Context, scheduleId int64, address Address) (Address, error)
	GetSchedule(ctx context.Context, id int64) (Schedule, error)
	ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error)
	LockSchedule(ctx context.Context, id int64) error
	UpdateSchedule(ctx context.Context, input UpdateScheduleInput) (Schedule, error)
	UpdateDefaultOnlineMeetingLink(ctx context.Context, scheduleId int64, link string) (string, error)
	UpdateDefaultAddress(ctx context.Context, input UpdateAddressInput) (Address, error)
	DeleteSchedule(ctx context.Context, id int64) error
	CreateLesson(ctx context.Context, input CreateLessonInput) (Lesson, error)
	CreateGeneratedLesson(ctx context.Context, input CreateGeneratedLessonInput) (lesson Lesson, created bool, err error)
	CreateLessonOnlineMeetingLink(ctx context.Context, lessonId int64, link string) (string, error)
	CreateLessonAddress(ctx context.Context, lessonId int64, address Address) (Address, error)
	GetLesson(ctx context.Context, id int64) (Lesson, error)
	GetLessonForUpdate(ctx context.Context, id int64) (Lesson, error)
	GetUpcomingLesson(ctx context.Context, after time.Time) (Lesson, error)
	GetUpcomingLessonByStudent(ctx context.Context, studentId uuid.UUID, after time.Time) (Lesson, error)
	ListLessonsBetween(ctx context.Context, startsAt time.Time, endsAt time.Time) ([]Lesson, error)
	ListLessonsByStudent(ctx context.Context, studentId uuid.UUID) ([]Lesson, error)
	UpdateLesson(ctx context.Context, input UpdateLessonInput) (Lesson, error)
	ListLessonsBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, status LessonStatus) ([]Lesson, error)
	ListGeneratedLessons(ctx context.Context, scheduleId int64, firstDate time.Time) ([]GeneratedLesson, error)
	UpdateGeneratedLesson(ctx context.Context, lesson GeneratedLesson) error
	UpdateLessonStatusBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error)
	UpdateLessonStatusByStudent(ctx context.Context, studentId uuid.UUID, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error)
	UpdateLessonOnlineMeetingLink(ctx context.Context, lessonId int64, link string) (string, error)
	UpdateLessonAddress(ctx context.Context, input UpdateAddressInput) (Address, error)
	DeleteLesson(ctx context.Context, id int64) error
}

type repository struct {
	db      *pgxpool.Pool
	querier schedules.Querier
}

func (r *repository) q(ctx context.Context) schedules.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return schedules.New(tx)
	}
	return r.querier
}

func (r *repository) CreateSchedule(ctx context.Context, input CreateScheduleInput) (Schedule, error) {
	dayOfWeek, err := toDBDayOfWeek(input.DayOfWeek)
	if err != nil {
		return Schedule{}, err
	}
	format, err := toDBLessonFormat(input.Format)
	if err != nil {
		return Schedule{}, err
	}

	params := schedules.CreateScheduleParams{
		StudentID:    input.StudentID,
		DayOfWeek:    dayOfWeek,
		StartTime:    input.StartTime,
		Timezone:     input.Timezone,
		DurationMins: input.DurationMins,
		LessonFormat: format,
	}

	record, err := r.q(ctx).CreateSchedule(ctx, params)
	if err != nil {
		return Schedule{}, fmt.Errorf("failed to create schedule: %w", err)
	}
	return toSchedule(record), nil
}

func (r *repository) CreateDefaultOnlineMeetingLink(ctx context.Context, scheduleId int64, link string) (string, error) {
	params := schedules.CreateDefaultOnlineMeetingLinkParams{
		ScheduleID: scheduleId,
		Link:       link,
	}

	record, err := r.q(ctx).CreateDefaultOnlineMeetingLink(ctx, params)
	if err != nil {
		return "", mapWriteError(err, ErrScheduleNotFound, ErrOnlineLinkExists, "failed to create default online link")
	}
	return record.Link, nil
}

func (r *repository) CreateDefaultAddress(ctx context.Context, scheduleId int64, address Address) (Address, error) {
	params := schedules.CreateDefaultAddressParams{
		ScheduleID:         scheduleId,
		AddressName:        address.Name,
		Line1:              address.Line1,
		Line2:              address.Line2,
		Locality:           address.Locality,
		AdministrativeArea: address.AdministrativeArea,
		PostalCode:         address.PostalCode,
	}

	record, err := r.q(ctx).CreateDefaultAddress(ctx, params)
	if err != nil {
		return Address{}, mapWriteError(err, ErrScheduleNotFound, ErrAddressExists, "failed to create default address")
	}
	return Address{
		Name:               record.AddressName,
		Line1:              record.Line1,
		Line2:              record.Line2,
		Locality:           record.Locality,
		AdministrativeArea: record.AdministrativeArea,
		PostalCode:         record.PostalCode,
	}, nil
}

func (r *repository) GetSchedule(ctx context.Context, id int64) (Schedule, error) {
	record, err := r.q(ctx).GetSchedule(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Schedule{}, ErrScheduleNotFound
		}
		return Schedule{}, fmt.Errorf("failed to get schedule: %w", err)
	}

	schedule := Schedule{
		ID:                record.ID,
		StudentID:         record.StudentID,
		DayOfWeek:         DayOfWeek(record.DayOfWeek),
		StartTime:         record.StartTime,
		Timezone:          record.Timezone,
		DurationMins:      record.DurationMins,
		Format:            LessonFormat(record.LessonFormat),
		DefaultOnlineLink: record.DefaultOnlineLink,
		DefaultAddress: toAddress(
			record.AddressName, record.AddressLine1, record.AddressLine2,
			record.AddressLocality, record.AddressAdminArea, record.AddressPostalCode,
		),
	}
	return schedule, nil
}

func (r *repository) ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error) {
	records, err := r.q(ctx).ListSchedulesByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}

	result := make([]Schedule, 0, len(records))
	for _, record := range records {
		result = append(result, Schedule{
			ID:                record.ID,
			StudentID:         record.StudentID,
			DayOfWeek:         DayOfWeek(record.DayOfWeek),
			StartTime:         record.StartTime,
			Timezone:          record.Timezone,
			DurationMins:      record.DurationMins,
			Format:            LessonFormat(record.LessonFormat),
			DefaultOnlineLink: record.DefaultOnlineLink,
			DefaultAddress: toAddress(
				record.AddressName, record.AddressLine1, record.AddressLine2,
				record.AddressLocality, record.AddressAdminArea, record.AddressPostalCode,
			),
		})
	}
	return result, nil
}

// UpdateSchedule returns the schedule without its default link and address;
// call GetSchedule afterwards if the caller needs them
func (r *repository) UpdateSchedule(ctx context.Context, input UpdateScheduleInput) (Schedule, error) {
	dayOfWeek, err := toDBDayOfWeek(input.DayOfWeek.ValueOr(DaySun))
	if err != nil {
		return Schedule{}, err
	}
	format, err := toDBLessonFormat(input.Format.ValueOr(FormatInPerson))
	if err != nil {
		return Schedule{}, err
	}

	params := schedules.UpdateScheduleParams{
		ID:                 input.ID,
		UpdateDayOfWeek:    input.DayOfWeek.IsPresent(),
		DayOfWeek:          dayOfWeek,
		UpdateStartTime:    input.StartTime.IsPresent(),
		StartTime:          input.StartTime.ValueOr(time.Time{}),
		UpdateTimezone:     input.Timezone.IsPresent(),
		Timezone:           input.Timezone.ValueOr(""),
		UpdateDurationMins: input.DurationMins.IsPresent(),
		DurationMins:       input.DurationMins.ValueOr(0),
		UpdateLessonFormat: input.Format.IsPresent(),
		LessonFormat:       format,
	}

	record, err := r.q(ctx).UpdateSchedule(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Schedule{}, ErrScheduleNotFound
		}
		return Schedule{}, fmt.Errorf("failed to update schedule: %w", err)
	}
	return toSchedule(record), nil
}

func (r *repository) UpdateDefaultOnlineMeetingLink(ctx context.Context, scheduleId int64, link string) (string, error) {
	params := schedules.UpdateDefaultOnlineMeetingLinkParams{
		ScheduleID: scheduleId,
		Link:       link,
	}

	record, err := r.q(ctx).UpdateDefaultOnlineMeetingLink(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrOnlineLinkNotFound
		}
		return "", fmt.Errorf("failed to update default online link: %w", err)
	}
	return record.Link, nil
}

func (r *repository) UpdateDefaultAddress(ctx context.Context, input UpdateAddressInput) (Address, error) {
	params := schedules.UpdateDefaultAddressParams{
		ScheduleID:               input.OwnerID,
		UpdateAddressName:        input.Name.IsSet,
		AddressName:              input.Name.Value,
		UpdateLine1:              input.Line1.IsPresent(),
		Line1:                    input.Line1.ValueOr(""),
		UpdateLine2:              input.Line2.IsSet,
		Line2:                    input.Line2.Value,
		UpdateLocality:           input.Locality.IsPresent(),
		Locality:                 input.Locality.ValueOr(""),
		UpdateAdministrativeArea: input.AdministrativeArea.IsPresent(),
		AdministrativeArea:       input.AdministrativeArea.ValueOr(""),
		UpdatePostalCode:         input.PostalCode.IsSet,
		PostalCode:               input.PostalCode.Value,
	}

	record, err := r.q(ctx).UpdateDefaultAddress(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Address{}, ErrAddressNotFound
		}
		return Address{}, fmt.Errorf("failed to update default address: %w", err)
	}
	return Address{
		Name:               record.AddressName,
		Line1:              record.Line1,
		Line2:              record.Line2,
		Locality:           record.Locality,
		AdministrativeArea: record.AdministrativeArea,
		PostalCode:         record.PostalCode,
	}, nil
}

func (r *repository) DeleteSchedule(ctx context.Context, id int64) error {
	rows, err := r.q(ctx).DeleteSchedule(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete schedule: %w", err)
	}
	if rows == 0 {
		return ErrScheduleNotFound
	}
	return nil
}

func (r *repository) CreateLesson(ctx context.Context, input CreateLessonInput) (Lesson, error) {
	format, err := toDBLessonFormat(input.Format)
	if err != nil {
		return Lesson{}, err
	}
	var status *schedules.SchedulesLessonStatus
	if input.Status != nil {
		s, err := toDBLessonStatus(*input.Status)
		if err != nil {
			return Lesson{}, err
		}
		status = &s
	}

	params := schedules.CreateLessonParams{
		ScheduleID:    input.ScheduleID,
		StudentID:     input.StudentID,
		ScheduledDate: input.ScheduledDate,
		Timezone:      input.Timezone,
		DurationMins:  input.DurationMins,
		Status:        status,
		Notes:         input.Notes,
		LessonFormat:  format,
	}

	record, err := r.q(ctx).CreateLesson(ctx, params)
	if err != nil {
		return Lesson{}, mapWriteError(err, ErrScheduleNotFound, nil, "failed to create lesson")
	}
	return toLesson(record), nil
}

// CreateGeneratedLesson returns created = false if the schedule already has a
// lesson for that date
func (r *repository) CreateGeneratedLesson(ctx context.Context, input CreateGeneratedLessonInput) (Lesson, bool, error) {
	format, err := toDBLessonFormat(input.Format)
	if err != nil {
		return Lesson{}, false, err
	}

	params := schedules.CreateGeneratedLessonParams{
		ScheduleID:     input.ScheduleID,
		StudentID:      input.StudentID,
		ScheduledDate:  input.ScheduledDate,
		Timezone:       input.Timezone,
		DurationMins:   input.DurationMins,
		OccurrenceDate: input.OccurrenceDate,
		LessonFormat:   format,
	}

	record, err := r.q(ctx).CreateGeneratedLesson(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, false, nil
		}
		return Lesson{}, false, mapWriteError(err, ErrScheduleNotFound, nil, "failed to create generated lesson")
	}
	return toLesson(record), true, nil
}

func (r *repository) CreateLessonOnlineMeetingLink(ctx context.Context, lessonId int64, link string) (string, error) {
	params := schedules.CreateLessonOnlineMeetingLinkParams{
		LessonID: lessonId,
		Link:     link,
	}

	record, err := r.q(ctx).CreateLessonOnlineMeetingLink(ctx, params)
	if err != nil {
		return "", mapWriteError(err, ErrLessonNotFound, ErrOnlineLinkExists, "failed to create lesson online link")
	}
	return record.Link, nil
}

func (r *repository) CreateLessonAddress(ctx context.Context, lessonId int64, address Address) (Address, error) {
	params := schedules.CreateLessonAddressParams{
		LessonID:           lessonId,
		AddressName:        address.Name,
		Line1:              address.Line1,
		Line2:              address.Line2,
		Locality:           address.Locality,
		AdministrativeArea: address.AdministrativeArea,
		PostalCode:         address.PostalCode,
	}

	record, err := r.q(ctx).CreateLessonAddress(ctx, params)
	if err != nil {
		return Address{}, mapWriteError(err, ErrLessonNotFound, ErrAddressExists, "failed to create lesson address")
	}
	return Address{
		Name:               record.AddressName,
		Line1:              record.Line1,
		Line2:              record.Line2,
		Locality:           record.Locality,
		AdministrativeArea: record.AdministrativeArea,
		PostalCode:         record.PostalCode,
	}, nil
}

func (r *repository) GetLesson(ctx context.Context, id int64) (Lesson, error) {
	record, err := r.q(ctx).GetLesson(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, ErrLessonNotFound
		}
		return Lesson{}, fmt.Errorf("failed to get lesson: %w", err)
	}
	return toLessonDetail(record), nil
}

// GetLessonForUpdate locks the lesson until the transaction ends, so call it
// inside a unit of work. It returns the lesson without its link and address
func (r *repository) GetLessonForUpdate(ctx context.Context, id int64) (Lesson, error) {
	record, err := r.q(ctx).GetLessonForUpdate(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, ErrLessonNotFound
		}
		return Lesson{}, fmt.Errorf("failed to get lesson for update: %w", err)
	}
	return toLesson(record), nil
}

func (r *repository) GetUpcomingLesson(ctx context.Context, startsAfter time.Time) (Lesson, error) {
	record, err := r.q(ctx).GetUpcomingLesson(ctx, startsAfter)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, ErrNoUpcomingLesson
		}
		return Lesson{}, fmt.Errorf("failed to get upcoming lesson: %w", err)
	}
	return toLessonDetail(record), nil
}

func (r *repository) GetUpcomingLessonByStudent(ctx context.Context, studentId uuid.UUID, startsAfter time.Time) (Lesson, error) {
	params := schedules.GetUpcomingLessonByStudentParams{
		StudentID:   studentId,
		StartsAfter: startsAfter,
	}

	record, err := r.q(ctx).GetUpcomingLessonByStudent(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, ErrNoUpcomingLesson
		}
		return Lesson{}, fmt.Errorf("failed to get student's upcoming lesson: %w", err)
	}
	return toLessonDetail(record), nil
}

func (r *repository) ListLessonsBetween(ctx context.Context, startsAt time.Time, endsAt time.Time) ([]Lesson, error) {
	params := schedules.ListLessonsBetweenParams{
		StartsAt: startsAt,
		EndsAt:   endsAt,
	}

	records, err := r.q(ctx).ListLessonsBetween(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to list lessons: %w", err)
	}

	result := make([]Lesson, 0, len(records))
	for _, record := range records {
		result = append(result, toLessonDetail(record))
	}
	return result, nil
}

func (r *repository) ListLessonsByStudent(ctx context.Context, studentId uuid.UUID) ([]Lesson, error) {
	records, err := r.q(ctx).ListLessonsByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list student's lessons: %w", err)
	}

	result := make([]Lesson, 0, len(records))
	for _, record := range records {
		result = append(result, toLessonDetail(record))
	}
	return result, nil
}

// UpdateLesson returns the lesson without its link and address
func (r *repository) UpdateLesson(ctx context.Context, input UpdateLessonInput) (Lesson, error) {
	status, err := toDBLessonStatus(input.Status.ValueOr(LSScheduled))
	if err != nil {
		return Lesson{}, err
	}
	format, err := toDBLessonFormat(input.Format.ValueOr(FormatInPerson))
	if err != nil {
		return Lesson{}, err
	}

	params := schedules.UpdateLessonParams{
		ID:                  input.ID,
		UpdateScheduleID:    input.ScheduleID.IsSet,
		ScheduleID:          input.ScheduleID.Value,
		UpdateScheduledDate: input.ScheduledDate.IsPresent(),
		ScheduledDate:       input.ScheduledDate.ValueOr(time.Time{}),
		UpdateDurationMins:  input.DurationMins.IsPresent(),
		DurationMins:        input.DurationMins.ValueOr(0),
		UpdateStatus:        input.Status.IsPresent(),
		Status:              status,
		UpdateNotes:         input.Notes.IsSet,
		Notes:               input.Notes.Value,
		UpdateLessonFormat:  input.Format.IsPresent(),
		LessonFormat:        format,
	}

	record, err := r.q(ctx).UpdateLesson(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, ErrLessonNotFound
		}
		return Lesson{}, mapWriteError(err, ErrScheduleNotFound, nil, "failed to update lesson")
	}
	return toLesson(record), nil
}

// LockSchedule makes other changes to the schedule wait until the transaction
// ends, so call it inside a unit of work
func (r *repository) LockSchedule(ctx context.Context, id int64) error {
	if _, err := r.q(ctx).LockSchedule(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrScheduleNotFound
		}
		return fmt.Errorf("failed to lock schedule: %w", err)
	}
	return nil
}

func (r *repository) ListLessonsBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, status LessonStatus) ([]Lesson, error) {
	lessonStatus, err := toDBLessonStatus(status)
	if err != nil {
		return nil, err
	}

	records, err := r.q(ctx).ListLessonsBySchedule(ctx, schedules.ListLessonsByScheduleParams{
		ScheduleID:   scheduleId,
		StartsFrom:   startsFrom,
		LessonStatus: lessonStatus,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list schedule's lessons: %w", err)
	}

	result := make([]Lesson, 0, len(records))
	for _, record := range records {
		result = append(result, toLessonDetail(record))
	}
	return result, nil
}

// ListGeneratedLessons also locks the lessons, so call it inside a unit of work
func (r *repository) ListGeneratedLessons(ctx context.Context, scheduleId int64, firstDate time.Time) ([]GeneratedLesson, error) {
	records, err := r.q(ctx).ListGeneratedLessons(ctx, schedules.ListGeneratedLessonsParams{
		ScheduleID: scheduleId,
		FirstDate:  firstDate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list generated lessons: %w", err)
	}

	result := make([]GeneratedLesson, 0, len(records))
	for _, record := range records {
		result = append(result, GeneratedLesson{
			ID:             record.ID,
			Status:         LessonStatus(record.Status),
			Format:         LessonFormat(record.LessonFormat),
			ScheduledDate:  record.ScheduledDate,
			Timezone:       record.Timezone,
			DurationMins:   record.DurationMins,
			OccurrenceDate: *record.OccurrenceDate, // never nil: the query compares it to a date
		})
	}
	return result, nil
}

func (r *repository) UpdateGeneratedLesson(ctx context.Context, lesson GeneratedLesson) error {
	format, err := toDBLessonFormat(lesson.Format)
	if err != nil {
		return err
	}

	err = r.q(ctx).UpdateGeneratedLesson(ctx, schedules.UpdateGeneratedLessonParams{
		ID:             lesson.ID,
		OccurrenceDate: lesson.OccurrenceDate,
		ScheduledDate:  lesson.ScheduledDate,
		Timezone:       lesson.Timezone,
		DurationMins:   lesson.DurationMins,
		LessonFormat:   format,
	})
	if err != nil {
		return fmt.Errorf("failed to update generated lesson: %w", err)
	}
	return nil
}

// UpdateLessonStatusBySchedule returns how many lessons changed
func (r *repository) UpdateLessonStatusBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error) {
	fromStatus, err := toDBLessonStatus(from)
	if err != nil {
		return 0, err
	}
	toStatus, err := toDBLessonStatus(to)
	if err != nil {
		return 0, err
	}

	rows, err := r.q(ctx).UpdateLessonStatusBySchedule(ctx, schedules.UpdateLessonStatusByScheduleParams{
		ScheduleID: scheduleId,
		StartsFrom: startsFrom,
		FromStatus: fromStatus,
		ToStatus:   toStatus,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to update schedule's lesson statuses: %w", err)
	}
	return int(rows), nil
}

// UpdateLessonStatusByStudent returns how many lessons changed
func (r *repository) UpdateLessonStatusByStudent(ctx context.Context, studentId uuid.UUID, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error) {
	fromStatus, err := toDBLessonStatus(from)
	if err != nil {
		return 0, err
	}
	toStatus, err := toDBLessonStatus(to)
	if err != nil {
		return 0, err
	}

	params := schedules.UpdateLessonStatusByStudentParams{
		StudentID:  studentId,
		StartsFrom: startsFrom,
		FromStatus: fromStatus,
		ToStatus:   toStatus,
	}

	rows, err := r.q(ctx).UpdateLessonStatusByStudent(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("failed to update student's lesson statuses: %w", err)
	}
	return int(rows), nil
}

func (r *repository) UpdateLessonOnlineMeetingLink(ctx context.Context, lessonId int64, link string) (string, error) {
	params := schedules.UpdateLessonOnlineMeetingLinkParams{
		LessonID: lessonId,
		Link:     link,
	}

	record, err := r.q(ctx).UpdateLessonOnlineMeetingLink(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrOnlineLinkNotFound
		}
		return "", fmt.Errorf("failed to update lesson online link: %w", err)
	}
	return record.Link, nil
}

func (r *repository) UpdateLessonAddress(ctx context.Context, input UpdateAddressInput) (Address, error) {
	params := schedules.UpdateLessonAddressParams{
		LessonID:                 input.OwnerID,
		UpdateAddressName:        input.Name.IsSet,
		AddressName:              input.Name.Value,
		UpdateLine1:              input.Line1.IsPresent(),
		Line1:                    input.Line1.ValueOr(""),
		UpdateLine2:              input.Line2.IsSet,
		Line2:                    input.Line2.Value,
		UpdateLocality:           input.Locality.IsPresent(),
		Locality:                 input.Locality.ValueOr(""),
		UpdateAdministrativeArea: input.AdministrativeArea.IsPresent(),
		AdministrativeArea:       input.AdministrativeArea.ValueOr(""),
		UpdatePostalCode:         input.PostalCode.IsSet,
		PostalCode:               input.PostalCode.Value,
	}

	record, err := r.q(ctx).UpdateLessonAddress(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Address{}, ErrAddressNotFound
		}
		return Address{}, fmt.Errorf("failed to update lesson address: %w", err)
	}
	return Address{
		Name:               record.AddressName,
		Line1:              record.Line1,
		Line2:              record.Line2,
		Locality:           record.Locality,
		AdministrativeArea: record.AdministrativeArea,
		PostalCode:         record.PostalCode,
	}, nil
}

func (r *repository) DeleteLesson(ctx context.Context, id int64) error {
	rows, err := r.q(ctx).DeleteLesson(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete lesson: %w", err)
	}
	if rows == 0 {
		return ErrLessonNotFound
	}
	return nil
}

func toSchedule(record schedules.SchedulesLessonSchedule) Schedule {
	return Schedule{
		ID:           record.ID,
		StudentID:    record.StudentID,
		DayOfWeek:    DayOfWeek(record.DayOfWeek),
		StartTime:    record.StartTime,
		Timezone:     record.Timezone,
		DurationMins: record.DurationMins,
		Format:       LessonFormat(record.LessonFormat),
	}
}

func toLesson(record schedules.SchedulesLessonOccurrence) Lesson {
	return Lesson{
		ID:            record.ID,
		ScheduleID:    record.ScheduleID,
		StudentID:     record.StudentID,
		ScheduledDate: record.ScheduledDate,
		Timezone:      record.Timezone,
		DurationMins:  record.DurationMins,
		Status:        LessonStatus(record.Status),
		Notes:         record.Notes,
		Format:        LessonFormat(record.LessonFormat),
		CreatedAt:     record.CreatedAt,
		UpdatedAt:     record.UpdatedAt,
	}
}

func toLessonDetail(record schedules.SchedulesLessonDetail) Lesson {
	return Lesson{
		ID:            record.ID,
		ScheduleID:    record.ScheduleID,
		StudentID:     record.StudentID,
		ScheduledDate: record.ScheduledDate,
		Timezone:      record.Timezone,
		DurationMins:  record.DurationMins,
		Status:        LessonStatus(record.Status),
		Notes:         record.Notes,
		Format:        LessonFormat(record.LessonFormat),
		OnlineLink:    record.OnlineLink,
		Address: toAddress(
			record.AddressName, record.AddressLine1, record.AddressLine2,
			record.AddressLocality, record.AddressAdminArea, record.AddressPostalCode,
		),
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}
}

// line_1 is NOT NULL in the address tables, so a nil line 1 means no address
func toAddress(name, line1, line2, locality, adminArea, postalCode *string) *Address {
	if line1 == nil {
		return nil
	}
	return &Address{
		Name:               name,
		Line1:              *line1,
		Line2:              line2,
		Locality:           deref(locality),
		AdministrativeArea: deref(adminArea),
		PostalCode:         postalCode,
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// mapWriteError turns constraint violations into domain errors:
// a missing parent row (foreign key, 23503) and a duplicate (unique or primary
// key, 23505). Pass nil for a case that can't happen
func mapWriteError(err error, missingParent error, duplicate error, msg string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == "23503" && missingParent != nil:
			return missingParent
		case pgErr.Code == "23505" && duplicate != nil:
			return duplicate
		}
	}
	return fmt.Errorf("%s: %w", msg, err)
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		db:      pool,
		querier: schedules.New(pool),
	}
}
