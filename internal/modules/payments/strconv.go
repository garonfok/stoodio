package payments

import (
	payments "api/internal/modules/payments/db"
	"fmt"
)

func ToPaymentsTransactionMethod(method TransactionMethod) (payments.PaymentsTransactionMethod, error) {
	switch method {
	case TMCash:
		return payments.PaymentsTransactionMethodCash, nil
	case TMCheck:
		return payments.PaymentsTransactionMethodCheck, nil
	case TMZelle:
		return payments.PaymentsTransactionMethodZelle, nil
	case TMPaypal:
		return payments.PaymentsTransactionMethodPaypal, nil
	case TMVenmo:
		return payments.PaymentsTransactionMethodVenmo, nil
	default:
		return "", fmt.Errorf("unknown payment method: %s", method)
	}
}

func ToTransactionMethod(method payments.PaymentsTransactionMethod) (TransactionMethod, error) {
	switch method {
	case payments.PaymentsTransactionMethodCash:
		return TMCash, nil
	case payments.PaymentsTransactionMethodCheck:
		return TMCheck, nil
	case payments.PaymentsTransactionMethodZelle:
		return TMZelle, nil
	case payments.PaymentsTransactionMethodPaypal:
		return TMPaypal, nil
	case payments.PaymentsTransactionMethodVenmo:
		return TMVenmo, nil
	default:
		return "", fmt.Errorf("unknown payment method: %s", method)
	}
}
