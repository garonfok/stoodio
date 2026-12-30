package schedules

import (
	"api/internal/platform/database"
	"api/internal/platform/optional"
	"cmp"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	// Schedules
	CreateSchedule(ctx context.Context, input CreateScheduleInput) (Schedule, error)
	GetSchedule(ctx context.Context, id int64) (Schedule, error)
	ListCurrentSchedules(ctx context.Context) ([]Schedule, error)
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

	// What needs attention
	ListLessonsMissingLocation(ctx context.Context) ([]Lesson, error)
	ListMissingMonths(ctx context.Context) ([]MissingMonth, error)

	// Changing lessons
	UpdateLesson(ctx context.Context, input UpdateLessonInput) (Lesson, error)
	CompleteLesson(ctx context.Context, id int64) (Lesson, error)
	CompletePastLessons(ctx context.Context) (int, error)
	CancelLesson(ctx context.Context, id int64, cancelledBy CancelledBy) (Lesson, error)
	NoShowLesson(ctx context.Context, id int64) (Lesson, error)
	ReopenLesson(ctx context.Context, id int64) (Lesson, error)
	SetLessonOnlineLink(ctx context.Context, lessonId int64, link string) error
	SetLessonAddress(ctx context.Context, lessonId int64, address Address) error
	DeleteLesson(ctx context.Context, id int64) error
	CancelFutureLessons(ctx context.Context, studentId uuid.UUID, from time.Time, cancelledBy CancelledBy) (int, error)

	// Used by other modules
	CancelLessonsOnLeave(ctx context.Context, studentId uuid.UUID) error
}

// StudentLookup is what this module needs from the students module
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

// attentionWindow is how far ahead to look for problems that need fixing before
// a lesson happens
const attentionWindow = 14 * 24 * time.Hour

// defaultDurationMins is how long a new lesson or schedule is if it doesn't say
const defaultDurationMins int32 = 60

type service struct {
	repo     Repository
	uow      database.UnitOfWork
	students StudentLookup
	billing  LessonBilling
	now      func() time.Time
}

func NewService(repo Repository, uow database.UnitOfWork, students StudentLookup, billing LessonBilling, now func() time.Time) Service {
	return &service{
		repo:     repo,
		uow:      uow,
		students: students,
		billing:  billing,
		now:      now,
	}
}

// CreateSchedule also creates the schedule's first lessons. See createFirstLessons
func (s *service) CreateSchedule(ctx context.Context, input CreateScheduleInput) (Schedule, error) {
	if err := s.checkStudentExists(ctx, input.StudentID); err != nil {
		return Schedule{}, err
	}
	input.DurationMins = cmp.Or(input.DurationMins, new(defaultDurationMins))

	return database.InTx(ctx, s.uow, func(ctx context.Context) (Schedule, error) {
		id, err := s.repo.CreateSchedule(ctx, input)
		if err != nil {
			return Schedule{}, err
		}
		if input.DefaultOnlineLink != nil {
			if err := s.repo.SetDefaultOnlineLink(ctx, id, *input.DefaultOnlineLink); err != nil {
				return Schedule{}, err
			}
		}
		if input.DefaultAddress != nil {
			if err := s.repo.SetDefaultAddress(ctx, id, *input.DefaultAddress); err != nil {
				return Schedule{}, err
			}
		}
		schedule, err := s.repo.GetSchedule(ctx, id)
		if err != nil {
			return Schedule{}, err
		}
		return schedule, s.createFirstLessons(ctx, schedule)
	})
}

// createFirstLessons creates lessons for the month a new schedule starts in, and
// for any later month that ListMissingMonths already checks. The rest are created
// with everyone else's
func (s *service) createFirstLessons(ctx context.Context, schedule Schedule) error {
	location, err := loadLocation(schedule)
	if err != nil {
		return err
	}

	now := s.now().In(location)
	first, last := now, now.Add(attentionWindow)
	if schedule.StartsOn != nil {
		first = startsOn(schedule, *schedule.StartsOn, location)
		if !first.After(now) {
			return ErrLessonInPast
		}
	}
	if last.Before(first) {
		last = first
	}

	month := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, location)
	for ; !month.After(last); month = month.AddDate(0, 1, 0) {
		if _, err := s.createScheduleLessons(ctx, schedule, month.Year(), month.Month()); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) GetSchedule(ctx context.Context, id int64) (Schedule, error) {
	return s.repo.GetSchedule(ctx, id)
}

