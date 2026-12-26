package payments

import (
	payments "api/internal/modules/payments/db"
	"fmt"
)

// Domain values are spelled the same as the database enums. Reading from the
// database, a plain conversion is safe because Postgres only stores valid
// values. Writing, these check the value first so a bad one fails here with a
// clear error instead of in Postgres.

func toDBTransactionMethod(method TransactionMethod) (payments.PaymentsTransactionMethod, error) {
	switch method {
	case TMCash, TMCheck, TMZelle, TMPaypal, TMVenmo:
		return payments.PaymentsTransactionMethod(method), nil
	default:
		return "", fmt.Errorf("unknown payment method: %q", method)
	}
}

func toDBPaymentStatus(status PaymentStatus) (payments.PaymentsPaymentStatus, error) {
	switch status {
	case PSPending, PSCleared, PSBounced, PSRefunded:
		return payments.PaymentsPaymentStatus(status), nil
	default:
		return "", fmt.Errorf("unknown payment status: %q", status)
	}
}

func toDBChargeSource(source ChargeSource) (payments.PaymentsChargeSource, error) {
	switch source {
	case CSLesson, CSLateFee, CSMonthlyRetainer, CSManualAdjustment:
		return payments.PaymentsChargeSource(source), nil
	default:
		return "", fmt.Errorf("unknown charge source: %q", source)
	}
}
