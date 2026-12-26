package schedules

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var statePattern = regexp.MustCompile(`^[A-Z]{2}$`)

func (r CreateScheduleRequest) Validate() error {
	if r.StudentID == uuid.Nil {
		return errors.New("student_id is required")
	}
	if _, err := toDBDayOfWeek(r.DayOfWeek); err != nil {
		return err
	}
	if _, err := time.Parse("15:04", r.StartTime); err != nil {
		return errors.New("start_time must look like 16:30")
	}
	if err := checkTimezone(r.Timezone); err != nil {
		return err
	}
	if r.DurationMins != nil && *r.DurationMins <= 0 {
		return errors.New("duration_mins must be greater than 0")
	}
	if _, err := toDBLessonFormat(r.Format); err != nil {
		return err
	}
	if r.DefaultOnlineLink != nil {
		if err := checkLink("default_online_link", *r.DefaultOnlineLink); err != nil {
			return err
		}
	}
	if r.DefaultAddress != nil {
		return r.DefaultAddress.Validate()
	}
	return nil
}

func (r PatchScheduleRequest) Validate() error {
	if !r.DayOfWeek.IsSet && !r.StartTime.IsSet && !r.Timezone.IsSet && !r.DurationMins.IsSet && !r.Format.IsSet {
		return errors.New("request must set at least one field")
	}
	if r.DayOfWeek.IsSet {
		if _, err := toDBDayOfWeek(r.DayOfWeek.ValueOr("")); err != nil {
			return err
		}
	}
	if r.StartTime.IsSet {
		if _, err := time.Parse("15:04", r.StartTime.ValueOr("")); err != nil {
			return errors.New("start_time must look like 16:30")
		}
	}
	if r.Timezone.IsSet {
		if err := checkTimezone(r.Timezone.ValueOr("")); err != nil {
			return err
		}
	}
	if r.DurationMins.IsSet && r.DurationMins.ValueOr(0) <= 0 {
		return errors.New("duration_mins must be greater than 0")
	}
	if r.Format.IsSet {
		if _, err := toDBLessonFormat(r.Format.ValueOr("")); err != nil {
			return err
		}
	}
	return nil
}

func (r CreateLessonRequest) Validate() error {
	if r.StudentID == uuid.Nil {
		return errors.New("student_id is required")
	}
	if r.ScheduledDate.IsZero() {
		return errors.New("scheduled_date is required")
	}
	if err := checkTimezone(r.Timezone); err != nil {
		return err
	}
	if r.DurationMins != nil && *r.DurationMins <= 0 {
		return errors.New("duration_mins must be greater than 0")
	}
	if r.Status != nil {
		if _, err := toDBLessonStatus(*r.Status); err != nil {
			return err
		}
	}
	if _, err := toDBLessonFormat(r.Format); err != nil {
		return err
	}
	if r.OnlineLink != nil {
		if err := checkLink("online_link", *r.OnlineLink); err != nil {
			return err
		}
	}
	if r.Address != nil {
		return r.Address.Validate()
	}
	return nil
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

func (r RescheduleLessonRequest) Validate() error {
	if r.ScheduledDate.IsZero() {
		return errors.New("scheduled_date is required")
	}
	return nil
}

func (r CancelLessonRequest) Validate() error {
	return checkCancelledBy(r.CancelledBy)
}

func (r CancelFutureLessonsRequest) Validate() error {
	return checkCancelledBy(r.CancelledBy)
}

func (r ChangeLessonFormatRequest) Validate() error {
	_, err := toDBLessonFormat(r.Format)
	return err
}

func (r ChangeLessonDurationRequest) Validate() error {
	if r.DurationMins <= 0 {
		return errors.New("duration_mins must be greater than 0")
	}
	return nil
}

func (r UpdateLessonNotesRequest) Validate() error {
	if !r.Notes.IsSet {
		return errors.New("notes is required; send null to clear it")
	}
	if r.Notes.Value != nil && strings.TrimSpace(*r.Notes.Value) == "" {
		return errors.New("notes must not be blank; send null to clear it")
	}
	return nil
}

func (r SetOnlineLinkRequest) Validate() error {
	return checkLink("link", r.Link)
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
func checkLink(field string, link string) error {
	parsed, err := url.Parse(link)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return fmt.Errorf("%s must be a full link, e.g. https://zoom.us/j/123", field)
	}
	return nil
}

func checkCancelledBy(cancelledBy CancelledBy) error {
	if cancelledBy != CancelledByStudent && cancelledBy != CancelledByTeacher {
		return errors.New("cancelled_by must be student or teacher")
	}
	return nil
}