// ListCurrentSchedules lists active students' weekly schedules that haven't
// stopped yet. Ones that haven't started yet are included
func (s *service) ListCurrentSchedules(ctx context.Context) ([]Schedule, error) {
	schedules, err := s.repo.ListSchedules(ctx)
	if err != nil {
		return nil, err
	}
	activeIDs, err := s.students.ListActiveStudentIDs(ctx)
	if err != nil {
		return nil, err
	}

	current := []Schedule{}
	for _, schedule := range schedules {
		location, err := loadLocation(schedule)
		if err != nil {
			return nil, err
		}
		today := calendarDate(s.now().In(location))
		isStopped := schedule.StopsOn != nil && !schedule.StopsOn.After(today)
		if !isStopped && slices.Contains(activeIDs, schedule.StudentID) {
			current = append(current, schedule)
		}
	}
	return current, nil
}

func (s *service) ListSchedulesByStudent(ctx context.Context, studentId uuid.UUID) ([]Schedule, error) {
	return s.repo.ListSchedulesByStudent(ctx, studentId)
}

// UpdateSchedule also moves the schedule's upcoming lessons to the new day,
// time, length and format. A new day is in the same week, Sunday to Saturday
func (s *service) UpdateSchedule(ctx context.Context, input UpdateScheduleInput) (Schedule, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Schedule, error) {
		old, err := s.lockSchedule(ctx, input.ID)
		if err != nil {
			return Schedule{}, err
		}
		days := 0
		if input.DayOfWeek.IsSet {
			days = int(weekdays[*input.DayOfWeek.Value] - weekdays[old.DayOfWeek])
		}
		return s.changeSchedule(ctx, old, input, days, s.now())
	})
}

// changeSchedule updates a schedule and its lessons from a given time onwards.
// days is how far the lessons move. Lock the schedule first
func (s *service) changeSchedule(ctx context.Context, old Schedule, input UpdateScheduleInput, days int, from time.Time) (Schedule, error) {
	if err := s.repo.UpdateSchedule(ctx, input); err != nil {
		return Schedule{}, err
	}
	updated, err := s.repo.GetSchedule(ctx, old.ID)
	if err != nil {
		return Schedule{}, err
	}
	return updated, s.moveUpcomingLessons(ctx, old, updated, days, from)
}

// moveUpcomingLessons moves lessons to where the updated schedule puts them,
// which is less than a week away. It leaves a lesson where it is if:
//   - it's completed, cancelled or a no-show
//   - it was rescheduled by hand, so it isn't at the schedule's old time
//   - it was before from, or its old or new time has already passed
//
// Every lesson's slot moves, even if the lesson itself doesn't. That way
// CreateLessonsForMonth knows the week already has a lesson.
//
// If the new day falls in a month more often than the old one, it also creates
// the lesson that's missing. See monthGaps
func (s *service) moveUpcomingLessons(ctx context.Context, old Schedule, updated Schedule, days int, from time.Time) error {
	oldLocation, err := loadLocation(old)
	if err != nil {
		return err
	}
	newLocation, err := loadLocation(updated)
	if err != nil {
		return err
	}

	now := s.now()
	if from.Before(now) {
		from = now
	}
	today := now.In(oldLocation)
	weekStart := time.Date(today.Year(), today.Month(), today.Day()-int(today.Weekday()), 0, 0, 0, 0, time.UTC)

	// Last week's lesson counts too. Its slot can move into this week, and this
	// week can have a gap after it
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

		oldTime := startsOn(old, lesson.OccurrenceDate, oldLocation)
		lesson.OccurrenceDate = lesson.OccurrenceDate.AddDate(0, 0, days)
		newTime := startsOn(updated, lesson.OccurrenceDate, newLocation)

		if lesson.Status == LSScheduled && lesson.ScheduledDate.Equal(oldTime) && !oldTime.Before(from) && newTime.After(now) {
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
		if startsAt.Before(from) || !updated.runsOn(date) {
			continue
		}
		if _, _, err := s.createFromSchedule(ctx, updated, startsAt); err != nil {
			return err
		}
	}
	return nil
}

