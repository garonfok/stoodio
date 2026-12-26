package schedules

import (
	"api/internal/platform/database"
	"api/internal/platform/optional"
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	// Schedules
	CreateSchedule(ctx context.Context, input CreateScheduleInput) (Schedule, error)
	GetSchedule(ctx context.Context, id int64) (Schedule, error)
	ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error)
	UpdateSchedule(ctx context.Context, input UpdateScheduleInput) (Schedule, error)
	SetDefaultOnlineLink(ctx context.Context, scheduleId int64, link string) error
	SetDefaultAddress(ctx context.Context, scheduleId int64, address Address) error
	DeleteSchedule(ctx context.Context, id int64) error

	// Creating and reading lessons
	CreateLesson(ctx context.Context, input CreateLessonInput) (Lesson, error)
	CreateLessonsForMonth(ctx context.Context, year int, month time.Month, studentId *uuid.UUID) ([]Lesson, error)
	GetLesson(ctx context.Context, id int64) (Lesson, error)
	GetUpcomingLesson(ctx context.Context) (Lesson, error)
	GetUpcomingLessonForStudent(ctx context.Context, studentId uuid.UUID) (Lesson, error)
	ListLessonsBetween(ctx context.Context, startsAt time.Time, endsAt time.Time) ([]Lesson, error)
	ListLessonsByStudent(ctx context.Context, studentId uuid.UUID) ([]Lesson, error)

	// Changing lessons
	RescheduleLesson(ctx context.Context, id int64, newDate time.Time) (Lesson, error)
	CompleteLesson(ctx context.Context, id int64) (Lesson, error)
	CancelLesson(ctx context.Context, id int64, cancelledBy CancelledBy) (Lesson, error)
	NoShowLesson(ctx context.Context, id int64) (Lesson, error)
	ReopenLesson(ctx context.Context, id int64) (Lesson, error)
	ChangeLessonFormat(ctx context.Context, id int64, format LessonFormat) (Lesson, error)
	ChangeLessonDuration(ctx context.Context, id int64, durationMins int32) (Lesson, error)
	SetLessonOnlineLink(ctx context.Context, lessonId int64, link string) error
	SetLessonAddress(ctx context.Context, lessonId int64, address Address) error
	UpdateLessonNotes(ctx context.Context, id int64, notes *string) (Lesson, error)
	CancelFutureLessons(ctx context.Context, studentId uuid.UUID, from time.Time, cancelledBy CancelledBy) (int, error)
}

// needed to enable interfacing with students module
type StudentLookup interface {
	StudentExists(ctx context.Context, id uuid.UUID) (bool, error)
	ListActiveStudentIDs(ctx context.Context) ([]uuid.UUID, error)
}

// LessonBilling is what this module needs from the payments module
type LessonBilling interface {
	HasBillingProfile(ctx context.Context, studentId uuid.UUID) (bool, error)
	ChargeLesson(ctx context.Context, lessonId int64, studentId uuid.UUID, lessonDate time.Time) error
	VoidLessonCharge(ctx context.Context, lessonId int64) error
}

type service struct {
	repo     Repository
	uow      database.UnitOfWork
	students StudentLookup
	billing  LessonBilling
}

func NewService(repo Repository, uow database.UnitOfWork, students StudentLookup, billing LessonBilling) Service {
	return &service{
		repo:     repo,
		uow:      uow,
		students: students,
		billing:  billing,
	}
}

func (s *service) CreateSchedule(ctx context.Context, input CreateScheduleInput) (Schedule, error) {
	if err := s.checkStudentExists(ctx, input.StudentID); err != nil {
		return Schedule{}, err
	}

	var schedule Schedule
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		schedule, err = s.repo.CreateSchedule(ctx, input)
		if err != nil {
			return err
		}

		if input.DefaultOnlineLink != nil {
			link, err := s.repo.CreateDefaultOnlineMeetingLink(ctx, schedule.ID, *input.DefaultOnlineLink)
			if err != nil {
				return err
			}
			schedule.DefaultOnlineLink = &link
		}

		if input.DefaultAddress != nil {
			address, err := s.repo.CreateDefaultAddress(ctx, schedule.ID, *input.DefaultAddress)
			if err != nil {
				return err
			}
			schedule.DefaultAddress = &address
		}

		return nil
	})
	if err != nil {
		return Schedule{}, err
	}
	return schedule, nil
}

