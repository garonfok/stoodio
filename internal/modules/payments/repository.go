package payments

import (
	payments "api/internal/modules/payments/db"
	"api/internal/platform/database"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Repository interface {
	CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error)
	CreatePaymentLog(ctx context.Context, input CreatePaymentLogInput) (PaymentLog, error)
	GetBillingProfileByStudentID(ctx context.Context, studentID uuid.UUID) (BillingProfile, error)
	GetAllPayments(ctx context.Context) ([]PaymentLog, error)
	GetPaymentsByStudent(ctx context.Context, id uuid.UUID) ([]PaymentLog, error)
	GetPaymentByLesson(ctx context.Context, id int32) (PaymentLog, error)
	PatchBillingProfile(ctx context.Context, input Patch) (BillingProfile, error)
	PatchPaymentLog(ctx context.Context, id uuid.UUID) (PaymentLog, error)
	DeleteBillingProfile(ctx context.Context, id uuid.UUID) error
	DeletePaymentLog(ctx context.Context, id int32) error
}

type repository struct {
	db      *pgxpool.Pool
	querier payments.Querier
}

func (r *repository) q(ctx context.Context) payments.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return payments.New(tx)
	}
	return r.q(ctx)
}

func (r *repository) CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error) {
	convertedTransactionMethod, err := ToPaymentsTransactionMethod(input.PreferredTransactionMethod)
	if err != nil {
		return BillingProfile{}, err
	}
	params := payments.CreateBillingProfileParams{
		StudentID:                  input.StudentId,
		DefaultRate:                input.DefaultRate,
		PreferredTransactionMethod: convertedTransactionMethod,
		PaymentDetails:             make([]byte, 0),
		AccountBalance:             decimal.New(0, 2),
	}
	record, err := r.q(ctx).CreateBillingProfile(ctx, params)
	if err != nil {
		return BillingProfile{}, fmt.Errorf("failed to create billing profile: %w", err)
	}

	convertedPaymentsTransactionMethod, err := ToTransactionMethod(record.PreferredTransactionMethod)
	if err != nil {
		return BillingProfile{}, err
	}
	billingProfile := BillingProfile{
		StudentId:                  record.StudentID,
		DefaultRate:                record.DefaultRate,
		PreferredTransactionMethod: convertedPaymentsTransactionMethod,
		AccountBalance:             record.AccountBalance,
		UpdatedAt:                  record.UpdatedAt,
	}

	return billingProfile, nil
}

func (r *repository) CreatePaymentLog(ctx context.Context, input CreatePaymentLogInput) (PaymentLog, error) {
	convertedTransactionMethod, err := ToPaymentsTransactionMethod(input.TransactionMethod)
	if err != nil {
		return PaymentLog{}, err
	}
	params := payments.CreatePaymentLogParams{
		StudentID:         input.StudentID,
		LessonOccurenceID: input.LessonOccurrenceID,
		Amount:            input.Amount,
		TransactionMethod: convertedTransactionMethod,
		IsPaid:            input.IsPaid,
	}
	record, err := r.q(ctx).CreatePaymentLog(ctx, params)
	if err != nil {
		return PaymentLog{}, fmt.Errorf("failed to create billing profile: %w", err)
	}

	convertedPaymentsTransactionMethod, err := ToTransactionMethod(record.TransactionMethod)
	if err != nil {
		return PaymentLog{}, err
	}
	paymentLog := PaymentLog{
		ID:                 record.ID,
		StudentID:          record.StudentID,
		LessonOccurrenceID: record.LessonOccurrenceID,
		Amount:             record.Amount,
		TransactionMethod:  convertedPaymentsTransactionMethod,
		IsPaid:             record.IsPaid,
		CreatedAt:          record.CreatedAt,
	}
	return paymentLog, nil
}

