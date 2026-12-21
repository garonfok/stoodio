package schedules

import "errors"

var (
	ErrScheduleNotFound   = errors.New("schedule not found")
	ErrLessonNotFound     = errors.New("lesson not found")
	ErrNoUpcomingLesson   = errors.New("no upcoming lesson")
	ErrOnlineLinkNotFound = errors.New("online link not found")
	ErrOnlineLinkExists   = errors.New("online link already exists")
	ErrAddressNotFound    = errors.New("address not found")
	ErrAddressExists      = errors.New("address already exists")
)