func (s *service) GetSchedule(ctx context.Context, id int64) (Schedule, error) {
	return s.repo.GetSchedule(ctx, id)
}

func (s *service) ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error) {
	return s.repo.ListSchedulesByStudent(ctx, studentId)
}

// UpdateSchedule also moves the schedule's upcoming lessons to the new day,
// time, length and format
func (s *service) UpdateSchedule(ctx context.Context, input UpdateScheduleInput) (Schedule, error) {
	var updated Schedule
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		if err := s.repo.LockSchedule(ctx, input.ID); err != nil {
			return err
		}
		old, err := s.repo.GetSchedule(ctx, input.ID)
		if err != nil {
			return err
		}
		if _, err := s.repo.UpdateSchedule(ctx, input); err != nil {
			return err
		}
		// Read it back, because the update doesn't return the default link and address
		updated, err = s.repo.GetSchedule(ctx, input.ID)
		if err != nil {
			return err
		}
		return s.moveUpcomingLessons(ctx, old, updated)
	})
	if err != nil {
		return Schedule{}, err
	}
	return updated, nil
}

// moveUpcomingLessons moves lessons to where the updated schedule puts them, in
// the same week (Sunday to Saturday). It leaves a lesson where it is if:
//   - it's completed, cancelled or a no-show
//   - it was rescheduled by hand, so it isn't at the schedule's old time
//   - its old or new time has already passed
//
// Every lesson's slot moves, even if the lesson itself doesn't. That way
// CreateLessonsForMonth knows the week already has a lesson.
//
// If the new day falls in a month more often than the old one, it also creates
// the lesson that's missing. See monthGaps
func (s *service) moveUpcomingLessons(ctx context.Context, old Schedule, updated Schedule) error {
	oldLocation, err := loadLocation(old)
	if err != nil {
		return err
	}
	newLocation, err := loadLocation(updated)
	if err != nil {
		return err
	}

	now := time.Now()
	today := now.In(oldLocation)
	weekStart := time.Date(today.Year(), today.Month(), today.Day()-int(today.Weekday()), 0, 0, 0, 0, time.UTC)
	days := int(weekdays[updated.DayOfWeek] - weekdays[old.DayOfWeek])

	// Last week's lesson doesn't move, but this week can have a gap after it
	lessons, err := s.repo.ListGeneratedLessons(ctx, old.ID, weekStart.AddDate(0, 0, -7))
	if err != nil {
		return err
	}

	var gaps []time.Time
	for _, lesson := range lessons {
		// A cancelled lesson next to the gap may mean the student has stopped
		if lesson.Status != LSCancelledByStudent && lesson.Status != LSCancelledByTeacher {
			gaps = append(gaps, monthGaps(lesson.OccurrenceDate, days)...)
		}
		if lesson.OccurrenceDate.Before(weekStart) {
			continue
		}

		oldTime := startsOn(old, lesson.OccurrenceDate, oldLocation)
		lesson.OccurrenceDate = lesson.OccurrenceDate.AddDate(0, 0, days)
		newTime := startsOn(updated, lesson.OccurrenceDate, newLocation)

		if lesson.Status == LSScheduled && lesson.ScheduledDate.Equal(oldTime) && oldTime.After(now) && newTime.After(now) {
			lesson.ScheduledDate = newTime
			lesson.Timezone = updated.Timezone
			// A lesson that was given its own length keeps it
			if lesson.DurationMins == old.DurationMins {
				lesson.DurationMins = updated.DurationMins
			}
			if updated.Format != old.Format {
				lesson.Format = updated.Format
			}
		}
		if err := s.repo.UpdateGeneratedLesson(ctx, lesson); err != nil {
			return err
		}
	}

	// Fill gaps last, so a lesson that just moved there isn't created twice
	for _, date := range gaps {
		startsAt := startsOn(updated, date, newLocation)
		if startsAt.Before(now) {
			continue
		}
		if _, _, err := s.createFromSchedule(ctx, updated, startsAt); err != nil {
			return err
		}
	}
	return nil
}

