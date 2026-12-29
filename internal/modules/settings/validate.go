package settings

import (
	"cmp"
	"errors"
	"regexp"
	"strings"
	"time"
)

var statePattern = regexp.MustCompile(`^[A-Z]{2}$`)

// Validate treats null as an empty value, and only the default rate and the
// studio's address can be cleared
func (r PatchSettingsRequest) Validate() error {
	if r == (PatchSettingsRequest{}) {
		return errors.New("request must set at least one field")
	}
	var badAddress error
	if r.StudioAddress.Value != nil {
		badAddress = r.StudioAddress.Value.Validate()
	}
	return cmp.Or(
		r.Timezone.Check(checkTimezone),
		r.DefaultDurationMins.Check(checkDuration),
		r.DefaultRateCents.Check(checkRate),
		badAddress,
	)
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

func checkDuration(mins int32) error {
	if mins <= 0 {
		return errors.New("default_duration_mins must be greater than 0")
	}
	return nil
}

// checkRate allows 0, for a studio that's free
func checkRate(cents int64) error {
	if cents < 0 {
		return errors.New("default_rate_cents must not be negative")
	}
	return nil
}