// SetDefaultOnlineLink also updates the schedule's upcoming lessons. See
// changeDefaultLink
func (s *service) SetDefaultOnlineLink(ctx context.Context, scheduleId int64, link string) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		schedule, err := s.lockSchedule(ctx, scheduleId)
		if err != nil {
			return err
		}
		return s.changeDefaultLink(ctx, schedule, link, s.now())
	})
}

// SetDefaultAddress also updates the schedule's upcoming lessons. See
// changeDefaultAddress
func (s *service) SetDefaultAddress(ctx context.Context, scheduleId int64, address Address) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		schedule, err := s.lockSchedule(ctx, scheduleId)
		if err != nil {
			return err
		}
		return s.changeDefaultAddress(ctx, schedule, address, s.now())
	})
}

// changeDefaultLink also updates the schedule's scheduled lessons from a given
// time onwards, except ones that were given their own link. Lock the schedule
// first
func (s *service) changeDefaultLink(ctx context.Context, old Schedule, link string, from time.Time) error {
	if err := s.repo.SetDefaultOnlineLink(ctx, old.ID, link); err != nil {
		return err
	}
	lessons, err := s.repo.ListLessonsBySchedule(ctx, old.ID, from, LSScheduled)
	if err != nil {
		return err
	}
	for _, lesson := range lessons {
		if !usesDefault(lesson.OnlineLink, old.DefaultOnlineLink) {
			continue
		}
		if err := s.repo.SetLessonOnlineLink(ctx, lesson.ID, link); err != nil {
			return err
		}
	}
	return nil
}

// changeDefaultAddress is changeDefaultLink for the address
func (s *service) changeDefaultAddress(ctx context.Context, old Schedule, address Address, from time.Time) error {
	if err := s.repo.SetDefaultAddress(ctx, old.ID, address); err != nil {
		return err
	}
	lessons, err := s.repo.ListLessonsBySchedule(ctx, old.ID, from, LSScheduled)
	if err != nil {
		return err
	}
	for _, lesson := range lessons {
		if !usesDefault(lesson.Address, old.DefaultAddress) {
			continue
		}
		if err := s.repo.SetLessonAddress(ctx, lesson.ID, address); err != nil {
			return err
		}
	}
	return nil
}

// lockSchedule makes other changes to the schedule wait until the transaction
// ends, so call it inside a unit of work
func (s *service) lockSchedule(ctx context.Context, id int64) (Schedule, error) {
	if err := s.repo.LockSchedule(ctx, id); err != nil {
		return Schedule{}, err
	}
	return s.repo.GetSchedule(ctx, id)
}

// usesDefault reports whether a lesson's link or address is still its
// schedule's default, or missing
func usesDefault[T any](current *T, scheduleDefault *T) bool {
	return current == nil || reflect.DeepEqual(current, scheduleDefault)
}

// DeleteSchedule also cancels the schedule's upcoming lessons. Past and
// cancelled lessons are kept, but no longer belong to a schedule
func (s *service) DeleteSchedule(ctx context.Context, id int64) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		if _, err := s.repo.UpdateLessonStatusBySchedule(ctx, id, s.now(), LSScheduled, LSCancelledByTeacher); err != nil {
			return err
		}
		return s.repo.DeleteSchedule(ctx, id)
	})
}

// CreateLesson adds a one-off lesson, or an extra lesson on a schedule. Lessons
// are added in advance, so it can't be in the past
func (s *service) CreateLesson(ctx context.Context, input CreateLessonInput) (Lesson, error) {
	if !input.ScheduledDate.After(s.now()) {
		return Lesson{}, ErrLessonInPast
	}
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
	input.DurationMins = cmp.Or(input.DurationMins, new(defaultDurationMins))

	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		id, err := s.repo.CreateLesson(ctx, input)
		if err != nil {
			return Lesson{}, err
		}
		if err := s.setLessonLocation(ctx, id, input.OnlineLink, input.Address); err != nil {
			return Lesson{}, err
		}
		return s.repo.GetLesson(ctx, id)
	})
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
	return database.InTx(ctx, s.uow, func(ctx context.Context) ([]Lesson, error) {
		schedules, err := s.repo.ListSchedulesByStudent(ctx, studentId)
		if err != nil {
			return nil, err
		}

		var created []Lesson
		for _, schedule := range schedules {
			lessons, err := s.createScheduleLessons(ctx, schedule, year, month)
			if err != nil {
				return nil, err
			}
			created = append(created, lessons...)
		}
		return created, nil
	})
}

