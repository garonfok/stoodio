package schedules

import (
	schedules "api/internal/modules/schedules/db"
	"api/internal/platform/database"
	"api/internal/platform/list"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	// Schedules
	CreateSchedule(ctx context.Context, input CreateScheduleInput) (id int64, err error)
	GetSchedule(ctx context.Context, id int64) (Schedule, error)
	ListSchedules(ctx context.Context) ([]Schedule, error)
	ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error)
	LockSchedule(ctx context.Context, id int64) error
	UpdateSchedule(ctx context.Context, input UpdateScheduleInput) error
	SetDefaultOnlineLink(ctx context.Context, scheduleId int64, link string) error
	SetDefaultAddress(ctx context.Context, scheduleId int64, address Address) error
	DeleteSchedule(ctx context.Context, id int64) error

	// Lessons
	CreateLesson(ctx context.Context, input CreateLessonInput) (id int64, err error)
	GetLesson(ctx context.Context, id int64) (Lesson, error)
	GetUpcomingLesson(ctx context.Context, after time.Time) (Lesson, error)
	GetUpcomingLessonByStudent(ctx context.Context, studentId uuid.UUID, after time.Time) (Lesson, error)
	ListLessonsBetween(ctx context.Context, startsAt time.Time, endsAt time.Time) ([]Lesson, error)
	ListLessonsByStudent(ctx context.Context, studentId uuid.UUID) ([]Lesson, error)
	ListLessonsBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, status LessonStatus) ([]Lesson, error)
	ListScheduledLessonsBefore(ctx context.Context, startsBefore time.Time) ([]Lesson, error)
	LockLesson(ctx context.Context, id int64) (LessonStatus, error)
	DeleteLesson(ctx context.Context, id int64) error
	UpdateLesson(ctx context.Context, input UpdateLessonInput) error
	UpdateLessonStatusBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error)
	UpdateLessonStatusByStudent(ctx context.Context, studentId uuid.UUID, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error)
	SetLessonOnlineLink(ctx context.Context, lessonId int64, link string) error
	SetLessonAddress(ctx context.Context, lessonId int64, address Address) error

	// Lessons created from a schedule
	CreateGeneratedLesson(ctx context.Context, input CreateGeneratedLessonInput) (id int64, created bool, err error)
	ListGeneratedLessons(ctx context.Context, scheduleId int64, firstDate time.Time) ([]GeneratedLesson, error)
	ListGeneratedSlots(ctx context.Context, firstDate time.Time) ([]GeneratedSlot, error)
	UpdateGeneratedLesson(ctx context.Context, lesson GeneratedLesson) error
}

type repository struct {
	querier schedules.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{querier: schedules.New(pool)}
}

func (r *repository) q(ctx context.Context) schedules.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return schedules.New(tx)
	}
	return r.querier
}

// ---------------------------------------------------------------------------
// Schedules
// ---------------------------------------------------------------------------

// CreateSchedule needs a duration. The service fills in the default
func (r *repository) CreateSchedule(ctx context.Context, input CreateScheduleInput) (int64, error) {
	id, err := r.q(ctx).CreateSchedule(ctx, schedules.CreateScheduleParams{
		StudentID:    input.StudentID,
		DayOfWeek:    schedules.SchedulesDayOfWeek(input.DayOfWeek),
		StartTime:    input.StartTime,
		Timezone:     input.Timezone,
		DurationMins: *input.DurationMins,
		LessonFormat: schedules.SchedulesLessonFormat(input.Format),
		StartsOn:     input.StartsOn,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to create schedule: %w", err)
	}
	return id, nil
}

func (r *repository) GetSchedule(ctx context.Context, id int64) (Schedule, error) {
	record, err := r.q(ctx).GetSchedule(ctx, id)
	if err != nil {
		return Schedule{}, database.MapNotFound(err, ErrScheduleNotFound, "failed to get schedule")
	}
	return toSchedule(record), nil
}

func (r *repository) ListSchedules(ctx context.Context) ([]Schedule, error) {
	records, err := r.q(ctx).ListSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}
	return list.Map(records, func(record schedules.ListSchedulesRow) Schedule {
		return toSchedule(schedules.GetScheduleRow(record))
	}), nil
}

