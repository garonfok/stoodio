package schedules

import "errors"

var (
	ErrScheduleNotFound        = errors.New("schedule not found")
	ErrLessonNotFound          = errors.New("lesson not found")
	ErrNoUpcomingLesson        = errors.New("no upcoming lesson")
	ErrNoBillingProfile        = errors.New("set up the student's billing profile first")
	ErrStudentNotFound         = errors.New("student not found")
	ErrScheduleStudentMismatch = errors.New("schedule belongs to a different student")
	ErrLessonNotScheduled      = errors.New("lesson is no longer scheduled")
	ErrLessonAlreadyCancelled  = errors.New("lesson is already cancelled")
	ErrLessonNotStarted        = errors.New("lesson hasn't started yet")
	ErrLessonAlreadyScheduled  = errors.New("lesson is already scheduled")
	ErrLessonInPast            = errors.New("choose a time that hasn't passed")
	ErrLessonNotWeekly         = errors.New("lesson isn't part of a weekly schedule")
	ErrMovedTooFar             = errors.New("weekly lessons can only move to a day less than a week away")
	ErrInvalidDateRange        = errors.New("end must be after start")
	ErrInvalidMonth            = errors.New("month must be between 1 and 12")
)
