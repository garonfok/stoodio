package payments

import (
	payments "api/internal/modules/payments/db"
	"api/internal/platform/database"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	// Billing profiles
	CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error)
	GetBillingProfileByStudent(ctx context.Context, studentId uuid.UUID) (BillingProfile, error)
	UpdateBillingProfile(ctx context.Context, input UpdateBillingProfileInput) (BillingProfile, error)
	DeleteBillingProfile(ctx context.Context, id uuid.UUID) error

	// Payment methods
	CreatePaymentMethod(ctx context.Context, billingProfileId uuid.UUID, method TransactionMethod) (PaymentMethod, error)
	CreateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error
	CreatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error
	CreateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error
	ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error)
	UpdateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error
	UpdatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error
	UpdateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error
	DeletePaymentMethod(ctx context.Context, id uuid.UUID) error

	// Payments
	CreatePayment(ctx context.Context, input CreatePaymentInput) (payment Payment, created bool, err error)
	GetPayment(ctx context.Context, id uuid.UUID) (Payment, error)
	ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error)
	UpdatePayment(ctx context.Context, input UpdatePaymentInput) (Payment, error)
	SetPaymentStatus(ctx context.Context, input SetPaymentStatusInput) (Payment, error)
	VoidPayment(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Payment, error)

	// Charges
	CreateCharge(ctx context.Context, input CreateChargeInput) (Charge, error)
	GetCharge(ctx context.Context, id uuid.UUID) (Charge, error)
	GetActiveChargeBySource(ctx context.Context, sourceType ChargeSource, sourceId string) (Charge, error)
	ListChargesByStudent(ctx context.Context, studentId uuid.UUID) ([]Charge, error)
	VoidCharge(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Charge, error)

	// Ledger totals
	GetLedgerTotals(ctx context.Context, studentId uuid.UUID) (LedgerTotals, error)
	ListLedgerTotals(ctx context.Context) ([]StudentLedgerTotals, error)
}

type repository struct {
	db      *pgxpool.Pool
	querier payments.Querier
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
		return BillingProfile{}, mapWriteError(err, nil, ErrBillingProfileExists, "failed to create billing profile")
	}
	return toBillingProfile(record), nil
}

func (r *repository) GetBillingProfileByStudent(ctx context.Context, studentId uuid.UUID) (BillingProfile, error) {
	record, err := r.q(ctx).GetBillingProfileByStudent(ctx, studentId)
	if err != nil {
		return BillingProfile{}, mapNotFound(err, ErrBillingProfileNotFound, "failed to get billing profile")
	}
	return toBillingProfile(record), nil
}

