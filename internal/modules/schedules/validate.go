package schedules

import (
	"errors"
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
	if r.DefaultOnlineLink != nil && strings.TrimSpace(*r.DefaultOnlineLink) == "" {
		return errors.New("default_online_link must not be blank")
	}
	if r.DefaultAddress != nil {
		return r.DefaultAddress.Validate()
	}
	return nil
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
