package students

import (
	"api/internal/platform/optional"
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

func checkEmail(field string, value *string) error {
	if err := checkNullable(field, value, maxEmailLen); err != nil {
		return err
	}
	if value == nil {
		return nil
	}
	parsed, err := mail.ParseAddress(*value)
	if err != nil || parsed.Address != *value {
		return fmt.Errorf("%s must be a valid email", field)
	}
	return nil
}

func checkPhone(field string, value *string) error {
	if value == nil {
		return nil
	}
	if !phonePattern.MatchString(*value) {
		return fmt.Errorf("%s must be in E.164 format, e.g. +14155550119", field)
	}
	return nil
}

func checkRequiredOptional(field string, o optional.Optional[string], max int) error {
	if !o.IsSet {
		return nil
	}
	if o.Value == nil {
		return fmt.Errorf("%s must not be null", field)
	}
	return checkRequired(field, *o.Value, max)
}

func checkNullableOptional(field string, o optional.Optional[string], max int) error {
	if !o.IsSet {
		return nil
	}
	return checkNullable(field, o.Value, max)
}

func (r CreateStudentRequest) Validate() error {
	if err := checkRequired("first_name", r.FirstName, maxNameLen); err != nil {
		return err
	}
	if err := checkRequired("instrument", r.Instrument, maxInstrumentLen); err != nil {
		return err
	}
	if err := checkNullable("last_name", r.LastName, maxNameLen); err != nil {
		return err
	}
	return checkEmail("email", r.Email)
}

func (r CreateParentRequest) Validate() error {
	if err := checkRequired("first_name", r.FirstName, maxNameLen); err != nil {
		return err
	}
	if err := checkNullable("last_name", r.LastName, maxNameLen); err != nil {
		return err
	}
	if err := checkEmail("email", r.Email); err != nil {
		return err
	}
	if err := checkPhone("phone_number", r.PhoneNumber); err != nil {
		return err
	}

	if r.Email == nil && r.PhoneNumber == nil {
		return errors.New("a parent must have an email or a phone_number")
	}
	return nil
}

func (r CreateStudentStatusRequest) Validate() error {
	if r.IsActive == nil {
		return errors.New("is_active is required")
	}
	return nil
}

func (r PatchStudentRequest) Validate() error {
	if !r.FirstName.IsSet && !r.LastName.IsSet && !r.Instrument.IsSet && !r.Email.IsSet {
		return errors.New("request must set at least one field")
	}
	if err := checkRequiredOptional("first_name", r.FirstName, maxNameLen); err != nil {
		return err
	}
	if err := checkRequiredOptional("instrument", r.Instrument, maxInstrumentLen); err != nil {
		return err
	}
	if err := checkNullableOptional("last_name", r.LastName, maxNameLen); err != nil {
		return err
	}
	if r.Email.IsSet {
		if err := checkEmail("email", r.Email.Value); err != nil {
			return err
		}
	}
	return nil
}

func (r PatchParentRequest) Validate() error {
	if !r.FirstName.IsSet && !r.LastName.IsSet && !r.Email.IsSet && !r.PhoneNumber.IsSet {
		return errors.New("request must set at least one field")
	}
	if err := checkRequiredOptional("first_name", r.FirstName, maxNameLen); err != nil {
		return err
	}
	if err := checkNullableOptional("last_name", r.LastName, maxNameLen); err != nil {
		return err
	}
	if r.Email.IsSet {
		if err := checkEmail("email", r.Email.Value); err != nil {
			return err
		}
	}
	if r.PhoneNumber.IsSet {
		if err := checkPhone("phone_number", r.PhoneNumber.Value); err != nil {
			return err
		}
	}
	return nil
}