// SetDefaultOnlineLink also updates the schedule's upcoming lessons, except
// ones that were given their own link
func (s *service) SetDefaultOnlineLink(ctx context.Context, scheduleId int64, link string) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		old, lessons, err := s.lockWithUpcomingLessons(ctx, scheduleId)
		if err != nil {
			return err
		}

		_, err = s.repo.UpdateDefaultOnlineMeetingLink(ctx, scheduleId, link)
		if errors.Is(err, ErrOnlineLinkNotFound) {
			_, err = s.repo.CreateDefaultOnlineMeetingLink(ctx, scheduleId, link)
		}
		if err != nil {
			return err
		}

		for _, lesson := range lessons {
			if !usesDefault(lesson.OnlineLink, old.DefaultOnlineLink) {
				continue
			}
			if err := s.SetLessonOnlineLink(ctx, lesson.ID, link); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetDefaultAddress also updates the schedule's upcoming lessons, except ones
// that were given their own address
func (s *service) SetDefaultAddress(ctx context.Context, scheduleId int64, address Address) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		old, lessons, err := s.lockWithUpcomingLessons(ctx, scheduleId)
		if err != nil {
			return err
		}

		_, err = s.repo.UpdateDefaultAddress(ctx, replaceAddress(scheduleId, address))
		if errors.Is(err, ErrAddressNotFound) {
			_, err = s.repo.CreateDefaultAddress(ctx, scheduleId, address)
		}
		if err != nil {
			return err
		}

		for _, lesson := range lessons {
			if !usesDefault(lesson.Address, old.DefaultAddress) {
				continue
			}
			if err := s.SetLessonAddress(ctx, lesson.ID, address); err != nil {
				return err
			}
		}
		return nil
	})
}

// lockWithUpcomingLessons locks a schedule, so call it inside a unit of work
func (s *service) lockWithUpcomingLessons(ctx context.Context, scheduleId int64) (Schedule, []Lesson, error) {
	if err := s.repo.LockSchedule(ctx, scheduleId); err != nil {
		return Schedule{}, nil, err
	}
	schedule, err := s.repo.GetSchedule(ctx, scheduleId)
	if err != nil {
		return Schedule{}, nil, err
	}
	lessons, err := s.repo.ListLessonsBySchedule(ctx, scheduleId, time.Now(), LSScheduled)
	if err != nil {
		return Schedule{}, nil, err
	}
	return schedule, lessons, nil
}

// usesDefault reports whether a lesson's link or address is still its
// schedule's default, or missing
func usesDefault[T any](current *T, scheduleDefault *T) bool {
	return current == nil || reflect.DeepEqual(current, scheduleDefault)
}

// replaceAddress marks every field as set, so fields the new address doesn't
// have are cleared instead of keeping their old value
func replaceAddress(ownerId int64, address Address) UpdateAddressInput {
	return UpdateAddressInput{
		OwnerID:            ownerId,
		Name:               optional.Optional[string]{Value: address.Name, IsSet: true},
		Line1:              optional.Optional[string]{Value: &address.Line1, IsSet: true},
		Line2:              optional.Optional[string]{Value: address.Line2, IsSet: true},
		Locality:           optional.Optional[string]{Value: &address.Locality, IsSet: true},
		AdministrativeArea: optional.Optional[string]{Value: &address.AdministrativeArea, IsSet: true},
		PostalCode:         optional.Optional[string]{Value: address.PostalCode, IsSet: true},
	}
}