// createScheduleLessons skips times that have passed and lessons that already
// exist. Call it inside a unit of work
func (s *service) createScheduleLessons(ctx context.Context, schedule Schedule, year int, month time.Month) ([]Lesson, error) {
	dates, err := lessonDates(schedule, year, month)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var created []Lesson
	for _, date := range dates {
		if date.Before(now) {
			continue
		}
		lesson, isNew, err := s.createFromSchedule(ctx, schedule, date)
		if err != nil {
			return nil, err
		}
		if isNew {
			created = append(created, lesson)
		}
	}
	return created, nil
}

// createFromSchedule creates one of a schedule's lessons, unless there already
// is one for that date, or was one that got deleted. Call it inside a unit of
// work
func (s *service) createFromSchedule(ctx context.Context, schedule Schedule, startsAt time.Time) (lesson Lesson, isNew bool, err error) {
	id, isNew, err := s.repo.CreateGeneratedLesson(ctx, CreateGeneratedLessonInput{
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
	if err := s.setLessonLocation(ctx, id, schedule.DefaultOnlineLink, schedule.DefaultAddress); err != nil {
		return Lesson{}, false, err
	}
	lesson, err = s.repo.GetLesson(ctx, id)
	return lesson, true, err
}

func (s *service) GetLesson(ctx context.Context, id int64) (Lesson, error) {
	return s.repo.GetLesson(ctx, id)
}

func (s *service) GetUpcomingLesson(ctx context.Context) (Lesson, error) {
	return s.repo.GetUpcomingLesson(ctx, s.now())
}

func (s *service) GetUpcomingLessonForStudent(ctx context.Context, studentId uuid.UUID) (Lesson, error) {
	return s.repo.GetUpcomingLessonByStudent(ctx, studentId, s.now())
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

// ListLessonsMissingLocation returns the next two weeks' lessons that have no
// link, if they're online, or no address, if they're in person
func (s *service) ListLessonsMissingLocation(ctx context.Context) ([]Lesson, error) {
	now := s.now()
	lessons, err := s.repo.ListLessonsBetween(ctx, now, now.Add(attentionWindow))
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(lessons, func(lesson Lesson) bool {
		return lesson.Status != LSScheduled || lesson.hasLocation()
	}), nil
}

// ListMissingMonths returns the months where CreateLessonsForMonth still has
// lessons to create, earliest first. It checks this month, and next month once
// it's two weeks away
func (s *service) ListMissingMonths(ctx context.Context) ([]MissingMonth, error) {
	now := s.now()
	studentIds, err := s.students.ListActiveStudentIDs(ctx)
	if err != nil {
		return nil, err
	}
	slots, err := s.repo.ListGeneratedSlots(ctx, now.AddDate(0, 0, -1))
	if err != nil {
		return nil, err
	}

	type slotKey struct {
		scheduleId int64
		date       string
	}
	taken := map[slotKey]bool{}
	for _, slot := range slots {
		taken[slotKey{slot.ScheduleID, slot.OccurrenceDate.Format(time.DateOnly)}] = true
	}

	type monthKey struct {
		year  int
		month time.Month
	}
	missing := map[monthKey]int{}
	for _, id := range studentIds {
		schedules, err := s.repo.ListSchedulesByStudent(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, schedule := range schedules {
			location, err := loadLocation(schedule)
			if err != nil {
				return nil, err
			}
			today, soon := now.In(location), now.Add(attentionWindow).In(location)
			months := []monthKey{{today.Year(), today.Month()}, {soon.Year(), soon.Month()}}

			for _, key := range slices.Compact(months) {
				dates, err := lessonDates(schedule, key.year, key.month)
				if err != nil {
					return nil, err
				}
				for _, date := range dates {
					if !date.Before(now) && !taken[slotKey{schedule.ID, date.Format(time.DateOnly)}] {
						missing[key]++
					}
				}
			}
		}
	}

	result := []MissingMonth{}
	for key, lessons := range missing {
		result = append(result, MissingMonth{Year: key.year, Month: key.month, Lessons: lessons})
	}
	slices.SortFunc(result, func(a, b MissingMonth) int {
		return cmp.Or(cmp.Compare(a.Year, b.Year), cmp.Compare(a.Month, b.Month))
	})
	return result, nil
}

// UpdateLesson can change a lesson's notes, duration, link and address at any
// time, so you can record that one ran long. That doesn't change the charge,
// because rates are per lesson. Its date and format can only change while it's
// scheduled, and it can't move to a time that has passed. Changing the format
// keeps its link and address, in case it's switched back
func (s *service) UpdateLesson(ctx context.Context, input UpdateLessonInput) (Lesson, error) {
	if input.ScheduledDate.IsSet && !input.ScheduledDate.Value.After(s.now()) {
		return Lesson{}, ErrLessonInPast
	}
	check := anyStatus
	if input.ScheduledDate.IsSet || input.Format.IsSet || input.IncludeFuture {
		check = mustBeScheduled
	}

	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		if input.IncludeFuture {
			if err := s.updateSeries(ctx, input); err != nil {
				return Lesson{}, err
			}
		}
		if _, err := s.changeLesson(ctx, input.ID, check, input); err != nil {
			return Lesson{}, err
		}
		if err := s.setLessonLocation(ctx, input.ID, input.OnlineLink.Value, input.Address.Value); err != nil {
			return Lesson{}, err
		}
		return s.repo.GetLesson(ctx, input.ID)
	})
}

// updateSeries makes a lesson's changes to its weekly schedule, and to the
// schedule's lessons after it. Earlier lessons stay as they are. The caller still
// has to change the lesson itself, because it may not be at the schedule's usual
// time. Call it inside a unit of work
func (s *service) updateSeries(ctx context.Context, input UpdateLessonInput) error {
	lesson, err := s.repo.GetLesson(ctx, input.ID)
	if err != nil {
		return err
	}
	if lesson.ScheduleID == nil || lesson.OccurrenceDate == nil {
		return ErrLessonNotWeekly
	}
	schedule, err := s.lockSchedule(ctx, *lesson.ScheduleID)
	if err != nil {
		return err
	}

	from := lesson.ScheduledDate
	if input.OnlineLink.IsSet {
		if err := s.changeDefaultLink(ctx, schedule, *input.OnlineLink.Value, from); err != nil {
			return err
		}
	}
	if input.Address.IsSet {
		if err := s.changeDefaultAddress(ctx, schedule, *input.Address.Value, from); err != nil {
			return err
		}
	}

	change := UpdateScheduleInput{ID: schedule.ID, DurationMins: input.DurationMins, Format: input.Format}
	days := 0
	if input.ScheduledDate.IsSet {
		location, err := loadLocation(schedule)
		if err != nil {
			return err
		}
		startsAt := input.ScheduledDate.Value.In(location)
		days = int(calendarDate(startsAt).Sub(*lesson.OccurrenceDate) / (24 * time.Hour))
		if days <= -7 || days >= 7 {
			return ErrMovedTooFar
		}
		change.DayOfWeek = optional.Of(DayOfWeek(strings.ToLower(startsAt.Format("Mon"))))
		change.StartTime = optional.Of(startsAt)
	}
	_, err = s.changeSchedule(ctx, schedule, change, days, from)
	return err
}

// CompleteLesson also charges the student for the lesson. Cancelled and no-show
// lessons aren't charged
func (s *service) CompleteLesson(ctx context.Context, id int64) (Lesson, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		lesson, err := s.changeLesson(ctx, id, mustBeScheduled, withStatus(LSCompleted))
		if err != nil {
			return Lesson{}, err
		}
		return lesson, s.chargeLesson(ctx, lesson)
	})
}

