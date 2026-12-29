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
	PSBounced  PaymentStatus = "bounced" // or a request that was declined
	PSRefunded PaymentStatus = "refunded"
)

type ChargeSource string

const (
	CSLesson           ChargeSource = "lesson_occurrence"
	CSLateFee          ChargeSource = "late_fee"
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

// BillingProfileSummary is a profile with the way the student usually pays
type BillingProfileSummary struct {
	Profile         BillingProfile
	PreferredMethod *PaymentMethod
}

// Payment is money received from a student, or a request for it that isn't paid
// yet. It's voided if it was recorded by mistake, which is different from giving
// the money back (refunded)
type Payment struct {
	ID                uuid.UUID
	StudentID         uuid.UUID
	AmountCents       int64
	Method            TransactionMethod
	Status            PaymentStatus
	ExternalReference *string
	ReceivedAt        time.Time // when it was sent, for a request that isn't paid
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
	StudentID uuid.UUID
	Totals    LedgerTotals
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
	Status            PaymentStatus
	ExternalReference *string
	ReceivedAt        time.Time
	SettledAt         *time.Time
}

type UpdatePaymentInput struct {
	ID                uuid.UUID
	AmountCents       optional.Optional[int64]
	Method            optional.Optional[TransactionMethod]
	Status            optional.Optional[PaymentStatus]
	ExternalReference optional.Optional[string] // null clears it
	ReceivedAt        optional.Optional[time.Time]
}

type CreateChargeInput struct {
	StudentID   uuid.UUID
	AmountCents int64
	Description string
	SourceType  ChargeSource
	SourceID    string
	ChargeDate  time.Time // for a lesson, its date in the lesson's timezone
}

// AccountBalance is what a student owes. It's negative if they've paid ahead
type AccountBalance struct {
	StudentID    uuid.UUID
	BalanceCents int64
	Totals       LedgerTotals
	Unpaid       []UnpaidCharge // oldest first, and adds up to BalanceCents
	LastPayment  *Payment
}

// UnpaidCharge is a charge that payments haven't covered, or not all of it
type UnpaidCharge struct {
	Charge      Charge
	UnpaidCents int64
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

// ---------------------------------------------------------------------------
// HTTP requests and responses (handler only)
// Money is in cents, and charge dates travel as "2006-01-02" strings
// ---------------------------------------------------------------------------

type CreateBillingProfileRequest struct {
	StudentID        uuid.UUID `json:"student_id"`
	DefaultRateCents *int64    `json:"default_rate_cents"` // a pointer, so leaving it out isn't a free student
}

type MissingBillingProfilesResponse struct {
	StudentIDs []uuid.UUID `json:"student_ids"`
}

type PatchBillingProfileRequest struct {
	DefaultRateCents         optional.Optional[int64]     `json:"default_rate_cents"`
	PreferredPaymentMethodID optional.Optional[uuid.UUID] `json:"preferred_payment_method_id"`
}

type BillingProfileResponse struct {
	ID                       uuid.UUID  `json:"id"`
	StudentID                uuid.UUID  `json:"student_id"`
	DefaultRateCents         int64      `json:"default_rate_cents"`
	PreferredPaymentMethodID *uuid.UUID `json:"preferred_payment_method_id"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

type BillingProfileSummaryResponse struct {
	BillingProfileResponse
	PreferredPaymentMethod *PaymentMethodResponse `json:"preferred_payment_method"`
}

type ZelleBody struct {
	RecipientName string  `json:"recipient_name"`
	PhoneNumber   *string `json:"phone_number"`
	Email         *string `json:"email"`
	Tag           *string `json:"tag"`
}

type AddPaymentMethodRequest struct {
	Method        TransactionMethod `json:"method"`
	Zelle         *ZelleBody        `json:"zelle"`
	PaypalHandle  *string           `json:"paypal_handle"`
	VenmoUsername *string           `json:"venmo_username"`
}

type UpdatePaymentMethodRequest struct {
	Zelle         *ZelleBody `json:"zelle"`
	PaypalHandle  *string    `json:"paypal_handle"`
	VenmoUsername *string    `json:"venmo_username"`
}

type PaymentMethodResponse struct {
	ID               uuid.UUID         `json:"id"`
	BillingProfileID uuid.UUID         `json:"billing_profile_id"`
	Method           TransactionMethod `json:"method"`
	IsPreferred      bool              `json:"is_preferred"`
	Zelle            *ZelleBody        `json:"zelle"`
	PaypalHandle     *string           `json:"paypal_handle"`
	VenmoUsername    *string           `json:"venmo_username"`
	CreatedAt        time.Time         `json:"created_at"`
}

type RecordPaymentRequest struct {
	StudentID         uuid.UUID         `json:"student_id"`
	AmountCents       int64             `json:"amount_cents"`
	Method            TransactionMethod `json:"method"`
	Status            *PaymentStatus    `json:"status"`
	ExternalReference *string           `json:"external_reference"`
	ReceivedAt        *time.Time        `json:"received_at"`
}

type PatchPaymentRequest struct {
	AmountCents       optional.Optional[int64]             `json:"amount_cents"`
	Method            optional.Optional[TransactionMethod] `json:"method"`
	Status            optional.Optional[PaymentStatus]     `json:"status"`
	ExternalReference optional.Optional[string]            `json:"external_reference"`
	ReceivedAt        optional.Optional[time.Time]         `json:"received_at"`
}

type PaymentResponse struct {
	ID                uuid.UUID         `json:"id"`
	StudentID         uuid.UUID         `json:"student_id"`
	AmountCents       int64             `json:"amount_cents"`
	Method            TransactionMethod `json:"method"`
	Status            PaymentStatus     `json:"status"`
	ExternalReference *string           `json:"external_reference"`
	ReceivedAt        time.Time         `json:"received_at"`
	SettledAt         *time.Time        `json:"settled_at"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	VoidedAt          *time.Time        `json:"voided_at"`
}

type ReceivedResponse struct {
	ReceivedCents int64 `json:"received_cents"`
}

type AddChargeRequest struct {
	StudentID   uuid.UUID    `json:"student_id"`
	AmountCents int64        `json:"amount_cents"`
	Description string       `json:"description"`
	SourceType  ChargeSource `json:"source_type"`
	ChargeDate  string       `json:"charge_date"`
}

type ReplaceChargeRequest struct {
	AmountCents *int64 `json:"amount_cents"` // a pointer, so leaving it out isn't a free lesson
	Description string `json:"description"`
}

type ChargeResponse struct {
	ID          uuid.UUID    `json:"id"`
	StudentID   uuid.UUID    `json:"student_id"`
	AmountCents int64        `json:"amount_cents"`
	Description string       `json:"description"`
	SourceType  ChargeSource `json:"source_type"`
	SourceID    string       `json:"source_id"`
	ChargeDate  string       `json:"charge_date"`
	CreatedAt   time.Time    `json:"created_at"`
	VoidedAt    *time.Time   `json:"voided_at"`
}

type AccountBalanceResponse struct {
	StudentID     uuid.UUID              `json:"student_id"`
	BalanceCents  int64                  `json:"balance_cents"`
	ChargedCents  int64                  `json:"charged_cents"`
	PendingCents  int64                  `json:"pending_cents"`
	ClearedCents  int64                  `json:"cleared_cents"`
	BouncedCents  int64                  `json:"bounced_cents"`
	RefundedCents int64                  `json:"refunded_cents"`
	Unpaid        []UnpaidChargeResponse `json:"unpaid"`
	LastPayment   *PaymentResponse       `json:"last_payment"`
}

type UnpaidChargeResponse struct {
	ChargeResponse
	UnpaidCents int64 `json:"unpaid_cents"`
}