// DeleteSchedule also cancels the schedule's upcoming lessons. Past and
// cancelled lessons are kept, but no longer belong to a schedule
func (s *service) DeleteSchedule(ctx context.Context, id int64) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		if _, err := s.repo.UpdateLessonStatusBySchedule(ctx, id, time.Now(), LSScheduled, LSCancelledByTeacher); err != nil {
			return err
		}
		return s.repo.DeleteSchedule(ctx, id)
	})
}

// CreateLesson adds a one-off lesson, or an extra lesson on a schedule
func (s *service) CreateLesson(ctx context.Context, input CreateLessonInput) (Lesson, error) {
	if err := s.checkStudentExists(ctx, input.StudentID); err != nil {
		return Lesson{}, err
	}

	if input.ScheduleID != nil {
		schedule, err := s.repo.GetSchedule(ctx, *input.ScheduleID)
		if err != nil {
			return Lesson{}, err
		}
		if schedule.StudentID != input.StudentID {
			return Lesson{}, ErrScheduleStudentMismatch
		}
	}

	var lesson Lesson
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		lesson, err = s.repo.CreateLesson(ctx, input)
		if err != nil {
			return err
		}
		if err := s.addLessonLocation(ctx, &lesson, input.OnlineLink, input.Address); err != nil {
			return err
		}
		// A lesson can be added after it happened, already completed
		if lesson.Status == LSCompleted {
			return s.chargeLesson(ctx, lesson)
		}
		return nil
	})
	if err != nil {
		return Lesson{}, err
	}
	return lesson, nil
}

// CreateLessonsForMonth creates the month's lessons from each student's weekly
// schedules. A nil studentId means every active student. It skips times that
// have passed and lessons that already exist, so it's safe to run again.
//
// Each student is saved separately, so a problem with one doesn't undo the
// others. That means it can return created lessons and an error together
func (s *service) CreateLessonsForMonth(ctx context.Context, year int, month time.Month, studentId *uuid.UUID) ([]Lesson, error) {
	if month < time.January || month > time.December {
		return nil, ErrInvalidMonth
	}

	var studentIds []uuid.UUID
	if studentId != nil {
		if err := s.checkStudentExists(ctx, *studentId); err != nil {
			return nil, err
		}
		studentIds = []uuid.UUID{*studentId}
	} else {
		var err error
		studentIds, err = s.students.ListActiveStudentIDs(ctx)
		if err != nil {
			return nil, err
		}
	}

	created := []Lesson{}
	var errs []error
	for _, id := range studentIds {
		lessons, err := s.createStudentLessons(ctx, id, year, month)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to create lessons for student %s: %w", id, err))
			continue
		}
		created = append(created, lessons...)
	}
	return created, errors.Join(errs...)
}

