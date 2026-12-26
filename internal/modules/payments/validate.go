package payments

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (r CreateBillingProfileRequest) Validate() error {
	if r.StudentID == uuid.Nil {
		return errors.New("student_id is required")
	}
	return checkRate("default_rate_cents", r.DefaultRateCents)
}

func (r PatchBillingProfileRequest) Validate() error {
	if !r.DefaultRateCents.IsSet && !r.PreferredPaymentMethodID.IsSet {
		return errors.New("request must set at least one field")
	}
	if r.DefaultRateCents.IsSet {
		return checkRate("default_rate_cents", r.DefaultRateCents.Value)
	}
	return nil
}

func (z ZelleBody) Validate() error {
	if strings.TrimSpace(z.RecipientName) == "" {
		return errors.New("recipient_name is required")
	}
	if countSet(z.PhoneNumber != nil, z.Email != nil, z.Tag != nil) != 1 {
		return errors.New("zelle needs exactly one of phone_number, email or tag")
	}
	if err := checkNotBlank("phone_number", z.PhoneNumber); err != nil {
		return err
	}
	if err := checkNotBlank("email", z.Email); err != nil {
		return err
	}
	return checkNotBlank("tag", z.Tag)
}

func (r AddPaymentMethodRequest) Validate() error {
	if _, err := toDBTransactionMethod(r.Method); err != nil {
		return err
	}
	return checkMethodDetails(r.Zelle, r.PaypalHandle, r.VenmoUsername)
}

func (r UpdatePaymentMethodRequest) Validate() error {
	return checkMethodDetails(r.Zelle, r.PaypalHandle, r.VenmoUsername)
}

func (r RecordPaymentRequest) Validate() error {
	if r.StudentID == uuid.Nil {
		return errors.New("student_id is required")
	}
	if r.AmountCents <= 0 {
		return errors.New("amount_cents must be greater than 0")
	}
	if _, err := toDBTransactionMethod(r.Method); err != nil {
		return err
	}
	if r.Status != nil && *r.Status != PSPending && *r.Status != PSCleared {
		return errors.New("status must be pending or cleared")
	}
	return checkNotBlank("external_reference", r.ExternalReference)
}

func (r PatchPaymentRequest) Validate() error {
	if !r.AmountCents.IsSet && !r.Method.IsSet && !r.ExternalReference.IsSet && !r.ReceivedAt.IsSet {
		return errors.New("request must set at least one field")
	}
	if r.AmountCents.IsSet && r.AmountCents.ValueOr(0) <= 0 {
		return errors.New("amount_cents must be greater than 0")
	}
	if r.Method.IsSet {
		if _, err := toDBTransactionMethod(r.Method.ValueOr("")); err != nil {
			return err
		}
	}
	if r.ReceivedAt.IsSet && !r.ReceivedAt.IsPresent() {
		return errors.New("received_at must not be null")
	}
	return checkNotBlank("external_reference", r.ExternalReference.Value)
}

func (r AddChargeRequest) Validate() error {
	if r.StudentID == uuid.Nil {
		return errors.New("student_id is required")
	}
	if r.AmountCents <= 0 {
		return errors.New("amount_cents must be greater than 0")
	}
	if strings.TrimSpace(r.Description) == "" {
		return errors.New("description is required")
	}
	if _, err := toDBChargeSource(r.SourceType); err != nil {
		return err
	}
	if _, err := time.Parse(time.DateOnly, r.ChargeDate); err != nil {
		return errors.New("charge_date must look like 2027-03-31")
	}
	return nil
}

func (r ReplaceChargeRequest) Validate() error {
	if err := checkRate("amount_cents", r.AmountCents); err != nil {
		return err
	}
	if strings.TrimSpace(r.Description) == "" {
		return errors.New("description is required")
	}
	return nil
}

// checkRate allows 0, for students and lessons that are free
func checkRate(field string, cents *int64) error {
	if cents == nil {
		return fmt.Errorf("%s is required", field)
	}
	if *cents < 0 {
		return fmt.Errorf("%s must not be negative", field)
	}
	return nil
}

func checkMethodDetails(zelle *ZelleBody, paypalHandle *string, venmoUsername *string) error {
	if zelle != nil {
		if err := zelle.Validate(); err != nil {
			return err
		}
	}
	if err := checkNotBlank("paypal_handle", paypalHandle); err != nil {
		return err
	}
	return checkNotBlank("venmo_username", venmoUsername)
}

func checkNotBlank(field string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s must not be blank", field)
	}
	return nil
}
