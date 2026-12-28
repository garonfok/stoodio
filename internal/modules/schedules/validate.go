package schedules

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var errNoFields = errors.New("request must set at least one field")

var statePattern = regexp.MustCompile(`^[A-Z]{2}$`)

// cmp.Or returns the first error, or nil if there are none

func (r CreateScheduleRequest) Validate() error {
	return cmp.Or(
		checkStudentID(r.StudentID),
		checkDayOfWeek(r.DayOfWeek),
		checkStartTime(r.StartTime),
		checkTimezone(r.Timezone),
		checkIfSent(r.DurationMins, checkDuration),
		checkLessonFormat(r.Format),
		checkIfSent(r.StartsOn, checkStartsOn),
		checkLink("default_online_link", r.DefaultOnlineLink),
		checkIfSent(r.DefaultAddress, AddressBody.Validate),
	)
}

func (r PatchScheduleRequest) Validate() error {
	if r == (PatchScheduleRequest{}) {
		return errNoFields
	}
	return cmp.Or(
		r.DayOfWeek.Check(checkDayOfWeek),
		r.StartTime.Check(checkStartTime),
		r.Timezone.Check(checkTimezone),
		r.DurationMins.Check(checkDuration),
		r.Format.Check(checkLessonFormat),
	)
}

func (r CreateLessonRequest) Validate() error {
	return cmp.Or(
		checkStudentID(r.StudentID),
		checkScheduledDate(r.ScheduledDate),
		checkTimezone(r.Timezone),
		checkIfSent(r.DurationMins, checkDuration),
		checkLessonFormat(r.Format),
		checkLink("online_link", r.OnlineLink),
		checkIfSent(r.Address, AddressBody.Validate),
	)
}

func (r PatchLessonRequest) Validate() error {
	if r == (PatchLessonRequest{}) || r == (PatchLessonRequest{IncludeFuture: true}) {
		return errNoFields
	}
	return cmp.Or(
		r.ScheduledDate.Check(checkScheduledDate),
		r.DurationMins.Check(checkDuration),
		r.Format.Check(checkLessonFormat),
		checkIfSent(r.Notes.Value, checkNotes),
		r.OnlineLink.Check(func(link string) error { return checkLink("online_link", &link) }),
		r.Address.Check(AddressBody.Validate),
	)
}

func (r CreateLessonsForMonthRequest) Validate() error {
	if r.Year < 2000 || r.Year > 2100 {
		return errors.New("year must be between 2000 and 2100")
	}
	if r.Month < 1 || r.Month > 12 {
		return ErrInvalidMonth
	}
	return nil
}

func (r CancelLessonRequest) Validate() error {
	return checkCancelledBy(r.CancelledBy)
}

func (r CancelFutureLessonsRequest) Validate() error {
	return checkCancelledBy(r.CancelledBy)
}

func (r SetOnlineLinkRequest) Validate() error {
	return checkLink("link", &r.Link)
}

func (a AddressBody) Validate() error {
	if strings.TrimSpace(a.Line1) == "" {
		return errors.New("line_1 is required")
	}
	if strings.TrimSpace(a.Locality) == "" {
		return errors.New("locality is required")
	}
	if !statePattern.MatchString(a.AdministrativeArea) {
		return errors.New("administrative_area must be a two-letter state code, e.g. CA")
	}
	return nil
}

// checkIfSent runs check unless value is nil
func checkIfSent[T any](value *T, check func(T) error) error {
	if value == nil {
		return nil
	}
	return check(*value)
}

func checkStudentID(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("student_id is required")
	}
	return nil
}

func checkDayOfWeek(day DayOfWeek) error {
	if _, ok := weekdays[day]; !ok {
		return fmt.Errorf("unknown day of week: %q", day)
	}
	return nil
}

func checkStartTime(startTime string) error {
	if _, err := time.Parse("15:04", startTime); err != nil {
		return errors.New("start_time must look like 16:30")
	}
	return nil
}

func checkStartsOn(date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return errors.New("starts_on must look like 2027-01-06")
	}
	return nil
}

func checkScheduledDate(date time.Time) error {
	if date.IsZero() {
		return errors.New("scheduled_date is required")
	}
	return nil
}

func checkDuration(mins int32) error {
	if mins <= 0 {
		return errors.New("duration_mins must be greater than 0")
	}
	return nil
}

func checkNotes(notes string) error {
	if strings.TrimSpace(notes) == "" {
		return errors.New("notes must not be blank; send null to clear it")
	}
	return nil
}

func checkLessonFormat(format LessonFormat) error {
	switch format {
	case FormatInPerson, FormatOnline:
		return nil
	default:
		return fmt.Errorf("unknown lesson format: %q", format)
	}
}

func checkCancelledBy(cancelledBy CancelledBy) error {
	switch cancelledBy {
	case CancelledByStudent, CancelledByTeacher:
		return nil
	default:
		return errors.New("cancelled_by must be student or teacher")
	}
}

// checkTimezone rejects "" and "Local" itself, because time.LoadLocation
// accepts them as UTC and the server's own timezone
func checkTimezone(timezone string) error {
	if timezone == "" || timezone == "Local" {
		return errors.New("timezone is required, e.g. America/Los_Angeles")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return errors.New("timezone must be a valid name, e.g. America/Los_Angeles")
	}
	return nil
}

// checkLink only allows web links, so the UI can safely open them
func checkLink(field string, link *string) error {
	if link == nil {
		return nil
	}
	parsed, err := url.Parse(*link)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return fmt.Errorf("%s must be a full link, e.g. https://zoom.us/j/123", field)
	}
	return nil
}