func (r *repository) ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error) {
	records, err := r.q(ctx).ListSchedulesByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}
	return list.Map(records, func(record schedules.ListSchedulesByStudentRow) Schedule {
		return toSchedule(schedules.GetScheduleRow(record))
	}), nil
}

// LockSchedule makes other changes to the schedule wait until the transaction
// ends, so call it inside a unit of work
func (r *repository) LockSchedule(ctx context.Context, id int64) error {
	_, err := r.q(ctx).LockSchedule(ctx, id)
	return database.MapNotFound(err, ErrScheduleNotFound, "failed to lock schedule")
}

// UpdateSchedule does nothing if the schedule doesn't exist, so lock it first
func (r *repository) UpdateSchedule(ctx context.Context, input UpdateScheduleInput) error {
	err := r.q(ctx).UpdateSchedule(ctx, schedules.UpdateScheduleParams{
		ID:           input.ID,
		DayOfWeek:    (*schedules.SchedulesDayOfWeek)(input.DayOfWeek.Value),
		StartTime:    input.StartTime.Value,
		Timezone:     input.Timezone.Value,
		DurationMins: input.DurationMins.Value,
		LessonFormat: (*schedules.SchedulesLessonFormat)(input.Format.Value),
		StopsOn:      input.StopsOn.Value,
	})
	if err != nil {
		return fmt.Errorf("failed to update schedule: %w", err)
	}
	return nil
}

func (r *repository) SetDefaultOnlineLink(ctx context.Context, scheduleId int64, link string) error {
	err := r.q(ctx).SetDefaultOnlineLink(ctx, schedules.SetDefaultOnlineLinkParams{
		ScheduleID: scheduleId,
		Link:       link,
	})
	return database.MapWriteError(err, ErrScheduleNotFound, nil, "failed to set default online link")
}

func (r *repository) SetDefaultAddress(ctx context.Context, scheduleId int64, address Address) error {
	err := r.q(ctx).SetDefaultAddress(ctx, schedules.SetDefaultAddressParams{
		ScheduleID:         scheduleId,
		AddressName:        address.Name,
		Line1:              address.Line1,
		Line2:              address.Line2,
		Locality:           address.Locality,
		AdministrativeArea: address.AdministrativeArea,
		PostalCode:         address.PostalCode,
	})
	return database.MapWriteError(err, ErrScheduleNotFound, nil, "failed to set default address")
}

func (r *repository) DeleteSchedule(ctx context.Context, id int64) error {
	_, err := r.q(ctx).DeleteSchedule(ctx, id)
	return database.MapNotFound(err, ErrScheduleNotFound, "failed to delete schedule")
}

// ---------------------------------------------------------------------------
// Lessons
// ---------------------------------------------------------------------------

// CreateLesson needs a duration. The service fills in the default
func (r *repository) CreateLesson(ctx context.Context, input CreateLessonInput) (int64, error) {
	id, err := r.q(ctx).CreateLesson(ctx, schedules.CreateLessonParams{
		ScheduleID:    input.ScheduleID,
		StudentID:     input.StudentID,
		ScheduledDate: input.ScheduledDate,
		Timezone:      input.Timezone,
		DurationMins:  *input.DurationMins,
		Notes:         input.Notes,
		LessonFormat:  schedules.SchedulesLessonFormat(input.Format),
	})
	return id, database.MapWriteError(err, ErrScheduleNotFound, nil, "failed to create lesson")
}

func (r *repository) GetLesson(ctx context.Context, id int64) (Lesson, error) {
	record, err := r.q(ctx).GetLesson(ctx, id)
	if err != nil {
		return Lesson{}, database.MapNotFound(err, ErrLessonNotFound, "failed to get lesson")
	}
	return toLesson(record), nil
}

