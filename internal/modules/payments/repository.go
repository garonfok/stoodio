package payments

import (
	payments "api/internal/modules/payments/db"
	"api/internal/platform/database"
	"api/internal/platform/list"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	// Billing profiles
	CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error)
	GetBillingProfileByStudent(ctx context.Context, studentId uuid.UUID) (BillingProfile, error)
	UpdateBillingProfile(ctx context.Context, input UpdateBillingProfileInput) (BillingProfile, error)
	DeleteBillingProfile(ctx context.Context, id uuid.UUID) error
	ListBillingProfiles(ctx context.Context) ([]BillingProfile, error)
	ListBilledStudentIDs(ctx context.Context) ([]uuid.UUID, error)

	// Payment methods
	CreatePaymentMethod(ctx context.Context, billingProfileId uuid.UUID, method TransactionMethod) (PaymentMethod, error)
	CreateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error
	CreatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error
	CreateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error
	ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error)
	ListPreferredPaymentMethods(ctx context.Context) ([]PaymentMethod, error)
	UpdateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error
	UpdatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error
	UpdateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error
	DeletePaymentMethod(ctx context.Context, id uuid.UUID) error

	// Payments
	CreatePayment(ctx context.Context, input CreatePaymentInput) (payment Payment, created bool, err error)
	GetPayment(ctx context.Context, id uuid.UUID) (Payment, error)
	ListPayments(ctx context.Context, startsAt *time.Time, endsAt *time.Time) ([]Payment, error)
	ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error)
	ListPendingPayments(ctx context.Context) ([]Payment, error)
	SumClearedPayments(ctx context.Context, startsAt time.Time, endsAt time.Time) (int64, error)
	UpdatePayment(ctx context.Context, input UpdatePaymentInput, settledAt *time.Time) (Payment, error)
	VoidPayment(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Payment, error)

	// Charges
	CreateCharge(ctx context.Context, input CreateChargeInput) (Charge, error)
	GetCharge(ctx context.Context, id uuid.UUID) (Charge, error)
	GetActiveChargeBySource(ctx context.Context, sourceType ChargeSource, sourceId string) (Charge, error)
	ListCharges(ctx context.Context, startsOn *time.Time, endsOn *time.Time) ([]Charge, error)
	ListChargesByStudent(ctx context.Context, studentId uuid.UUID) ([]Charge, error)
	VoidCharge(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Charge, error)

	// Ledger totals
	GetLedgerTotals(ctx context.Context, studentId uuid.UUID) (LedgerTotals, error)
	ListLedgerTotals(ctx context.Context) ([]StudentLedgerTotals, error)
}

type repository struct {
	querier payments.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{querier: payments.New(pool)}
}

func (r *repository) q(ctx context.Context) payments.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return payments.New(tx)
	}
	return r.querier
}

// ---------------------------------------------------------------------------
// Billing profiles
// ---------------------------------------------------------------------------

func (r *repository) CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error) {
	record, err := r.q(ctx).CreateBillingProfile(ctx, payments.CreateBillingProfileParams{
		StudentID:        input.StudentID,
		DefaultRateCents: input.DefaultRateCents,
	})
	if err != nil {
		return BillingProfile{}, database.MapWriteError(err, nil, ErrBillingProfileExists, "failed to create billing profile")
	}
	return toBillingProfile(record), nil
}

func (r *repository) GetBillingProfileByStudent(ctx context.Context, studentId uuid.UUID) (BillingProfile, error) {
	record, err := r.q(ctx).GetBillingProfileByStudent(ctx, studentId)
	if err != nil {
		return BillingProfile{}, database.MapNotFound(err, ErrBillingProfileNotFound, "failed to get billing profile")
	}
	return toBillingProfile(record), nil
}