// UpdateBillingProfile returns ErrPaymentMethodNotFound if the preferred method
// isn't one of this profile's. Inside a unit of work, Postgres only checks that
// at the end, so check it in the service first
func (r *repository) UpdateBillingProfile(ctx context.Context, input UpdateBillingProfileInput) (BillingProfile, error) {
	record, err := r.q(ctx).UpdateBillingProfile(ctx, payments.UpdateBillingProfileParams{
		ID:                             input.ID,
		UpdateDefaultRateCents:         input.DefaultRateCents.IsPresent(),
		DefaultRateCents:               input.DefaultRateCents.ValueOr(0),
		UpdatePreferredPaymentMethodID: input.PreferredPaymentMethodID.IsSet,
		PreferredPaymentMethodID:       input.PreferredPaymentMethodID.Value,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingProfile{}, ErrBillingProfileNotFound
	}
	if err != nil {
		return BillingProfile{}, mapWriteError(err, ErrPaymentMethodNotFound, nil, "failed to update billing profile")
	}
	return toBillingProfile(record), nil
}

// DeleteBillingProfile also deletes the profile's payment methods. The
// student's charges and payments are kept
func (r *repository) DeleteBillingProfile(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q(ctx).DeleteBillingProfile(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete billing profile: %w", err)
	}
	if rows == 0 {
		return ErrBillingProfileNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// Payment methods
// ---------------------------------------------------------------------------

// CreatePaymentMethod inserts only the method. The service adds its details in
// the same unit of work
func (r *repository) CreatePaymentMethod(ctx context.Context, billingProfileId uuid.UUID, method TransactionMethod) (PaymentMethod, error) {
	dbMethod, err := toDBTransactionMethod(method)
	if err != nil {
		return PaymentMethod{}, err
	}

	record, err := r.q(ctx).CreatePaymentMethod(ctx, payments.CreatePaymentMethodParams{
		BillingProfileID: billingProfileId,
		Method:           dbMethod,
	})
	if err != nil {
		return PaymentMethod{}, mapWriteError(err, ErrBillingProfileNotFound, ErrPaymentMethodExists, "failed to create payment method")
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
	_, err := r.q(ctx).CreatePaymentMethodZelle(ctx, payments.CreatePaymentMethodZelleParams{
		PaymentMethodID: paymentMethodId,
		RecipientName:   details.RecipientName,
		PhoneNumber:     details.PhoneNumber,
		Email:           details.Email,
		ZelleTag:        details.Tag,
	})
	if err != nil {
		return mapWriteError(err, ErrPaymentMethodNotFound, ErrPaymentMethodExists, "failed to create zelle details")
	}
	return nil
}

func (r *repository) CreatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error {
	_, err := r.q(ctx).CreatePaymentMethodPaypal(ctx, payments.CreatePaymentMethodPaypalParams{
		PaymentMethodID: paymentMethodId,
		Handle:          handle,
	})
	if err != nil {
		return mapWriteError(err, ErrPaymentMethodNotFound, ErrPaymentMethodExists, "failed to create paypal details")
	}
	return nil
}

func (r *repository) CreateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error {
	_, err := r.q(ctx).CreatePaymentMethodVenmo(ctx, payments.CreatePaymentMethodVenmoParams{
		PaymentMethodID: paymentMethodId,
		Username:        username,
	})
	if err != nil {
		return mapWriteError(err, ErrPaymentMethodNotFound, ErrPaymentMethodExists, "failed to create venmo details")
	}
	return nil
}

func (r *repository) ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error) {
	records, err := r.q(ctx).ListPaymentMethodsByBillingProfile(ctx, billingProfileId)
	if err != nil {
		return nil, fmt.Errorf("failed to list payment methods: %w", err)
	}

	result := make([]PaymentMethod, 0, len(records))
	for _, record := range records {
		result = append(result, toPaymentMethod(record))
	}
	return result, nil
}

func (r *repository) UpdateZelleDetails(ctx context.Context, paymentMethodId uuid.UUID, details ZelleDetails) error {
	_, err := r.q(ctx).UpdatePaymentMethodZelle(ctx, payments.UpdatePaymentMethodZelleParams{
		PaymentMethodID: paymentMethodId,
		RecipientName:   details.RecipientName,
		PhoneNumber:     details.PhoneNumber,
		Email:           details.Email,
		ZelleTag:        details.Tag,
	})
	if err != nil {
		return mapNotFound(err, ErrPaymentMethodNotFound, "failed to update zelle details")
	}
	return nil
}

func (r *repository) UpdatePaypalDetails(ctx context.Context, paymentMethodId uuid.UUID, handle string) error {
	_, err := r.q(ctx).UpdatePaymentMethodPaypal(ctx, payments.UpdatePaymentMethodPaypalParams{
		PaymentMethodID: paymentMethodId,
		Handle:          handle,
	})
	if err != nil {
		return mapNotFound(err, ErrPaymentMethodNotFound, "failed to update paypal details")
	}
	return nil
}

func (r *repository) UpdateVenmoDetails(ctx context.Context, paymentMethodId uuid.UUID, username string) error {
	_, err := r.q(ctx).UpdatePaymentMethodVenmo(ctx, payments.UpdatePaymentMethodVenmoParams{
		PaymentMethodID: paymentMethodId,
		Username:        username,
	})
	if err != nil {
		return mapNotFound(err, ErrPaymentMethodNotFound, "failed to update venmo details")
	}
	return nil
}

// DeletePaymentMethod also clears it as the preferred method
func (r *repository) DeletePaymentMethod(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q(ctx).DeletePaymentMethod(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete payment method: %w", err)
	}
	if rows == 0 {
		return ErrPaymentMethodNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

// CreatePayment returns created = false and the first payment if the
// idempotency key was already used
func (r *repository) CreatePayment(ctx context.Context, input CreatePaymentInput) (Payment, bool, error) {
	method, err := toDBTransactionMethod(input.Method)
	if err != nil {
		return Payment{}, false, err
	}
	var status *payments.PaymentsPaymentStatus
	if input.Status != nil {
		s, err := toDBPaymentStatus(*input.Status)
		if err != nil {
			return Payment{}, false, err
		}
		status = &s
	}

	record, err := r.q(ctx).CreatePayment(ctx, payments.CreatePaymentParams{
		IdempotencyKey:    input.IdempotencyKey,
		StudentID:         input.StudentID,
		AmountCents:       input.AmountCents,
		TransactionMethod: method,
		Status:            status,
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
		return Payment{}, mapNotFound(err, ErrPaymentNotFound, "failed to get payment")
	}
	return toPayment(record), nil
}

// ListPaymentsByStudent includes voided payments
func (r *repository) ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error) {
	records, err := r.q(ctx).ListPaymentsByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}

	result := make([]Payment, 0, len(records))
	for _, record := range records {
		result = append(result, toPayment(record))
	}
	return result, nil
}

func (r *repository) UpdatePayment(ctx context.Context, input UpdatePaymentInput) (Payment, error) {
	method, err := toDBTransactionMethod(input.Method.ValueOr(TMCash))
	if err != nil {
		return Payment{}, err
	}

	record, err := r.q(ctx).UpdatePayment(ctx, payments.UpdatePaymentParams{
		ID:                      input.ID,
		UpdateAmountCents:       input.AmountCents.IsPresent(),
		AmountCents:             input.AmountCents.ValueOr(0),
		UpdateTransactionMethod: input.Method.IsPresent(),
		TransactionMethod:       method,
		UpdateExternalReference: input.ExternalReference.IsSet,
		ExternalReference:       input.ExternalReference.Value,
		UpdateReceivedAt:        input.ReceivedAt.IsPresent(),
		ReceivedAt:              input.ReceivedAt.ValueOr(time.Time{}),
	})
	if err != nil {
		return Payment{}, mapNotFound(err, ErrPaymentNotActive, "failed to update payment")
	}
	return toPayment(record), nil
}

// SetPaymentStatus returns ErrPaymentStatusConflict if the status is no longer
// input.From, or the payment was voided. The service has already read the
// payment, so it does exist
func (r *repository) SetPaymentStatus(ctx context.Context, input SetPaymentStatusInput) (Payment, error) {
	from, err := toDBPaymentStatus(input.From)
	if err != nil {
		return Payment{}, err
	}
	to, err := toDBPaymentStatus(input.To)
	if err != nil {
		return Payment{}, err
	}

	record, err := r.q(ctx).UpdatePaymentStatus(ctx, payments.UpdatePaymentStatusParams{
		ID:             input.ID,
		ExpectedStatus: from,
		Status:         to,
		SettledAt:      input.SettledAt,
	})
	if err != nil {
		return Payment{}, mapNotFound(err, ErrPaymentStatusConflict, "failed to set payment status")
	}
	return toPayment(record), nil
}

func (r *repository) VoidPayment(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Payment, error) {
	record, err := r.q(ctx).VoidPayment(ctx, payments.VoidPaymentParams{
		ID:       id,
		VoidedAt: voidedAt,
	})
	if err != nil {
		return Payment{}, mapNotFound(err, ErrPaymentNotActive, "failed to void payment")
	}
	return toPayment(record), nil
}

// ---------------------------------------------------------------------------
// Charges
// ---------------------------------------------------------------------------

// CreateCharge returns ErrChargeExists if the source already has an active
// charge. Inside a unit of work that error also ends the transaction
func (r *repository) CreateCharge(ctx context.Context, input CreateChargeInput) (Charge, error) {
	source, err := toDBChargeSource(input.SourceType)
	if err != nil {
		return Charge{}, err
	}

	record, err := r.q(ctx).CreateCharge(ctx, payments.CreateChargeParams{
		StudentID:   input.StudentID,
		AmountCents: input.AmountCents,
		Description: input.Description,
		SourceType:  source,
		SourceID:    input.SourceID,
		ChargeDate:  input.ChargeDate,
	})
	if err != nil {
		return Charge{}, mapWriteError(err, nil, ErrChargeExists, "failed to create charge")
	}
	return toCharge(record), nil
}

func (r *repository) GetCharge(ctx context.Context, id uuid.UUID) (Charge, error) {
	record, err := r.q(ctx).GetCharge(ctx, id)
	if err != nil {
		return Charge{}, mapNotFound(err, ErrChargeNotFound, "failed to get charge")
	}
	return toCharge(record), nil
}

// GetActiveChargeBySource returns ErrChargeNotFound if the source was never
// charged, or its charge was voided
func (r *repository) GetActiveChargeBySource(ctx context.Context, sourceType ChargeSource, sourceId string) (Charge, error) {
	source, err := toDBChargeSource(sourceType)
	if err != nil {
		return Charge{}, err
	}

	record, err := r.q(ctx).GetActiveChargeBySource(ctx, payments.GetActiveChargeBySourceParams{
		SourceType: source,
		SourceID:   sourceId,
	})
	if err != nil {
		return Charge{}, mapNotFound(err, ErrChargeNotFound, "failed to get active charge")
	}
	return toCharge(record), nil
}

// ListChargesByStudent includes voided charges
func (r *repository) ListChargesByStudent(ctx context.Context, studentId uuid.UUID) ([]Charge, error) {
	records, err := r.q(ctx).ListChargesByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list charges: %w", err)
	}

	result := make([]Charge, 0, len(records))
	for _, record := range records {
		result = append(result, toCharge(record))
	}
	return result, nil
}

func (r *repository) VoidCharge(ctx context.Context, id uuid.UUID, voidedAt time.Time) (Charge, error) {
	record, err := r.q(ctx).VoidCharge(ctx, payments.VoidChargeParams{
		ID:       id,
		VoidedAt: voidedAt,
	})
	if err != nil {
		return Charge{}, mapNotFound(err, ErrChargeNotActive, "failed to void charge")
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

	result := make([]StudentLedgerTotals, 0, len(records))
	for _, record := range records {
		result = append(result, StudentLedgerTotals{
			StudentID:        record.StudentID,
			BillingProfileID: record.BillingProfileID,
			Totals: LedgerTotals{
				ChargedCents:  record.ChargedCents,
				PendingCents:  record.PendingCents,
				ClearedCents:  record.ClearedCents,
				BouncedCents:  record.BouncedCents,
				RefundedCents: record.RefundedCents,
			},
		})
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// Mapping helpers
// ---------------------------------------------------------------------------

func toBillingProfile(record payments.PaymentsBillingProfile) BillingProfile {
	return BillingProfile{
		ID:                       record.ID,
		StudentID:                record.StudentID,
		DefaultRateCents:         record.DefaultRateCents,
		PreferredPaymentMethodID: record.PreferredPaymentMethodID,
		CreatedAt:                record.CreatedAt,
		UpdatedAt:                record.UpdatedAt,
	}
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
		IdempotencyKey:    record.IdempotencyKey,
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

// mapNotFound returns notFound if the query found no row, and otherwise wraps
// err with msg
func mapNotFound(err error, notFound error, msg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	return fmt.Errorf("%s: %w", msg, err)
}

// mapWriteError turns constraint violations into domain errors: a missing
// parent row (foreign key, 23503) and a duplicate (unique, 23505). Pass nil for
// a case that can't happen
func mapWriteError(err error, missingParent error, duplicate error, msg string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == "23503" && missingParent != nil:
			return missingParent
		case pgErr.Code == "23505" && duplicate != nil:
			return duplicate
		}
	}
	return fmt.Errorf("%s: %w", msg, err)
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		db:      pool,
		querier: payments.New(pool),
	}
}
