package payments

import (
	"cmp"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var errNoFields = errors.New("request must set at least one field")

// cmp.Or returns the first error, or nil if there are none

func (r CreateBillingProfileRequest) Validate() error {
	return cmp.Or(
		checkStudentID(r.StudentID),
		checkRate("default_rate_cents", r.DefaultRateCents),
	)
}

func (r PatchBillingProfileRequest) Validate() error {
	if r == (PatchBillingProfileRequest{}) {
		return errNoFields
	}
	if r.DefaultRateCents.IsSet {
		return checkRate("default_rate_cents", r.DefaultRateCents.Value)
	}
	return nil
}

func (r AddPaymentMethodRequest) Validate() error {
	return cmp.Or(
		checkTransactionMethod(r.Method),
		checkMethodDetails(r.Zelle, r.PaypalHandle, r.VenmoUsername),
	)
}

func (r UpdatePaymentMethodRequest) Validate() error {
	return checkMethodDetails(r.Zelle, r.PaypalHandle, r.VenmoUsername)
}

func (z ZelleBody) Validate() error {
	if strings.TrimSpace(z.RecipientName) == "" {
		return errors.New("recipient_name is required")
	}
	if countSet(z.PhoneNumber != nil, z.Email != nil, z.Tag != nil) != 1 {
		return errors.New("zelle needs exactly one of phone_number, email or tag")
	}
	return cmp.Or(
		checkNotBlank("phone_number", z.PhoneNumber),
		checkNotBlank("email", z.Email),
		checkNotBlank("tag", z.Tag),
	)
}

func (r RecordPaymentRequest) Validate() error {
	var badStatus error
	if r.Status != nil && *r.Status != PSPending && *r.Status != PSCleared {
		badStatus = errors.New("status must be pending or cleared")
	}
	return cmp.Or(
		checkStudentID(r.StudentID),
		checkAmount(r.AmountCents),
		checkTransactionMethod(r.Method),
		badStatus,
		checkNotBlank("external_reference", r.ExternalReference),
	)
}

func (r PatchPaymentRequest) Validate() error {
	if r == (PatchPaymentRequest{}) {
		return errNoFields
	}
	var noReceivedAt error
	if r.ReceivedAt.IsSet && r.ReceivedAt.Value == nil {
		noReceivedAt = errors.New("received_at must not be null")
	}
	return cmp.Or(
		r.AmountCents.Check(checkAmount),
		r.Method.Check(checkTransactionMethod),
		r.Status.Check(checkPaymentStatus),
		noReceivedAt,
		checkNotBlank("external_reference", r.ExternalReference.Value),
	)
}

func (r AddChargeRequest) Validate() error {
	return cmp.Or(
		checkStudentID(r.StudentID),
		checkAmount(r.AmountCents),
		checkDescription(r.Description),
		checkChargeSource(r.SourceType),
		checkChargeDate(r.ChargeDate),
	)
}

func (r ReplaceChargeRequest) Validate() error {
	return cmp.Or(
		checkRate("amount_cents", r.AmountCents),
		checkDescription(r.Description),
	)
}

func checkStudentID(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("student_id is required")
	}
	return nil
}

func checkAmount(cents int64) error {
	if cents <= 0 {
		return errors.New("amount_cents must be greater than 0")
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

func checkDescription(description string) error {
	if strings.TrimSpace(description) == "" {
		return errors.New("description is required")
	}
	return nil
}

func checkChargeDate(date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return errors.New("charge_date must look like 2027-03-31")
	}
	return nil
}

func checkTransactionMethod(method TransactionMethod) error {
	switch method {
	case TMCash, TMCheck, TMZelle, TMPaypal, TMVenmo:
		return nil
	default:
		return fmt.Errorf("unknown payment method: %q", method)
	}
}

func checkPaymentStatus(status PaymentStatus) error {
	switch status {
	case PSPending, PSCleared, PSBounced, PSRefunded:
		return nil
	default:
		return fmt.Errorf("unknown payment status: %q", status)
	}
}

func checkChargeSource(source ChargeSource) error {
	switch source {
	case CSLesson, CSLateFee, CSManualAdjustment:
		return nil
	default:
		return fmt.Errorf("unknown charge source: %q", source)
	}
}

func checkMethodDetails(zelle *ZelleBody, paypalHandle *string, venmoUsername *string) error {
	if zelle != nil {
		if err := zelle.Validate(); err != nil {
			return err
		}
	}
	return cmp.Or(
		checkNotBlank("paypal_handle", paypalHandle),
		checkNotBlank("venmo_username", venmoUsername),
	)
}

func checkNotBlank(field string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s must not be blank", field)
	}
	return nil
}