// UpdateBillingProfile returns ErrPaymentMethodNotFound if the preferred method
// isn't one of this profile's. Inside a unit of work, Postgres only checks that
// at the end, so check it in the service first
func (r *repository) UpdateBillingProfile(ctx context.Context, input UpdateBillingProfileInput) (BillingProfile, error) {
	record, err := r.q(ctx).UpdateBillingProfile(ctx, payments.UpdateBillingProfileParams{
		ID:                             input.ID,
		DefaultRateCents:               input.DefaultRateCents.Value,
		UpdatePreferredPaymentMethodID: input.PreferredPaymentMethodID.IsSet,
		PreferredPaymentMethodID:       input.PreferredPaymentMethodID.Value,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingProfile{}, ErrBillingProfileNotFound
	}
	if err != nil {
		return BillingProfile{}, database.MapWriteError(err, ErrPaymentMethodNotFound, nil, "failed to update billing profile")
	}
	return toBillingProfile(record), nil
}

// DeleteBillingProfile also deletes the profile's payment methods. The
// student's charges and payments are kept
func (r *repository) DeleteBillingProfile(ctx context.Context, id uuid.UUID) error {
	_, err := r.q(ctx).DeleteBillingProfile(ctx, id)
	return database.MapNotFound(err, ErrBillingProfileNotFound, "failed to delete billing profile")
}

func (r *repository) ListBillingProfiles(ctx context.Context) ([]BillingProfile, error) {
	records, err := r.q(ctx).ListBillingProfiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list billing profiles: %w", err)
	}
	return list.Map(records, toBillingProfile), nil
}

// ListBilledStudentIDs lists the students who have a billing profile
func (r *repository) ListBilledStudentIDs(ctx context.Context) ([]uuid.UUID, error) {
	ids, err := r.q(ctx).ListBilledStudentIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list billed students: %w", err)
	}
	return ids, nil
}

// ---------------------------------------------------------------------------
// Payment methods
// ---------------------------------------------------------------------------

// CreatePaymentMethod inserts only the method. The service adds its details in
// the same unit of work
func (r *repository) CreatePaymentMethod(ctx context.Context, billingProfileId uuid.UUID, method TransactionMethod) (PaymentMethod, error) {
	record, err := r.q(ctx).CreatePaymentMethod(ctx, payments.CreatePaymentMethodParams{
		BillingProfileID: billingProfileId,
		Method:           payments.PaymentsTransactionMethod(method),
	})
	if err != nil {
		return PaymentMethod{}, database.MapWriteError(err, ErrBillingProfileNotFound, ErrPaymentMethodExists, "failed to create payment method")
	}
	return PaymentMethod{
		ID:               record.ID,
		BillingProfileID: record.BillingProfileID,
		Method:           TransactionMethod(record.Method),
		CreatedAt:        record.CreatedAt,
	}, nil
}

// The details methods return ErrPaymentMethodNotFound if the method doesn't
// exist or is a different kind, such as adding Venmo details to a Zelle method

func (r *repository) CreateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error {
	err := r.q(ctx).CreatePaymentMethodZelle(ctx, payments.CreatePaymentMethodZelleParams{
		PaymentMethodID: paymentMethodId,
		RecipientName:   details.RecipientName,
		PhoneNumber:     details.PhoneNumber,
		Email:           details.Email,
		ZelleTag:        details.Tag,
	})
	return database.MapWriteError(err, ErrPaymentMethodNotFound, ErrPaymentMethodExists, "failed to create zelle details")
}

func (r *repository) CreatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error {
	err := r.q(ctx).CreatePaymentMethodPaypal(ctx, payments.CreatePaymentMethodPaypalParams{
		PaymentMethodID: paymentMethodId,
		Handle:          handle,
	})
	return database.MapWriteError(err, ErrPaymentMethodNotFound, ErrPaymentMethodExists, "failed to create paypal details")
}

func (r *repository) CreateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error {
	err := r.q(ctx).CreatePaymentMethodVenmo(ctx, payments.CreatePaymentMethodVenmoParams{
		PaymentMethodID: paymentMethodId,
		Username:        username,
	})
	return database.MapWriteError(err, ErrPaymentMethodNotFound, ErrPaymentMethodExists, "failed to create venmo details")
}

func (r *repository) ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error) {
	records, err := r.q(ctx).ListPaymentMethodsByBillingProfile(ctx, billingProfileId)
	if err != nil {
		return nil, fmt.Errorf("failed to list payment methods: %w", err)
	}
	return list.Map(records, toPaymentMethod), nil
}

