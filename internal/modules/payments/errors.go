package payments

import "errors"

var (
	ErrBillingProfileNotFound      = errors.New("billing profile not found")
	ErrBillingProfileExists        = errors.New("student already has a billing profile")
	ErrPaymentMethodNotFound       = errors.New("payment method not found")
	ErrPaymentMethodExists         = errors.New("payment method already exists")
	ErrPaymentNotFound             = errors.New("payment not found")
	ErrPaymentNotActive            = errors.New("payment doesn't exist or is already voided")
	ErrChargeNotFound              = errors.New("charge not found")
	ErrChargeExists                = errors.New("already charged")
	ErrChargeNotActive             = errors.New("charge doesn't exist or is already voided")
	ErrStudentNotFound             = errors.New("student not found")
	ErrIdempotencyKeyReused        = errors.New("idempotency key was already used for something else")
	ErrInvalidNewPaymentStatus     = errors.New("a new payment must be pending or cleared")
	ErrInvalidPaymentMethodDetails = errors.New("details don't match the payment method")
	ErrInvalidDateRange            = errors.New("end must be after start")
	ErrInvalidChargeSource         = errors.New("lessons are charged when they're completed")
)