func (r *repository) GetBillingProfileByStudentID(ctx context.Context, studentID uuid.UUID) (BillingProfile, error) {
	record, err := r.q(ctx).GetBillingProfileByStudent(ctx, studentID)
	if err != nil {
		return BillingProfile{}, fmt.Errorf("failed to get billing profile: %w", err)
	}

	convertedTransactionMethod, err := ToTransactionMethod(record.PreferredTransactionMethod)
	if err != nil {
		return BillingProfile{}, err
	}
	billingProfile := BillingProfile{
		StudentId:                  record.StudentID,
		DefaultRate:                record.DefaultRate,
		PreferredTransactionMethod: convertedTransactionMethod,
		AccountBalance:             record.AccountBalance,
		UpdatedAt:                  record.UpdatedAt,
	}
	return billingProfile, nil
}

func (r *repository) GetAllPayments(ctx context.Context) ([]PaymentLog, error) {
	records, err := r.q(ctx).GetAllPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get billing profile: %w", err)
	}

	paymentLogs := make([]PaymentLog, len(records))

	for i, record := range records {
		convertedTransactionMethod, err := ToTransactionMethod(record.TransactionMethod)
		if err != nil {
			return []PaymentLog{}, err
		}
		paymentLogs[i] = PaymentLog{
			ID:                record.ID,
			StudentID:         record.StudentID,
			Amount:            record.Amount,
			TransactionMethod: convertedTransactionMethod,
			IsPaid:            record.IsPaid,
			CreatedAt:         record.CreatedAt,
		}
	}
	return paymentLogs, nil
}

func (r *repository) GetPaymentsByStudent(ctx context.Context, id uuid.UUID) ([]PaymentLog, error) {
	records, err := r.q(ctx).GetPaymentsByStudent(ctx, id)
	if err != nil {
		return []PaymentLog{}, fmt.Errorf("failed to get billing profile: %w", err)
	}
	paymentLogs := make([]PaymentLog, len(records))
	for i, record := range records {
		convertedTransactionMethod, err := ToTransactionMethod(record.TransactionMethod)
		if err != nil {
			return []PaymentLog{}, err
		}
		paymentLogs[i] = PaymentLog{
			ID:                record.ID,
			StudentID:         record.StudentID,
			Amount:            record.Amount,
			TransactionMethod: convertedTransactionMethod,
			IsPaid:            record.IsPaid,
			CreatedAt:         record.CreatedAt,
		}
	}
	return paymentLogs, nil
}

func (r *repository) GetPaymentByLesson(ctx context.Context, id int32) (PaymentLog, error) {
	record, err := r.q(ctx).GetPaymentByLesson(ctx, id)
	if err != nil {
		return PaymentLog{}, fmt.Errorf("failed to get billing profile: %w", err)
	}

	convertedTransactionMethod, err := ToTransactionMethod(record.TransactionMethod)
	if err != nil {
		return PaymentLog{}, err
	}
	paymentLog := PaymentLog{
		ID:                record.ID,
		StudentID:         record.StudentID,
		Amount:            record.Amount,
		TransactionMethod: convertedTransactionMethod,
		IsPaid:            record.IsPaid,
		CreatedAt:         record.CreatedAt,
	}
	return paymentLog, nil
}

func (r *repository) PatchBillingProfile(ctx context.Context, id uuid.UUID) (BillingProfile, error) {
	params := payments.PatchPaymentLogParams{
		Amount:            decimal.Decimal{},
		TransactionMethod: "",
		IsPaid:            false,
		ID:                0,
	}
}

func (r *repository) PatchPaymentLog(ctx context.Context, id uuid.UUID) (PaymentLog, error) {
	//TODO implement me
	panic("implement me")
}

func (r *repository) DeleteBillingProfile(ctx context.Context, id uuid.UUID) error {
	//TODO implement me
	panic("implement me")
}

func (r *repository) DeletePaymentLog(ctx context.Context, id int32) error {
	//TODO implement me
	panic("implement me")
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		db:      pool,
		querier: payments.New(pool),
	}
}