// ListPreferredPaymentMethods lists the way each student usually pays. It leaves out
// students who don't have one
func (r *repository) ListPreferredPaymentMethods(ctx context.Context) ([]PaymentMethod, error) {
	records, err := r.q(ctx).ListPreferredPaymentMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list preferred payment methods: %w", err)
	}
	return list.Map(records, func(record payments.ListPreferredPaymentMethodsRow) PaymentMethod {
		return toPaymentMethod(payments.ListPaymentMethodsByBillingProfileRow(record))
	}), nil
}

func (r *repository) UpdateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error {
	_, err := r.q(ctx).UpdatePaymentMethodZelle(ctx, payments.UpdatePaymentMethodZelleParams{
		PaymentMethodID: paymentMethodId,
		RecipientName:   details.RecipientName,
		PhoneNumber:     details.PhoneNumber,
		Email:           details.Email,
		ZelleTag:        details.Tag,
	})
	return database.MapNotFound(err, ErrPaymentMethodNotFound, "failed to update zelle details")
}

func (r *repository) UpdatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error {
	_, err := r.q(ctx).UpdatePaymentMethodPaypal(ctx, payments.UpdatePaymentMethodPaypalParams{
		PaymentMethodID: paymentMethodId,
		Handle:          handle,
	})
	return database.MapNotFound(err, ErrPaymentMethodNotFound, "failed to update paypal details")
}

func (r *repository) UpdateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error {
	_, err := r.q(ctx).UpdatePaymentMethodVenmo(ctx, payments.UpdatePaymentMethodVenmoParams{
		PaymentMethodID: paymentMethodId,
		Username:        username,
	})
	return database.MapNotFound(err, ErrPaymentMethodNotFound, "failed to update venmo details")
}

// DeletePaymentMethod also clears it as the preferred method
func (r *repository) DeletePaymentMethod(ctx context.Context, id uuid.UUID) error {
	_, err := r.q(ctx).DeletePaymentMethod(ctx, id)
	return database.MapNotFound(err, ErrPaymentMethodNotFound, "failed to delete payment method")
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

// CreatePayment returns created = false and the first payment if the
// idempotency key was already used
func (r *repository) CreatePayment(ctx context.Context, input CreatePaymentInput) (Payment, bool, error) {
	record, err := r.q(ctx).CreatePayment(ctx, payments.CreatePaymentParams{
		IdempotencyKey:    input.IdempotencyKey,
		StudentID:         input.StudentID,
		AmountCents:       input.AmountCents,
		TransactionMethod: payments.PaymentsTransactionMethod(input.Method),
		Status:            payments.PaymentsPaymentStatus(input.Status),
		ExternalReference: input.ExternalReference,
		ReceivedAt:        input.ReceivedAt,
		SettledAt:         input.SettledAt,
	})
	if err == nil {
		return toPayment(record), true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, false, fmt.Errorf("failed to create payment: %w", err)
	}

	record, err = r.q(ctx).GetPaymentByIdempotencyKey(ctx, input.IdempotencyKey)
	if err != nil {
		return Payment{}, false, fmt.Errorf("failed to get payment by idempotency key: %w", err)
	}
	return toPayment(record), false, nil
}

func (r *repository) GetPayment(ctx context.Context, id uuid.UUID) (Payment, error) {
	record, err := r.q(ctx).GetPayment(ctx, id)
	if err != nil {
		return Payment{}, database.MapNotFound(err, ErrPaymentNotFound, "failed to get payment")
	}
	return toPayment(record), nil
}

// ListPayments leaves out voided payments. Nil leaves that end of the range open
func (r *repository) ListPayments(ctx context.Context, startsAt *time.Time, endsAt *time.Time) ([]Payment, error) {
	records, err := r.q(ctx).ListPayments(ctx, payments.ListPaymentsParams{
		StartsAt: startsAt,
		EndsAt:   endsAt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}
	return list.Map(records, toPayment), nil
}

// ListPaymentsByStudent includes voided payments
func (r *repository) ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error) {
	records, err := r.q(ctx).ListPaymentsByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list student's payments: %w", err)
	}
	return list.Map(records, toPayment), nil
}

