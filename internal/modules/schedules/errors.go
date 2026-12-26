package schedules

import "errors"

var (
	ErrScheduleNotFound        = errors.New("schedule not found")
	ErrLessonNotFound          = errors.New("lesson not found")
	ErrNoUpcomingLesson        = errors.New("no upcoming lesson")
	ErrOnlineLinkNotFound      = errors.New("online link not found")
	ErrOnlineLinkExists        = errors.New("online link already exists")
	ErrAddressNotFound         = errors.New("address not found")
	ErrAddressExists           = errors.New("address already exists")
	ErrNoBillingProfile        = errors.New("set up the student's billing profile first")
	ErrStudentNotFound         = errors.New("student not found")
	ErrScheduleStudentMismatch = errors.New("schedule belongs to a different student")
	ErrLessonNotScheduled      = errors.New("lesson is no longer scheduled")
	ErrLessonAlreadyScheduled  = errors.New("lesson is already scheduled")
	ErrInvalidDateRange        = errors.New("end must be after start")
	ErrInvalidMonth            = errors.New("month must be between 1 and 12")
)