// CompletePastLessons completes and charges every scheduled lesson that's over,
// because a lesson counts as done unless someone cancels it. It returns how many
// it completed. Run it regularly.
//
// Each lesson is saved separately, so a problem with one doesn't stop the
// others. That means it can return a count and an error together
func (s *service) CompletePastLessons(ctx context.Context) (int, error) {
	lessons, err := s.repo.ListScheduledLessonsBefore(ctx, s.now())
	if err != nil {
		return 0, err
	}

	completed := 0
	var errs []error
	for _, lesson := range lessons {
		updated, err := s.completeIfOver(ctx, lesson.ID)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to complete lesson %d: %w", lesson.ID, err))
			continue
		}
		if updated.Status == LSCompleted {
			completed++
		}
	}
	return completed, errors.Join(errs...)
}

// completeIfOver leaves the lesson alone if it isn't scheduled or isn't over.
// It also leaves it if the student has no billing profile, so that adding one
// later still charges them for it
func (s *service) completeIfOver(ctx context.Context, id int64) (Lesson, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		// Lock it first, because it may have just been cancelled or moved
		if _, err := s.repo.LockLesson(ctx, id); err != nil {
			return Lesson{}, err
		}
		lesson, err := s.repo.GetLesson(ctx, id)
		if err != nil {
			return Lesson{}, err
		}
		if lesson.Status != LSScheduled || lesson.endsAt().After(s.now()) {
			return lesson, nil
		}

		hasProfile, err := s.billing.HasBillingProfile(ctx, lesson.StudentID)
		if err != nil || !hasProfile {
			return lesson, err
		}
		return s.CompleteLesson(ctx, id)
	})
}