func (s *service) createStudentLessons(ctx context.Context, studentId uuid.UUID, year int, month time.Month) ([]Lesson, error) {
	now := time.Now()
	var created []Lesson
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		schedules, err := s.repo.ListSchedulesByStudent(ctx, studentId)
		if err != nil {
			return err
		}

		for _, schedule := range schedules {
			dates, err := lessonDates(schedule, year, month)
			if err != nil {
				return err
			}

			for _, date := range dates {
				if date.Before(now) {
					continue
				}

				lesson, isNew, err := s.createFromSchedule(ctx, schedule, date)
				if err != nil {
					return err
				}
				if !isNew {
					continue
				}
				created = append(created, lesson)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// createFromSchedule creates one of a schedule's lessons, unless there already
// is one for that date. Call it inside a unit of work
func (s *service) createFromSchedule(ctx context.Context, schedule Schedule, startsAt time.Time) (lesson Lesson, isNew bool, err error) {
	lesson, isNew, err = s.repo.CreateGeneratedLesson(ctx, CreateGeneratedLessonInput{
		ScheduleID:     schedule.ID,
		StudentID:      schedule.StudentID,
		ScheduledDate:  startsAt,
		Timezone:       schedule.Timezone,
		DurationMins:   schedule.DurationMins,
		OccurrenceDate: startsAt,
		Format:         schedule.Format,
	})
	if err != nil || !isNew {
		return Lesson{}, false, err
	}

	// Copy both, so the lesson has what it needs if its format is switched
	if err := s.addLessonLocation(ctx, &lesson, schedule.DefaultOnlineLink, schedule.DefaultAddress); err != nil {
		return Lesson{}, false, err
	}
	return lesson, true, nil
}

func (s *service) GetLesson(ctx context.Context, id int64) (Lesson, error) {
	return s.repo.GetLesson(ctx, id)
}

func (s *service) GetUpcomingLesson(ctx context.Context) (Lesson, error) {
	return s.repo.GetUpcomingLesson(ctx, time.Now())
}

func (s *service) GetUpcomingLessonForStudent(ctx context.Context, studentId uuid.UUID) (Lesson, error) {
	return s.repo.GetUpcomingLessonByStudent(ctx, studentId, time.Now())
}

// ListLessonsBetween includes startsAt but not endsAt
func (s *service) ListLessonsBetween(ctx context.Context, startsAt time.Time, endsAt time.Time) ([]Lesson, error) {
	if !endsAt.After(startsAt) {
		return nil, ErrInvalidDateRange
	}
	return s.repo.ListLessonsBetween(ctx, startsAt, endsAt)
}

func (s *service) ListLessonsByStudent(ctx context.Context, studentId uuid.UUID) ([]Lesson, error) {
	return s.repo.ListLessonsByStudent(ctx, studentId)
}

func (s *service) RescheduleLesson(ctx context.Context, id int64, newDate time.Time) (Lesson, error) {
	return s.changeLesson(ctx, id, mustBeScheduled, UpdateLessonInput{
		ScheduledDate: optional.Optional[time.Time]{Value: &newDate, IsSet: true},
	})
}

// CompleteLesson also charges the student for the lesson. Cancelled and no-show
// lessons aren't charged
func (s *service) CompleteLesson(ctx context.Context, id int64) (Lesson, error) {
	var lesson Lesson
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		lesson, err = s.changeLesson(ctx, id, mustBeScheduled, withStatus(LSCompleted))
		if err != nil {
			return err
		}
		return s.chargeLesson(ctx, lesson)
	})
	if err != nil {
		return Lesson{}, err
	}
	return lesson, nil
}

func (s *service) CancelLesson(ctx context.Context, id int64, cancelledBy CancelledBy) (Lesson, error) {
	status, err := cancelledStatus(cancelledBy)
	if err != nil {
		return Lesson{}, err
	}
	return s.changeLesson(ctx, id, mustBeScheduled, withStatus(status))
}

func (s *service) NoShowLesson(ctx context.Context, id int64) (Lesson, error) {
	return s.changeLesson(ctx, id, mustBeScheduled, withStatus(LSNoShow))
}

// ReopenLesson undoes a completed, cancelled or no-show lesson, and voids its
// charge if it has one
func (s *service) ReopenLesson(ctx context.Context, id int64) (Lesson, error) {
	var lesson Lesson
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		lesson, err = s.changeLesson(ctx, id, mustNotBeScheduled, withStatus(LSScheduled))
		if err != nil {
			return err
		}
		return s.billing.VoidLessonCharge(ctx, id)
	})
	if err != nil {
		return Lesson{}, err
	}
	return lesson, nil
}

// ChangeLessonFormat keeps the lesson's link and address, in case it's switched back
func (s *service) ChangeLessonFormat(ctx context.Context, id int64, format LessonFormat) (Lesson, error) {
	return s.changeLesson(ctx, id, mustBeScheduled, UpdateLessonInput{
		Format: optional.Optional[LessonFormat]{Value: &format, IsSet: true},
	})
}