func (r *repository) GetUpcomingLesson(ctx context.Context, startsAfter time.Time) (Lesson, error) {
	record, err := r.q(ctx).GetUpcomingLesson(ctx, startsAfter)
	if err != nil {
		return Lesson{}, database.MapNotFound(err, ErrNoUpcomingLesson, "failed to get upcoming lesson")
	}
	return toLesson(record), nil
}

func (r *repository) GetUpcomingLessonByStudent(ctx context.Context, studentId uuid.UUID, startsAfter time.Time) (Lesson, error) {
	record, err := r.q(ctx).GetUpcomingLessonByStudent(ctx, schedules.GetUpcomingLessonByStudentParams{
		StudentID:   studentId,
		StartsAfter: startsAfter,
	})
	if err != nil {
		return Lesson{}, database.MapNotFound(err, ErrNoUpcomingLesson, "failed to get student's upcoming lesson")
	}
	return toLesson(record), nil
}

func (r *repository) ListLessonsBetween(ctx context.Context, startsAt time.Time, endsAt time.Time) ([]Lesson, error) {
	records, err := r.q(ctx).ListLessonsBetween(ctx, schedules.ListLessonsBetweenParams{
		StartsAt: startsAt,
		EndsAt:   endsAt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list lessons: %w", err)
	}
	return list.Map(records, toLesson), nil
}

func (r *repository) ListLessonsByStudent(ctx context.Context, studentId uuid.UUID) ([]Lesson, error) {
	records, err := r.q(ctx).ListLessonsByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list student's lessons: %w", err)
	}
	return list.Map(records, toLesson), nil
}