// ListPendingPayments leaves out voided payments
func (r *repository) ListPendingPayments(ctx context.Context) ([]Payment, error) {
	records, err := r.q(ctx).ListPendingPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending payments: %w", err)
	}
	return list.Map(records, toPayment), nil
}

// SumClearedPayments leaves out voided payments
func (r *repository) SumClearedPayments(ctx context.Context, startsAt time.Time, endsAt time.Time) (int64, error) {
	cents, err := r.q(ctx).SumClearedPayments(ctx, payments.SumClearedPaymentsParams{
		StartsAt: startsAt,
		EndsAt:   endsAt,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to sum cleared payments: %w", err)
	}
	return cents, nil
}

// UpdatePayment changes only what input sets, but always saves settledAt
func (r *repository) UpdatePayment(ctx context.Context, input UpdatePaymentInput, settledAt *time.Time) (Payment, error) {
	record, err := r.q(ctx).UpdatePayment(ctx, payments.UpdatePaymentParams{
		ID:                      input.ID,
		AmountCents:             input.AmountCents.Value,
		TransactionMethod:       (*payments.PaymentsTransactionMethod)(input.Method.Value),
		Status:                  (*payments.PaymentsPaymentStatus)(input.Status.Value),
		ReceivedAt:              input.ReceivedAt.Value,
		SettledAt:               settledAt,
		UpdateExternalReference: input.ExternalReference.IsSet,
		ExternalReference:       input.ExternalReference.Value,
	})
	if err != nil {
		return Payment{}, database.MapNotFound(err, ErrPaymentNotActive, "failed to update payment")
	}
	return toPayment(record), nil
}

func (r *repository) VoidPayment(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Payment, error) {
	record, err := r.q(ctx).VoidPayment(ctx, payments.VoidPaymentParams{
		ID:       id,
		VoidedAt: voidedAt,
	})
	if err != nil {
		return Payment{}, database.MapNotFound(err, ErrPaymentNotActive, "failed to void payment")
	}
	return toPayment(record), nil
}

// ---------------------------------------------------------------------------
// Charges
// ---------------------------------------------------------------------------

// CreateCharge returns ErrChargeExists if the source already has an active
// charge. Inside a unit of work that error also ends the transaction
func (r *repository) CreateCharge(ctx context.Context, input CreateChargeInput) (Charge, error) {
	record, err := r.q(ctx).CreateCharge(ctx, payments.CreateChargeParams{
		StudentID:   input.StudentID,
		AmountCents: input.AmountCents,
		Description: input.Description,
		SourceType:  payments.PaymentsChargeSource(input.SourceType),
		SourceID:    input.SourceID,
		ChargeDate:  input.ChargeDate,
	})
	if err != nil {
		return Charge{}, database.MapWriteError(err, nil, ErrChargeExists, "failed to create charge")
	}
	return toCharge(record), nil
}

func (r *repository) GetCharge(ctx context.Context, id uuid.UUID) (Charge, error) {
	record, err := r.q(ctx).GetCharge(ctx, id)
	if err != nil {
		return Charge{}, database.MapNotFound(err, ErrChargeNotFound, "failed to get charge")
	}
	return toCharge(record), nil
}

// GetActiveChargeBySource returns ErrChargeNotFound if the source was never
// charged, or its charge was voided
func (r *repository) GetActiveChargeBySource(ctx context.Context, sourceType ChargeSource, sourceId string) (Charge, error) {
	record, err := r.q(ctx).GetActiveChargeBySource(ctx, payments.GetActiveChargeBySourceParams{
		SourceType: payments.PaymentsChargeSource(sourceType),
		SourceID:   sourceId,
	})
	if err != nil {
		return Charge{}, database.MapNotFound(err, ErrChargeNotFound, "failed to get active charge")
	}
	return toCharge(record), nil
}

// ListCharges leaves out voided charges. Nil leaves that end of the range open
func (r *repository) ListCharges(ctx context.Context, startsOn *time.Time, endsOn *time.Time) ([]Charge, error) {
	records, err := r.q(ctx).ListCharges(ctx, payments.ListChargesParams{
		StartsOn: startsOn,
		EndsOn:   endsOn,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list charges: %w", err)
	}
	return list.Map(records, toCharge), nil
}

// ListChargesByStudent includes voided charges
func (r *repository) ListChargesByStudent(ctx context.Context, studentId uuid.UUID) ([]Charge, error) {
	records, err := r.q(ctx).ListChargesByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list student's charges: %w", err)
	}
	return list.Map(records, toCharge), nil
}

func (r *repository) VoidCharge(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Charge, error) {
	record, err := r.q(ctx).VoidCharge(ctx, payments.VoidChargeParams{
		ID:       id,
		VoidedAt: voidedAt,
	})
	if err != nil {
		return Charge{}, database.MapNotFound(err, ErrChargeNotActive, "failed to void charge")
	}
	return toCharge(record), nil
}

// ---------------------------------------------------------------------------
// Ledger totals
// ---------------------------------------------------------------------------

// GetLedgerTotals returns zeros for a student with no charges or payments
func (r *repository) GetLedgerTotals(ctx context.Context, studentId uuid.UUID) (LedgerTotals, error) {
	record, err := r.q(ctx).GetLedgerTotals(ctx, studentId)
	if err != nil {
		return LedgerTotals{}, fmt.Errorf("failed to get ledger totals: %w", err)
	}
	return LedgerTotals(record), nil
}

func (r *repository) ListLedgerTotals(ctx context.Context) ([]StudentLedgerTotals, error) {
	records, err := r.q(ctx).ListLedgerTotals(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list ledger totals: %w", err)
	}
	return list.Map(records, func(record payments.ListLedgerTotalsRow) StudentLedgerTotals {
		return StudentLedgerTotals{
			StudentID: record.StudentID,
			Totals: LedgerTotals{
				ChargedCents:  record.ChargedCents,
				PendingCents:  record.PendingCents,
				ClearedCents:  record.ClearedCents,
				BouncedCents:  record.BouncedCents,
				RefundedCents: record.RefundedCents,
			},
		}
	}), nil
}

// ---------------------------------------------------------------------------
// Mapping helpers
// ---------------------------------------------------------------------------

func toBillingProfile(record payments.PaymentsBillingProfile) BillingProfile {
	return BillingProfile(record)
}

func toPaymentMethod(record payments.ListPaymentMethodsByBillingProfileRow) PaymentMethod {
	method := PaymentMethod{
		ID:               record.ID,
		BillingProfileID: record.BillingProfileID,
		Method:           TransactionMethod(record.Method),
		IsPreferred:      record.IsPreferred,
		PaypalHandle:     record.PaypalHandle,
		VenmoUsername:    record.VenmoUsername,
		CreatedAt:        record.CreatedAt,
	}
	// recipient_name is NOT NULL, so nil means there are no Zelle details
	if record.ZelleRecipientName != nil {
		method.Zelle = &ZelleDetails{
			RecipientName: *record.ZelleRecipientName,
			PhoneNumber:   record.ZellePhoneNumber,
			Email:         record.ZelleEmail,
			Tag:           record.ZelleTag,
		}
	}
	return method
}

func toPayment(record payments.PaymentsPayment) Payment {
	return Payment{
		ID:                record.ID,
		StudentID:         record.StudentID,
		AmountCents:       record.AmountCents,
		Method:            TransactionMethod(record.TransactionMethod),
		Status:            PaymentStatus(record.Status),
		ExternalReference: record.ExternalReference,
		ReceivedAt:        record.ReceivedAt,
		SettledAt:         record.SettledAt,
		CreatedAt:         record.CreatedAt,
		UpdatedAt:         record.UpdatedAt,
		VoidedAt:          record.VoidedAt,
	}
}

func toCharge(record payments.PaymentsCharge) Charge {
	return Charge{
		ID:          record.ID,
		StudentID:   record.StudentID,
		AmountCents: record.AmountCents,
		Description: record.Description,
		SourceType:  ChargeSource(record.SourceType),
		SourceID:    record.SourceID,
		ChargeDate:  record.ChargeDate,
		CreatedAt:   record.CreatedAt,
		VoidedAt:    record.VoidedAt,
	}
}