// ChangeLessonDuration works whatever the lesson's status, so you can record
// that one ran long. It doesn't change the charge, because rates are per lesson
func (s *service) ChangeLessonDuration(ctx context.Context, id int64, durationMins int32) (Lesson, error) {
	return s.changeLesson(ctx, id, anyStatus, UpdateLessonInput{
		DurationMins: optional.Optional[int32]{Value: &durationMins, IsSet: true},
	})
}

func (s *service) SetLessonOnlineLink(ctx context.Context, lessonId int64, link string) error {
	_, err := s.repo.UpdateLessonOnlineMeetingLink(ctx, lessonId, link)
	if errors.Is(err, ErrOnlineLinkNotFound) {
		_, err = s.repo.CreateLessonOnlineMeetingLink(ctx, lessonId, link)
	}
	return err
}

func (s *service) SetLessonAddress(ctx context.Context, lessonId int64, address Address) error {
	_, err := s.repo.UpdateLessonAddress(ctx, replaceAddress(lessonId, address))
	if errors.Is(err, ErrAddressNotFound) {
		_, err = s.repo.CreateLessonAddress(ctx, lessonId, address)
	}
	return err
}

// UpdateLessonNotes works whatever the lesson's status. Nil clears the notes
func (s *service) UpdateLessonNotes(ctx context.Context, id int64, notes *string) (Lesson, error) {
	return s.changeLesson(ctx, id, anyStatus, UpdateLessonInput{
		Notes: optional.Optional[string]{Value: notes, IsSet: true},
	})
}

// CancelFutureLessons cancels a student's scheduled lessons from a given time
// onwards and returns how many. A time in the past counts as now
func (s *service) CancelFutureLessons(ctx context.Context, studentId uuid.UUID, from time.Time, cancelledBy CancelledBy) (int, error) {
	status, err := cancelledStatus(cancelledBy)
	if err != nil {
		return 0, err
	}
	if now := time.Now(); from.Before(now) {
		from = now
	}
	return s.repo.UpdateLessonStatusByStudent(ctx, studentId, from, LSScheduled, status)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (s *service) checkStudentExists(ctx context.Context, id uuid.UUID) error {
	exists, err := s.students.StudentExists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrStudentNotFound
	}
	return nil
}

// chargeLesson charges the lesson on the day it happened in its own timezone
func (s *service) chargeLesson(ctx context.Context, lesson Lesson) error {
	location, err := time.LoadLocation(lesson.Timezone)
	if err != nil {
		return fmt.Errorf("lesson %d has an invalid timezone: %w", lesson.ID, err)
	}

	hasProfile, err := s.billing.HasBillingProfile(ctx, lesson.StudentID)
	if err != nil {
		return err
	}
	if !hasProfile {
		return ErrNoBillingProfile
	}
	return s.billing.ChargeLesson(ctx, lesson.ID, lesson.StudentID, lesson.ScheduledDate.In(location))
}

// addLessonLocation saves a new lesson's link and address, if there are any,
// and adds them to lesson. Call it in the unit of work that creates the lesson
func (s *service) addLessonLocation(ctx context.Context, lesson *Lesson, link *string, address *Address) error {
	if link != nil {
		saved, err := s.repo.CreateLessonOnlineMeetingLink(ctx, lesson.ID, *link)
		if err != nil {
			return err
		}
		lesson.OnlineLink = &saved
	}

	if address != nil {
		saved, err := s.repo.CreateLessonAddress(ctx, lesson.ID, *address)
		if err != nil {
			return err
		}
		lesson.Address = &saved
	}
	return nil
}