func (s *service) CancelLesson(ctx context.Context, id int64, cancelledBy CancelledBy) (Lesson, error) {
	status, err := cancelledStatus(cancelledBy)
	if err != nil {
		return Lesson{}, err
	}
	return s.cancelLesson(ctx, id, status)
}

// NoShowLesson only works once the lesson has started
func (s *service) NoShowLesson(ctx context.Context, id int64) (Lesson, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		lesson, err := s.cancelLesson(ctx, id, LSNoShow)
		if err != nil {
			return Lesson{}, err
		}
		if lesson.ScheduledDate.After(s.now()) {
			return Lesson{}, ErrLessonNotStarted
		}
		return lesson, nil
	})
}

// cancelLesson voids the lesson's charge if it has one, because cancelled and
// no-show lessons aren't charged
func (s *service) cancelLesson(ctx context.Context, id int64, status LessonStatus) (Lesson, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		lesson, err := s.changeLesson(ctx, id, mustNotBeCancelled, withStatus(status))
		if err != nil {
			return Lesson{}, err
		}
		return lesson, s.billing.VoidLessonCharge(ctx, id)
	})
}

// ReopenLesson undoes a cancelled, no-show or completed lesson, and voids its
// charge if it has one. If the lesson is already over, that makes it completed
// and charged again
func (s *service) ReopenLesson(ctx context.Context, id int64) (Lesson, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		if _, err := s.changeLesson(ctx, id, mustNotBeScheduled, withStatus(LSScheduled)); err != nil {
			return Lesson{}, err
		}
		if err := s.billing.VoidLessonCharge(ctx, id); err != nil {
			return Lesson{}, err
		}
		return s.completeIfOver(ctx, id)
	})
}

func (s *service) SetLessonOnlineLink(ctx context.Context, lessonId int64, link string) error {
	_, err := s.UpdateLesson(ctx, UpdateLessonInput{ID: lessonId, OnlineLink: optional.Of(link)})
	return err
}

func (s *service) SetLessonAddress(ctx context.Context, lessonId int64, address Address) error {
	_, err := s.UpdateLesson(ctx, UpdateLessonInput{ID: lessonId, Address: optional.Of(address)})
	return err
}

// DeleteLesson is for a lesson that was added by mistake. It also voids the
// lesson's charge if it has one. A lesson that was planned but didn't happen
// should be cancelled instead, so there's a record of it
func (s *service) DeleteLesson(ctx context.Context, id int64) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		if err := s.repo.DeleteLesson(ctx, id); err != nil {
			return err
		}
		return s.billing.VoidLessonCharge(ctx, id)
	})
}

