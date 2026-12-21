package schedules

import (
	schedules "api/internal/modules/schedules/db"
	"fmt"
)

// Domain values are spelled the same as the database enums. Reading from the
// database, a plain conversion is safe because Postgres only stores valid
// values. Writing, these check the value first so a bad one fails here with a
// clear error instead of in Postgres.

func toDBDayOfWeek(day DayOfWeek) (schedules.SchedulesDayOfWeek, error) {
	switch day {
	case DaySun, DayMon, DayTue, DayWed, DayThu, DayFri, DaySat:
		return schedules.SchedulesDayOfWeek(day), nil
	default:
		return "", fmt.Errorf("unknown day of week: %q", day)
	}
}

func toDBLessonFormat(format LessonFormat) (schedules.SchedulesLessonFormat, error) {
	switch format {
	case FormatInPerson, FormatOnline:
		return schedules.SchedulesLessonFormat(format), nil
	default:
		return "", fmt.Errorf("unknown lesson format: %q", format)
	}
}

func toDBLessonStatus(status LessonStatus) (schedules.SchedulesLessonStatus, error) {
	switch status {
	case LSScheduled, LSCompleted, LSCancelledByStudent, LSCancelledByTeacher, LSNoShow:
		return schedules.SchedulesLessonStatus(status), nil
	default:
		return "", fmt.Errorf("unknown lesson status: %q", status)
	}
}