// changeLesson locks a lesson, checks its current status, applies the update
// and returns the whole lesson. The lock makes a second change to the same
// lesson wait, so it checks the new status and not an old one
func (s *service) changeLesson(ctx context.Context, id int64, check func(LessonStatus) error, update UpdateLessonInput) (Lesson, error) {
	update.ID = id

	var lesson Lesson
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		current, err := s.repo.GetLessonForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if err := check(current.Status); err != nil {
			return err
		}
		if _, err := s.repo.UpdateLesson(ctx, update); err != nil {
			return err
		}
		lesson, err = s.repo.GetLesson(ctx, id)
		return err
	})
	if err != nil {
		return Lesson{}, err
	}
	return lesson, nil
}

// The status rules: a scheduled lesson can be changed, completed, cancelled or
// marked as a no-show. Anything else has to be reopened first

func mustBeScheduled(status LessonStatus) error {
	if status != LSScheduled {
		return ErrLessonNotScheduled
	}
	return nil
}

func mustNotBeScheduled(status LessonStatus) error {
	if status == LSScheduled {
		return ErrLessonAlreadyScheduled
	}
	return nil
}

func anyStatus(LessonStatus) error { return nil }

func withStatus(status LessonStatus) UpdateLessonInput {
	return UpdateLessonInput{
		Status: optional.Optional[LessonStatus]{Value: &status, IsSet: true},
	}
}

func cancelledStatus(cancelledBy CancelledBy) (LessonStatus, error) {
	switch cancelledBy {
	case CancelledByStudent:
		return LSCancelledByStudent, nil
	case CancelledByTeacher:
		return LSCancelledByTeacher, nil
	default:
		return "", fmt.Errorf("unknown cancelled by: %q", cancelledBy)
	}
}

var weekdays = map[DayOfWeek]time.Weekday{
	DaySun: time.Sunday,
	DayMon: time.Monday,
	DayTue: time.Tuesday,
	DayWed: time.Wednesday,
	DayThu: time.Thursday,
	DayFri: time.Friday,
	DaySat: time.Saturday,
}

// lessonDates returns when a schedule's lessons start in a month. They're built
// in the schedule's timezone, so 4pm stays 4pm when the clocks change
func lessonDates(schedule Schedule, year int, month time.Month) ([]time.Time, error) {
	location, err := loadLocation(schedule)
	if err != nil {
		return nil, err
	}
	weekday, ok := weekdays[schedule.DayOfWeek]
	if !ok {
		return nil, fmt.Errorf("schedule %d has an unknown day of week: %q", schedule.ID, schedule.DayOfWeek)
	}

	first := startsOn(schedule, time.Date(year, month, 1, 0, 0, 0, 0, time.UTC), location)
	daysUntil := (int(weekday-first.Weekday()) + 7) % 7

	var dates []time.Time
	for date := first.AddDate(0, 0, daysUntil); date.Month() == month; date = date.AddDate(0, 0, 7) {
		dates = append(dates, date)
	}
	return dates, nil
}

// monthGaps finds dates that a schedule's new day has in a month, but its old
// day didn't. March 2027 has four Thursdays but five Tuesdays, so moving from
// Thursday to Tuesday leaves no lesson to move to March 30.
//
// slot is the date of an existing lesson, which shows that its month has been
// created, and days is how far the schedule moved
func monthGaps(slot time.Time, days int) []time.Time {
	var gaps []time.Time
	for _, week := range []int{-7, 7} {
		oldDay := slot.AddDate(0, 0, week)
		newDay := oldDay.AddDate(0, 0, days)
		if oldDay.Month() != slot.Month() && newDay.Month() == slot.Month() {
			gaps = append(gaps, newDay)
		}
	}
	return gaps
}

// startsOn returns when a schedule's lesson starts on a given date
func startsOn(schedule Schedule, date time.Time, location *time.Location) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), schedule.StartTime.Hour(), schedule.StartTime.Minute(), 0, 0, location)
}

func loadLocation(schedule Schedule) (*time.Location, error) {
	location, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		return nil, fmt.Errorf("schedule %d has an invalid timezone: %w", schedule.ID, err)
	}
	return location, nil
}
