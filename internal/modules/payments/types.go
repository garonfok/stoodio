package payments

import (
	"api/internal/platform/optional"
	"time"

	"github.com/google/uuid"
)

// All money is in whole cents: 7050 is $70.50

type TransactionMethod string

const (
	TMCash   TransactionMethod = "cash"
	TMCheck  TransactionMethod = "check"
	TMZelle  TransactionMethod = "zelle"
	TMPaypal TransactionMethod = "paypal"
	TMVenmo  TransactionMethod = "venmo"
)

type PaymentStatus string

const (
	PSPending  PaymentStatus = "pending"
	PSCleared  PaymentStatus = "cleared"
	PSBounced  PaymentStatus = "bounced"
	PSRefunded PaymentStatus = "refunded"
)

type ChargeSource string

const (
	CSLesson           ChargeSource = "lesson_occurrence"
	CSLateFee          ChargeSource = "late_fee"
	CSMonthlyRetainer  ChargeSource = "monthly_retainer"
	CSManualAdjustment ChargeSource = "manual_adjustment"
)

type BillingProfile struct {
	ID                       uuid.UUID
	StudentID                uuid.UUID
	DefaultRateCents         int64 // per lesson
	PreferredPaymentMethodID *uuid.UUID
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

// PaymentMethod is a way a student pays. Only the details for its own Method
// are set, and cash and check have none
type PaymentMethod struct {
	ID               uuid.UUID
	BillingProfileID uuid.UUID
	Method           TransactionMethod
	IsPreferred      bool
	Zelle            *ZelleDetails
	PaypalHandle     *string
	VenmoUsername    *string
	CreatedAt        time.Time
}

// ZelleDetails has exactly one of PhoneNumber, Email and Tag
type ZelleDetails struct {
	RecipientName string
	PhoneNumber   *string
	Email         *string
	Tag           *string
}

// Payment is money received from a student. It's voided if it was recorded by
// mistake, which is different from giving the money back (refunded)
type Payment struct {
	ID                uuid.UUID
	IdempotencyKey    uuid.UUID
	StudentID         uuid.UUID
	AmountCents       int64
	Method            TransactionMethod
	Status            PaymentStatus
	ExternalReference *string
	ReceivedAt        time.Time
	SettledAt         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	VoidedAt          *time.Time
}

// Charge is money a student owes. It counts toward the balance until it's voided
type Charge struct {
	ID          uuid.UUID
	StudentID   uuid.UUID
	AmountCents int64
	Description string
	SourceType  ChargeSource
	SourceID    string
	ChargeDate  time.Time // the day it's for, not when it was created; only the date is meaningful
	CreatedAt   time.Time
	VoidedAt    *time.Time
}

// LedgerTotals adds up a student's charges, and their payments by status. It
// leaves out anything voided
type LedgerTotals struct {
	ChargedCents  int64
	PendingCents  int64
	ClearedCents  int64
	BouncedCents  int64
	RefundedCents int64
}

type StudentLedgerTotals struct {
	StudentID        uuid.UUID
	BillingProfileID *uuid.UUID // nil if the student has no billing profile
	Totals           LedgerTotals
}

type CreateBillingProfileInput struct {
	StudentID        uuid.UUID
	DefaultRateCents int64
}

type UpdateBillingProfileInput struct {
	ID                       uuid.UUID
	DefaultRateCents         optional.Optional[int64]
	PreferredPaymentMethodID optional.Optional[uuid.UUID] // null clears it
}

type CreatePaymentInput struct {
	IdempotencyKey    uuid.UUID
	StudentID         uuid.UUID
	AmountCents       int64
	Method            TransactionMethod
	Status            *PaymentStatus // nil means pending
	ExternalReference *string
	ReceivedAt        *time.Time // nil means now
	SettledAt         *time.Time
}

type UpdatePaymentInput struct {
	ID                uuid.UUID
	AmountCents       optional.Optional[int64]
	Method            optional.Optional[TransactionMethod]
	ExternalReference optional.Optional[string] // null clears it
	ReceivedAt        optional.Optional[time.Time]
}

// SetPaymentStatusInput only applies if the payment's status is still From and
// it isn't voided
type SetPaymentStatusInput struct {
	ID        uuid.UUID
	From      PaymentStatus
	To        PaymentStatus
	SettledAt *time.Time
}

type CreateChargeInput struct {
	StudentID   uuid.UUID
	AmountCents int64
	Description string
	SourceType  ChargeSource
	SourceID    string
	ChargeDate  time.Time // for a lesson, its date in the schedule's timezone
}

// AccountBalance is what a student owes. It's negative if they've paid ahead
type AccountBalance struct {
	StudentID    uuid.UUID
	BalanceCents int64
	Totals       LedgerTotals
}

// AddPaymentMethodInput needs the details for its Method: Zelle, PaypalHandle or
// VenmoUsername. Cash and check have none
type AddPaymentMethodInput struct {
	BillingProfileID uuid.UUID
	Method           TransactionMethod
	Zelle            *ZelleDetails
	PaypalHandle     *string
	VenmoUsername    *string
}

// UpdatePaymentMethodInput replaces a method's details. Set only the one that
// matches the method
type UpdatePaymentMethodInput struct {
	ID            uuid.UUID
	Zelle         *ZelleDetails
	PaypalHandle  *string
	VenmoUsername *string
}

type RecordPaymentInput struct {
	IdempotencyKey    uuid.UUID
	StudentID         uuid.UUID
	AmountCents       int64
	Method            TransactionMethod
	Status            *PaymentStatus // pending or cleared; nil lets the service decide
	ExternalReference *string
	ReceivedAt        *time.Time // nil means now
}

// AddChargeInput is for anything except a lesson, such as a late fee or books
type AddChargeInput struct {
	IdempotencyKey uuid.UUID
	StudentID      uuid.UUID
	AmountCents    int64
	Description    string
	SourceType     ChargeSource
	ChargeDate     time.Time
}

// ReplaceChargeInput changes what a charge costs, for a discount or a free lesson
type ReplaceChargeInput struct {
	ID          uuid.UUID
	AmountCents int64
	Description string
}

type ChargeLessonInput struct {
	LessonID   int64
	StudentID  uuid.UUID
	LessonDate time.Time // in the schedule's timezone
}
