package payments

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionMethod string

const (
	TMCash   TransactionMethod = "cash"
	TMCheck  TransactionMethod = "check"
	TMZelle  TransactionMethod = "zelle"
	TMPaypal TransactionMethod = "paypal"
	TMVenmo  TransactionMethod = "venmo"
)

type CreateBillingProfileRequest struct {
	StudentId                  uuid.UUID         `json:"student_id"`
	DefaultRate                decimal.Decimal   `json:"default_rate"`
	PreferredTransactionMethod TransactionMethod `json:"preferred_transaction_method"`
}

type CreateBillingProfileResponse struct {
	StudentId                  uuid.UUID         `json:"student_id"`
	DefaultRate                decimal.Decimal   `json:"default_rate"`
	PreferredTransactionMethod TransactionMethod `json:"preferred_transaction_method"`
	AccountBalance             decimal.Decimal   `json:"account_balance"`
	UpdatedAt                  time.Time         `json:"updated_at"`
}

type CreateBillingProfileInput struct {
	StudentId                  uuid.UUID
	DefaultRate                decimal.Decimal
	PreferredTransactionMethod TransactionMethod
}

type BillingProfile struct {
	StudentId                  uuid.UUID
	DefaultRate                decimal.Decimal
	PreferredTransactionMethod TransactionMethod
	AccountBalance             decimal.Decimal
	UpdatedAt                  time.Time
}

type CreatePaymentLogRequest struct {
	StudentID          uuid.UUID         `json:"student_id"`
	LessonOccurrenceID int32             `json:"lesson_ocurrence_id"`
	Amount             decimal.Decimal   `json:"amount"`
	TransactionMethod  TransactionMethod `json:"transaction_method"`
	IsPaid             bool              `json:"is_paid"`
}

type CreatePaymentLogResponse struct {
	ID                 int32             `json:"id"`
	StudentID          uuid.UUID         `json:"student_id"`
	LessonOccurrenceID int32             `json:"lesson_ocurrence_id"`
	Amount             decimal.Decimal   `json:"amount"`
	TransactionMethod  TransactionMethod `json:"transaction_method"`
	IsPaid             bool              `json:"is_paid"`
	CreatedAt          time.Time         `json:"created_at"`
}

type CreatePaymentLogInput struct {
	StudentID          uuid.UUID
	LessonOccurrenceID int32
	Amount             decimal.Decimal
	TransactionMethod  TransactionMethod
	IsPaid             bool
}

type PaymentLog struct {
	ID                 int32
	StudentID          uuid.UUID
	LessonOccurrenceID int32
	Amount             decimal.Decimal
	TransactionMethod  TransactionMethod
	IsPaid             bool
	CreatedAt          time.Time
}

type PatchBillingProfileRequest struct {
	DefaultRate                *decimal.Decimal   `json:"default_rate"`
	PreferredTransactionMethod *TransactionMethod `json:"preferred_transaction_method"`
	PaymentDetails             *[]byte            `json:"payment_details"`
	AccountBalance             *decimal.Decimal   `json:"account_balance"`
	StudentID                  *uuid.UUID         `json:"student_id"`
}

type PatchBillingProfileResponse struct {
	DefaultRate                decimal.Decimal   `json:"default_rate"`
	PreferredTransactionMethod TransactionMethod `json:"preferred_transaction_method"`
	PaymentDetails             []byte            `json:"payment_details"`
	AccountBalance             decimal.Decimal   `json:"account_balance"`
	StudentID                  uuid.UUID         `json:"student_id"`
}

type PatchBillingProfileInput struct{}

type PatchPaymentLogRequest struct{}

type PatchPaymentLogResponse struct{}

type PatchPaymentLogInput struct{}