// CancelFutureLessons is for when a student quits. It cancels their scheduled
// lessons from a given time onwards, stops their weekly schedules so no more are
// created, and returns how many it cancelled. A time in the past counts as now
func (s *service) CancelFutureLessons(ctx context.Context, studentId uuid.UUID, from time.Time, cancelledBy CancelledBy) (int, error) {
	status, err := cancelledStatus(cancelledBy)
	if err != nil {
		return 0, err
	}
	if now := s.now(); from.Before(now) {
		from = now
	}

	return database.InTx(ctx, s.uow, func(ctx context.Context) (int, error) {
		schedules, err := s.repo.ListSchedulesByStudent(ctx, studentId)
		if err != nil {
			return 0, err
		}
		for _, schedule := range schedules {
			location, err := loadLocation(schedule)
			if err != nil {
				return 0, err
			}
			stopsOn := calendarDate(from.In(location))
			if schedule.StopsOn != nil && !schedule.StopsOn.After(stopsOn) {
				continue
			}
			if err := s.repo.UpdateSchedule(ctx, UpdateScheduleInput{ID: schedule.ID, StopsOn: optional.Of(stopsOn)}); err != nil {
				return 0, err
			}
		}
		return s.repo.UpdateLessonStatusByStudent(ctx, studentId, from, LSScheduled, status)
	})
}

// CancelLessonsOnLeave cancels a student's upcoming lessons and stops their
// weekly schedules when they leave. If they come back, they need a new schedule
func (s *service) CancelLessonsOnLeave(ctx context.Context, studentId uuid.UUID) error {
	_, err := s.CancelFutureLessons(ctx, studentId, s.now(), CancelledByStudent)
	return err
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

// setLessonLocation saves a lesson's link and address, if there are any. Call it
// in the unit of work that creates or changes the lesson
func (s *service) setLessonLocation(ctx context.Context, lessonId int64, link *string, address *Address) error {
	if link != nil {
		if err := s.repo.SetLessonOnlineLink(ctx, lessonId, *link); err != nil {
			return err
		}
	}
	if address != nil {
		return s.repo.SetLessonAddress(ctx, lessonId, *address)
	}
	return nil
}

// changeLesson locks a lesson, checks its current status, applies the update
// and returns the whole lesson. The lock makes a second change to the same
// lesson wait, so it checks the new status and not an old one
func (s *service) changeLesson(ctx context.Context, id int64, check func(LessonStatus) error, update UpdateLessonInput) (Lesson, error) {
	update.ID = id
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Lesson, error) {
		status, err := s.repo.LockLesson(ctx, id)
		if err != nil {
			return Lesson{}, err
		}
		if err := check(status); err != nil {
			return Lesson{}, err
		}
		if err := s.repo.UpdateLesson(ctx, update); err != nil {
			return Lesson{}, err
		}
		return s.repo.GetLesson(ctx, id)
	})
}

// The status rules: a scheduled lesson can be changed or completed. A scheduled
// or completed lesson can be cancelled or marked as a no-show. Anything else has
// to be reopened first

func mustBeScheduled(status LessonStatus) error {
	if status != LSScheduled {
		return ErrLessonNotScheduled
	}
	return nil
}

func mustNotBeCancelled(status LessonStatus) error {
	if status != LSScheduled && status != LSCompleted {
		return ErrLessonAlreadyCancelled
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

func (l Lesson) endsAt() time.Time {
	return l.ScheduledDate.Add(time.Duration(l.DurationMins) * time.Minute)
}

func (l Lesson) hasLocation() bool {
	if l.Format == FormatOnline {
		return l.OnlineLink != nil
	}
	return l.Address != nil
}

func withStatus(status LessonStatus) UpdateLessonInput {
	return UpdateLessonInput{Status: optional.Of(status)}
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
		if schedule.runsOn(date) {
			dates = append(dates, date)
		}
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

// runsOn reports whether a date is between the schedule's first and last day
func (s Schedule) runsOn(date time.Time) bool {
	day := calendarDate(date)
	return (s.StartsOn == nil || !day.Before(*s.StartsOn)) && (s.StopsOn == nil || day.Before(*s.StopsOn))
}

// calendarDate drops the time of day. It returns midnight in UTC, which is how
// dates come back from the database
func calendarDate(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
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