func (r *repository) ListLessonsBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, status LessonStatus) ([]Lesson, error) {
	records, err := r.q(ctx).ListLessonsBySchedule(ctx, schedules.ListLessonsByScheduleParams{
		ScheduleID:   scheduleId,
		StartsFrom:   startsFrom,
		LessonStatus: schedules.SchedulesLessonStatus(status),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list schedule's lessons: %w", err)
	}
	return list.Map(records, toLesson), nil
}

// ListScheduledLessonsBefore includes lessons that are still going on
func (r *repository) ListScheduledLessonsBefore(ctx context.Context, startsBefore time.Time) ([]Lesson, error) {
	records, err := r.q(ctx).ListScheduledLessonsBefore(ctx, startsBefore)
	if err != nil {
		return nil, fmt.Errorf("failed to list scheduled lessons: %w", err)
	}
	return list.Map(records, toLesson), nil
}

// LockLesson makes other changes to the lesson wait until the transaction ends,
// so call it inside a unit of work
func (r *repository) LockLesson(ctx context.Context, id int64) (LessonStatus, error) {
	status, err := r.q(ctx).LockLesson(ctx, id)
	return LessonStatus(status), database.MapNotFound(err, ErrLessonNotFound, "failed to lock lesson")
}

// DeleteLesson keeps the lesson's row, but nothing else returns it anymore
func (r *repository) DeleteLesson(ctx context.Context, id int64) error {
	_, err := r.q(ctx).DeleteLesson(ctx, id)
	return database.MapNotFound(err, ErrLessonNotFound, "failed to delete lesson")
}

// UpdateLesson doesn't save the link or address; they have their own methods. It
// does nothing if the lesson doesn't exist, so lock it first
func (r *repository) UpdateLesson(ctx context.Context, input UpdateLessonInput) error {
	err := r.q(ctx).UpdateLesson(ctx, schedules.UpdateLessonParams{
		ID:            input.ID,
		ScheduledDate: input.ScheduledDate.Value,
		DurationMins:  input.DurationMins.Value,
		Status:        (*schedules.SchedulesLessonStatus)(input.Status.Value),
		LessonFormat:  (*schedules.SchedulesLessonFormat)(input.Format.Value),
		UpdateNotes:   input.Notes.IsSet,
		Notes:         input.Notes.Value,
	})
	if err != nil {
		return fmt.Errorf("failed to update lesson: %w", err)
	}
	return nil
}

// UpdateLessonStatusBySchedule returns how many lessons changed
func (r *repository) UpdateLessonStatusBySchedule(ctx context.Context, scheduleId int64, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error) {
	rows, err := r.q(ctx).UpdateLessonStatusBySchedule(ctx, schedules.UpdateLessonStatusByScheduleParams{
		ScheduleID: scheduleId,
		StartsFrom: startsFrom,
		FromStatus: schedules.SchedulesLessonStatus(from),
		ToStatus:   schedules.SchedulesLessonStatus(to),
	})
	if err != nil {
		return 0, fmt.Errorf("failed to update schedule's lesson statuses: %w", err)
	}
	return int(rows), nil
}

// UpdateLessonStatusByStudent returns how many lessons changed
func (r *repository) UpdateLessonStatusByStudent(ctx context.Context, studentId uuid.UUID, startsFrom time.Time, from LessonStatus, to LessonStatus) (int, error) {
	rows, err := r.q(ctx).UpdateLessonStatusByStudent(ctx, schedules.UpdateLessonStatusByStudentParams{
		StudentID:  studentId,
		StartsFrom: startsFrom,
		FromStatus: schedules.SchedulesLessonStatus(from),
		ToStatus:   schedules.SchedulesLessonStatus(to),
	})
	if err != nil {
		return 0, fmt.Errorf("failed to update student's lesson statuses: %w", err)
	}
	return int(rows), nil
}

func (r *repository) SetLessonOnlineLink(ctx context.Context, lessonId int64, link string) error {
	err := r.q(ctx).SetLessonOnlineLink(ctx, schedules.SetLessonOnlineLinkParams{
		LessonID: lessonId,
		Link:     link,
	})
	return database.MapWriteError(err, ErrLessonNotFound, nil, "failed to set lesson online link")
}

func (r *repository) SetLessonAddress(ctx context.Context, lessonId int64, address Address) error {
	err := r.q(ctx).SetLessonAddress(ctx, schedules.SetLessonAddressParams{
		LessonID:           lessonId,
		AddressName:        address.Name,
		Line1:              address.Line1,
		Line2:              address.Line2,
		Locality:           address.Locality,
		AdministrativeArea: address.AdministrativeArea,
		PostalCode:         address.PostalCode,
	})
	return database.MapWriteError(err, ErrLessonNotFound, nil, "failed to set lesson address")
}

// ---------------------------------------------------------------------------
// Lessons created from a schedule
// ---------------------------------------------------------------------------

// CreateGeneratedLesson returns created = false if the schedule already has a
// lesson for that date
func (r *repository) CreateGeneratedLesson(ctx context.Context, input CreateGeneratedLessonInput) (int64, bool, error) {
	id, err := r.q(ctx).CreateGeneratedLesson(ctx, schedules.CreateGeneratedLessonParams{
		ScheduleID:     input.ScheduleID,
		StudentID:      input.StudentID,
		ScheduledDate:  input.ScheduledDate,
		Timezone:       input.Timezone,
		DurationMins:   input.DurationMins,
		OccurrenceDate: input.OccurrenceDate,
		LessonFormat:   schedules.SchedulesLessonFormat(input.Format),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, database.MapWriteError(err, ErrScheduleNotFound, nil, "failed to create generated lesson")
	}
	return id, true, nil
}

// ListGeneratedLessons includes deleted lessons. It also locks the lessons, so
// call it inside a unit of work
func (r *repository) ListGeneratedLessons(ctx context.Context, scheduleId int64, firstDate time.Time) ([]GeneratedLesson, error) {
	records, err := r.q(ctx).ListGeneratedLessons(ctx, schedules.ListGeneratedLessonsParams{
		ScheduleID: scheduleId,
		FirstDate:  firstDate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list generated lessons: %w", err)
	}
	return list.Map(records, toGeneratedLesson), nil
}

// ListGeneratedSlots lists every schedule's dates that already have a lesson,
// whatever its status and even if it was deleted
func (r *repository) ListGeneratedSlots(ctx context.Context, firstDate time.Time) ([]GeneratedSlot, error) {
	records, err := r.q(ctx).ListGeneratedSlots(ctx, firstDate)
	if err != nil {
		return nil, fmt.Errorf("failed to list generated slots: %w", err)
	}
	return list.Map(records, func(record schedules.ListGeneratedSlotsRow) GeneratedSlot {
		return GeneratedSlot(record)
	}), nil
}

func (r *repository) UpdateGeneratedLesson(ctx context.Context, lesson GeneratedLesson) error {
	err := r.q(ctx).UpdateGeneratedLesson(ctx, schedules.UpdateGeneratedLessonParams{
		ID:             lesson.ID,
		OccurrenceDate: lesson.OccurrenceDate,
		ScheduledDate:  lesson.ScheduledDate,
		Timezone:       lesson.Timezone,
		DurationMins:   lesson.DurationMins,
		LessonFormat:   schedules.SchedulesLessonFormat(lesson.Format),
	})
	if err != nil {
		return fmt.Errorf("failed to update generated lesson: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Mapping helpers
// ---------------------------------------------------------------------------

func toSchedule(record schedules.GetScheduleRow) Schedule {
	return Schedule{
		ID:                record.ID,
		StudentID:         record.StudentID,
		DayOfWeek:         DayOfWeek(record.DayOfWeek),
		StartTime:         record.StartTime,
		Timezone:          record.Timezone,
		DurationMins:      record.DurationMins,
		Format:            LessonFormat(record.LessonFormat),
		StartsOn:          record.StartsOn,
		StopsOn:           record.StopsOn,
		DefaultOnlineLink: record.DefaultOnlineLink,
		DefaultAddress: toAddress(
			record.AddressName, record.AddressLine1, record.AddressLine2,
			record.AddressLocality, record.AddressAdminArea, record.AddressPostalCode,
		),
	}
}

func toLesson(record schedules.SchedulesLessonDetail) Lesson {
	return Lesson{
		ID:             record.ID,
		ScheduleID:     record.ScheduleID,
		StudentID:      record.StudentID,
		ScheduledDate:  record.ScheduledDate,
		OccurrenceDate: record.OccurrenceDate,
		Timezone:       record.Timezone,
		DurationMins:   record.DurationMins,
		Status:         LessonStatus(record.Status),
		Notes:          record.Notes,
		Format:         LessonFormat(record.LessonFormat),
		OnlineLink:     record.OnlineLink,
		Address: toAddress(
			record.AddressName, record.AddressLine1, record.AddressLine2,
			record.AddressLocality, record.AddressAdminArea, record.AddressPostalCode,
		),
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}
}

func toGeneratedLesson(record schedules.SchedulesLessonOccurrence) GeneratedLesson {
	return GeneratedLesson{
		ID:             record.ID,
		Status:         LessonStatus(record.Status),
		Format:         LessonFormat(record.LessonFormat),
		ScheduledDate:  record.ScheduledDate,
		Timezone:       record.Timezone,
		DurationMins:   record.DurationMins,
		OccurrenceDate: *record.OccurrenceDate, // never nil: the query compares it to a date
	}
}

// toAddress returns nil if there's no address. An address always has a line 1,
// a locality and an admin area, so if one is nil they all are
func toAddress(name, line1, line2, locality, adminArea, postalCode *string) *Address {
	if line1 == nil {
		return nil
	}
	return &Address{
		Name:               name,
		Line1:              *line1,
		Line2:              line2,
		Locality:           *locality,
		AdministrativeArea: *adminArea,
		PostalCode:         postalCode,
	}
}
