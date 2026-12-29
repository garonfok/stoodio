package students

import (
	"api/internal/platform/optional"
	"cmp"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxNameLen       = 100
	maxInstrumentLen = 100
	maxEmailLen      = 254
)

var errNoFields = errors.New("request must set at least one field")

var phonePattern = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)

func checkRequired(field, value string, max int) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	if utf8.RuneCountInString(value) > max {
		return fmt.Errorf("%s must be at most %d characters", field, max)
	}
	return nil
}

func checkNullable(field string, value *string, max int) error {
	if value == nil {
		return nil
	}
	if strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s must not be blank; send null to clear it", field)
	}
	if utf8.RuneCountInString(*value) > max {
		return fmt.Errorf("%s must be at most %d characters", field, max)
	}
	return nil
}

func checkEmail(value *string) error {
	if value == nil {
		return nil
	}
	if err := checkNullable("email", value, maxEmailLen); err != nil {
		return err
	}
	parsed, err := mail.ParseAddress(*value)
	if err != nil || parsed.Address != *value {
		return errors.New("email must be a valid email")
	}
	return nil
}

func checkNotes(value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return errors.New("notes must not be blank; send null to clear them")
	}
	return nil
}

func checkPhone(value *string) error {
	if value != nil && !phonePattern.MatchString(*value) {
		return errors.New("phone_number must be in E.164 format, e.g. +14155550119")
	}
	return nil
}

// checkRequiredOptional is for updating a required field: it can be left out,
// but not cleared
func checkRequiredOptional(field string, o optional.Optional[string], max int) error {
	if !o.IsSet {
		return nil
	}
	if o.Value == nil {
		return fmt.Errorf("%s must not be null", field)
	}
	return checkRequired(field, *o.Value, max)
}

// cmp.Or returns the first error, or nil if there are none

func (r CreateStudentRequest) Validate() error {
	return cmp.Or(
		checkRequired("first_name", r.FirstName, maxNameLen),
		checkRequired("instrument", r.Instrument, maxInstrumentLen),
		checkNullable("last_name", r.LastName, maxNameLen),
		checkEmail(r.Email),
		checkPhone(r.PhoneNumber),
		checkNotes(r.Notes),
	)
}

func (r PatchStudentRequest) Validate() error {
	if r == (PatchStudentRequest{}) {
		return errNoFields
	}
	return cmp.Or(
		checkRequiredOptional("first_name", r.FirstName, maxNameLen),
		checkRequiredOptional("instrument", r.Instrument, maxInstrumentLen),
		checkNullable("last_name", r.LastName.Value, maxNameLen),
		checkEmail(r.Email.Value),
		checkPhone(r.PhoneNumber.Value),
		checkNotes(r.Notes.Value),
	)
}

func (r CreateParentRequest) Validate() error {
	var noContact error
	if r.Email == nil && r.PhoneNumber == nil {
		noContact = errors.New("a parent must have an email or a phone_number")
	}
	return cmp.Or(
		checkRequired("first_name", r.FirstName, maxNameLen),
		checkNullable("last_name", r.LastName, maxNameLen),
		checkEmail(r.Email),
		checkPhone(r.PhoneNumber),
		noContact,
	)
}

func (r PatchParentRequest) Validate() error {
	if r == (PatchParentRequest{}) {
		return errNoFields
	}
	return cmp.Or(
		checkRequiredOptional("first_name", r.FirstName, maxNameLen),
		checkNullable("last_name", r.LastName.Value, maxNameLen),
		checkEmail(r.Email.Value),
		checkPhone(r.PhoneNumber.Value),
	)
}

func (r SetParentOrderRequest) Validate() error {
	if len(r.ParentIDs) == 0 {
		return errors.New("parent_ids is required")
	}
	return nil
}

func (r SetStatusRequest) Validate() error {
	if r.IsActive == nil {
		return errors.New("is_active is required")
	}
	return nil
}
