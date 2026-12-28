package payments

import (
	"api/internal/platform/database"
	"api/internal/platform/list"
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	// Billing profiles
	CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error)
	GetBillingProfile(ctx context.Context, studentId uuid.UUID) (BillingProfile, error)
	UpdateBillingProfile(ctx context.Context, input UpdateBillingProfileInput) (BillingProfile, error)
	DeleteBillingProfile(ctx context.Context, id uuid.UUID) error
	ListStudentsWithoutBillingProfile(ctx context.Context) ([]uuid.UUID, error)

	// Payment methods
	AddPaymentMethod(ctx context.Context, input AddPaymentMethodInput) (PaymentMethod, error)
	ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error)
	UpdatePaymentMethod(ctx context.Context, input UpdatePaymentMethodInput) error
	DeletePaymentMethod(ctx context.Context, id uuid.UUID) error

	// Payments
	RecordPayment(ctx context.Context, input RecordPaymentInput) (Payment, error)
	GetPayment(ctx context.Context, id uuid.UUID) (Payment, error)
	ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error)
	ListPendingPayments(ctx context.Context) ([]Payment, error)
	GetReceivedCents(ctx context.Context, startsAt time.Time, endsAt time.Time) (int64, error)
	UpdatePayment(ctx context.Context, input UpdatePaymentInput) (Payment, error)
	ChangePaymentStatus(ctx context.Context, id uuid.UUID, to PaymentStatus) (Payment, error)
	VoidPayment(ctx context.Context, id uuid.UUID) (Payment, error)

	// Charges
	AddCharge(ctx context.Context, input AddChargeInput) (Charge, error)
	ListChargesByStudent(ctx context.Context, studentId uuid.UUID) ([]Charge, error)
	ReplaceCharge(ctx context.Context, input ReplaceChargeInput) (Charge, error)
	VoidCharge(ctx context.Context, id uuid.UUID) (Charge, error)

	// Balances
	GetAccountBalance(ctx context.Context, studentId uuid.UUID) (AccountBalance, error)
	ListAccountBalances(ctx context.Context) ([]AccountBalance, error)

	// Used by other modules
	HasBillingProfile(ctx context.Context, studentId uuid.UUID) (bool, error)
	ChargeLesson(ctx context.Context, lessonId int64, studentId uuid.UUID, lessonDate time.Time) error
	VoidLessonCharge(ctx context.Context, lessonId int64) error
}

// StudentLookup is what this module needs from the students module
type StudentLookup interface {
	StudentExists(ctx context.Context, id uuid.UUID) (bool, error)
	ListActiveStudentIDs(ctx context.Context) ([]uuid.UUID, error)
}

type service struct {
	repo     Repository
	uow      database.UnitOfWork
	students StudentLookup
	now      func() time.Time
}

func NewService(repo Repository, uow database.UnitOfWork, students StudentLookup, now func() time.Time) Service {
	return &service{
		repo:     repo,
		uow:      uow,
		students: students,
		now:      now,
	}
}

// ---------------------------------------------------------------------------
// Billing profiles
// ---------------------------------------------------------------------------

func (s *service) CreateBillingProfile(ctx context.Context, input CreateBillingProfileInput) (BillingProfile, error) {
	if err := s.checkStudentExists(ctx, input.StudentID); err != nil {
		return BillingProfile{}, err
	}
	return s.repo.CreateBillingProfile(ctx, input)
}

func (s *service) GetBillingProfile(ctx context.Context, studentId uuid.UUID) (BillingProfile, error) {
	return s.repo.GetBillingProfileByStudent(ctx, studentId)
}

// UpdateBillingProfile only affects new charges. A new rate doesn't change
// lessons that were already charged
func (s *service) UpdateBillingProfile(ctx context.Context, input UpdateBillingProfileInput) (BillingProfile, error) {
	if input.PreferredPaymentMethodID.Value != nil {
		methods, err := s.repo.ListPaymentMethods(ctx, input.ID)
		if err != nil {
			return BillingProfile{}, err
		}
		belongs := slices.ContainsFunc(methods, func(method PaymentMethod) bool {
			return method.ID == *input.PreferredPaymentMethodID.Value
		})
		if !belongs {
			return BillingProfile{}, ErrPaymentMethodNotFound
		}
	}
	return s.repo.UpdateBillingProfile(ctx, input)
}

// DeleteBillingProfile keeps the student's charges and payments
func (s *service) DeleteBillingProfile(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteBillingProfile(ctx, id)
}

// ListStudentsWithoutBillingProfile returns active students whose lessons can't
// be charged yet
func (s *service) ListStudentsWithoutBillingProfile(ctx context.Context) ([]uuid.UUID, error) {
	active, err := s.students.ListActiveStudentIDs(ctx)
	if err != nil {
		return nil, err
	}
	withProfile, err := s.repo.ListBilledStudentIDs(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(active, func(id uuid.UUID) bool {
		return slices.Contains(withProfile, id)
	}), nil
}

// ---------------------------------------------------------------------------
// Payment methods
// ---------------------------------------------------------------------------

func (s *service) AddPaymentMethod(ctx context.Context, input AddPaymentMethodInput) (PaymentMethod, error) {
	if !detailsMatch(input) {
		return PaymentMethod{}, ErrInvalidPaymentMethodDetails
	}

	return database.InTx(ctx, s.uow, func(ctx context.Context) (PaymentMethod, error) {
		method, err := s.repo.CreatePaymentMethod(ctx, input.BillingProfileID, input.Method)
		if err != nil {
			return PaymentMethod{}, err
		}
		method.Zelle = input.Zelle
		method.PaypalHandle = input.PaypalHandle
		method.VenmoUsername = input.VenmoUsername

		switch input.Method {
		case TMZelle:
			err = s.repo.CreateZelleDetails(ctx, method.ID, *input.Zelle)
		case TMPaypal:
			err = s.repo.CreatePaypalDetails(ctx, method.ID, *input.PaypalHandle)
		case TMVenmo:
			err = s.repo.CreateVenmoDetails(ctx, method.ID, *input.VenmoUsername)
		}
		return method, err
	})
}

func (s *service) ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error) {
	return s.repo.ListPaymentMethods(ctx, billingProfileId)
}

// UpdatePaymentMethod returns ErrPaymentMethodNotFound if the details are for a
// different kind of method, such as Venmo details for a Zelle method
func (s *service) UpdatePaymentMethod(ctx context.Context, input UpdatePaymentMethodInput) error {
	if countSet(input.Zelle != nil, input.PaypalHandle != nil, input.VenmoUsername != nil) != 1 {
		return ErrInvalidPaymentMethodDetails
	}

	switch {
	case input.Zelle != nil:
		return s.repo.UpdateZelleDetails(ctx, input.ID, *input.Zelle)
	case input.PaypalHandle != nil:
		return s.repo.UpdatePaypalDetails(ctx, input.ID, *input.PaypalHandle)
	default:
		return s.repo.UpdateVenmoDetails(ctx, input.ID, *input.VenmoUsername)
	}
}

func (s *service) DeletePaymentMethod(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeletePaymentMethod(ctx, id)
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

// RecordPayment saves money received from a student. Unless a status is given, a
// check starts as pending and anything else has already cleared.
//
// Sending the same idempotency key again returns the first payment
func (s *service) RecordPayment(ctx context.Context, input RecordPaymentInput) (Payment, error) {
	if err := s.checkStudentExists(ctx, input.StudentID); err != nil {
		return Payment{}, err
	}

	status := PSCleared
	if input.Method == TMCheck {
		status = PSPending
	}
	if input.Status != nil {
		status = *input.Status
	}
	if status != PSPending && status != PSCleared {
		return Payment{}, ErrInvalidStatusChange
	}

	receivedAt := s.now()
	if input.ReceivedAt != nil {
		receivedAt = *input.ReceivedAt
	}
	var settledAt *time.Time
	if status == PSCleared {
		settledAt = &receivedAt
	}

	payment, created, err := s.repo.CreatePayment(ctx, CreatePaymentInput{
		IdempotencyKey:    input.IdempotencyKey,
		StudentID:         input.StudentID,
		AmountCents:       input.AmountCents,
		Method:            input.Method,
		Status:            status,
		ExternalReference: input.ExternalReference,
		ReceivedAt:        receivedAt,
		SettledAt:         settledAt,
	})
	if err != nil {
		return Payment{}, err
	}

	same := payment.StudentID == input.StudentID && payment.AmountCents == input.AmountCents && payment.Method == input.Method
	if !created && !same {
		return Payment{}, ErrIdempotencyKeyReused
	}
	return payment, nil
}

func (s *service) GetPayment(ctx context.Context, id uuid.UUID) (Payment, error) {
	return s.repo.GetPayment(ctx, id)
}

func (s *service) ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error) {
	return s.repo.ListPaymentsByStudent(ctx, studentId)
}

// ListPendingPayments lists whichever has waited longest first
func (s *service) ListPendingPayments(ctx context.Context) ([]Payment, error) {
	return s.repo.ListPendingPayments(ctx)
}

// GetReceivedCents adds up the cleared payments received between two times. It
// includes startsAt but not endsAt
func (s *service) GetReceivedCents(ctx context.Context, startsAt time.Time, endsAt time.Time) (int64, error) {
	if !endsAt.After(startsAt) {
		return 0, ErrInvalidDateRange
	}
	return s.repo.SumClearedPayments(ctx, startsAt, endsAt)
}

// UpdatePayment corrects a payment's details. Its status has its own rules, in
// ChangePaymentStatus
func (s *service) UpdatePayment(ctx context.Context, input UpdatePaymentInput) (Payment, error) {
	if _, err := s.getActivePayment(ctx, input.ID); err != nil {
		return Payment{}, err
	}
	return s.repo.UpdatePayment(ctx, input)
}

// ChangePaymentStatus moves a payment to a new status if statusChanges allows it.
// Refunding doesn't void what the payment was for, so the student owes it again
func (s *service) ChangePaymentStatus(ctx context.Context, id uuid.UUID, to PaymentStatus) (Payment, error) {
	payment, err := s.getActivePayment(ctx, id)
	if err != nil {
		return Payment{}, err
	}
	if !slices.Contains(statusChanges[payment.Status], to) {
		return Payment{}, ErrInvalidStatusChange
	}

	// A refund keeps the time the payment originally cleared
	settledAt := payment.SettledAt
	if to == PSCleared {
		now := s.now()
		settledAt = &now
	}

	return s.repo.SetPaymentStatus(ctx, SetPaymentStatusInput{
		ID:        id,
		From:      payment.Status,
		To:        to,
		SettledAt: settledAt,
	})
}

// VoidPayment is for a payment recorded by mistake. To give money back, change
// its status to refunded instead
func (s *service) VoidPayment(ctx context.Context, id uuid.UUID) (Payment, error) {
	if _, err := s.getActivePayment(ctx, id); err != nil {
		return Payment{}, err
	}
	return s.repo.VoidPayment(ctx, id, s.now())
}

// ---------------------------------------------------------------------------
// Charges
// ---------------------------------------------------------------------------

// AddCharge adds a charge by hand. Sending the same idempotency key again
// returns the first charge
func (s *service) AddCharge(ctx context.Context, input AddChargeInput) (Charge, error) {
	if input.SourceType == CSLesson {
		return Charge{}, ErrInvalidChargeSource
	}
	if err := s.checkStudentExists(ctx, input.StudentID); err != nil {
		return Charge{}, err
	}

	charge, err := s.repo.CreateCharge(ctx, CreateChargeInput{
		StudentID:   input.StudentID,
		AmountCents: input.AmountCents,
		Description: input.Description,
		SourceType:  input.SourceType,
		SourceID:    input.IdempotencyKey.String(),
		ChargeDate:  input.ChargeDate,
	})
	if !errors.Is(err, ErrChargeExists) {
		return charge, err
	}

	charge, err = s.repo.GetActiveChargeBySource(ctx, input.SourceType, input.IdempotencyKey.String())
	if err != nil {
		return Charge{}, err
	}
	same := charge.StudentID == input.StudentID && charge.AmountCents == input.AmountCents && charge.Description == input.Description
	if !same {
		return Charge{}, ErrIdempotencyKeyReused
	}
	return charge, nil
}

// ListChargesByStudent includes voided charges
func (s *service) ListChargesByStudent(ctx context.Context, studentId uuid.UUID) ([]Charge, error) {
	return s.repo.ListChargesByStudent(ctx, studentId)
}

// ReplaceCharge voids a charge and adds a new one for the same thing, because
// charges can't be edited
func (s *service) ReplaceCharge(ctx context.Context, input ReplaceChargeInput) (Charge, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Charge, error) {
		old, err := s.VoidCharge(ctx, input.ID)
		if err != nil {
			return Charge{}, err
		}
		return s.repo.CreateCharge(ctx, CreateChargeInput{
			StudentID:   old.StudentID,
			AmountCents: input.AmountCents,
			Description: input.Description,
			SourceType:  old.SourceType,
			SourceID:    old.SourceID,
			ChargeDate:  old.ChargeDate,
		})
	})
}

// VoidCharge looks the charge up first, to tell a wrong id from a charge that's
// already voided
func (s *service) VoidCharge(ctx context.Context, id uuid.UUID) (Charge, error) {
	if _, err := s.repo.GetCharge(ctx, id); err != nil {
		return Charge{}, err
	}
	return s.repo.VoidCharge(ctx, id, s.now())
}

// ---------------------------------------------------------------------------
// Balances
// ---------------------------------------------------------------------------

// GetAccountBalance returns zero for a student with no charges or payments
func (s *service) GetAccountBalance(ctx context.Context, studentId uuid.UUID) (AccountBalance, error) {
	totals, err := s.repo.GetLedgerTotals(ctx, studentId)
	if err != nil {
		return AccountBalance{}, err
	}
	return toAccountBalance(studentId, totals), nil
}

// ListAccountBalances lists whoever owes the most first
func (s *service) ListAccountBalances(ctx context.Context) ([]AccountBalance, error) {
	students, err := s.repo.ListLedgerTotals(ctx)
	if err != nil {
		return nil, err
	}

	balances := list.Map(students, func(student StudentLedgerTotals) AccountBalance {
		return toAccountBalance(student.StudentID, student.Totals)
	})
	slices.SortStableFunc(balances, func(a, b AccountBalance) int {
		return cmp.Compare(b.BalanceCents, a.BalanceCents)
	})
	return balances, nil
}

// ---------------------------------------------------------------------------
// Used by other modules
// ---------------------------------------------------------------------------

func (s *service) HasBillingProfile(ctx context.Context, studentId uuid.UUID) (bool, error) {
	_, err := s.repo.GetBillingProfileByStudent(ctx, studentId)
	if errors.Is(err, ErrBillingProfileNotFound) {
		return false, nil
	}
	return err == nil, err
}

// ChargeLesson charges a student's rate for a lesson, unless the lesson already
// has an active charge. Call it in the unit of work that completes the lesson,
// so both are saved or neither is. lessonDate is in the lesson's timezone
func (s *service) ChargeLesson(ctx context.Context, lessonId int64, studentId uuid.UUID, lessonDate time.Time) error {
	// Look first, because a duplicate would end the caller's transaction
	_, err := s.repo.GetActiveChargeBySource(ctx, CSLesson, lessonSourceID(lessonId))
	if !errors.Is(err, ErrChargeNotFound) {
		return err
	}

	profile, err := s.repo.GetBillingProfileByStudent(ctx, studentId)
	if err != nil {
		return err
	}
	_, err = s.repo.CreateCharge(ctx, CreateChargeInput{
		StudentID:   studentId,
		AmountCents: profile.DefaultRateCents,
		Description: "Lesson on " + lessonDate.Format("January 2, 2006"),
		SourceType:  CSLesson,
		SourceID:    lessonSourceID(lessonId),
		ChargeDate:  lessonDate,
	})
	return err
}

// VoidLessonCharge does nothing if the lesson has no active charge
func (s *service) VoidLessonCharge(ctx context.Context, lessonId int64) error {
	charge, err := s.repo.GetActiveChargeBySource(ctx, CSLesson, lessonSourceID(lessonId))
	if errors.Is(err, ErrChargeNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.repo.VoidCharge(ctx, charge.ID, s.now())
	return err
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// statusChanges lists where a payment can go from each status. Bounced and
// refunded are final
var statusChanges = map[PaymentStatus][]PaymentStatus{
	PSPending: {PSCleared, PSBounced},
	PSCleared: {PSRefunded},
}

// toAccountBalance is the balance formula: only cleared payments count against
// what was charged
func toAccountBalance(studentId uuid.UUID, totals LedgerTotals) AccountBalance {
	return AccountBalance{
		StudentID:    studentId,
		BalanceCents: totals.ChargedCents - totals.ClearedCents,
		Totals:       totals,
	}
}

func (s *service) checkStudentExists(ctx context.Context, id uuid.UUID) error {
	exists, err := s.students.StudentExists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrStudentNotFound
	}
	return nil
}

func (s *service) getActivePayment(ctx context.Context, id uuid.UUID) (Payment, error) {
	payment, err := s.repo.GetPayment(ctx, id)
	if err != nil {
		return Payment{}, err
	}
	if payment.VoidedAt != nil {
		return Payment{}, ErrPaymentNotActive
	}
	return payment, nil
}

func lessonSourceID(lessonId int64) string {
	return strconv.FormatInt(lessonId, 10)
}

// detailsMatch reports whether exactly the details that the method needs are set
func detailsMatch(input AddPaymentMethodInput) bool {
	return (input.Zelle != nil) == (input.Method == TMZelle) &&
		(input.PaypalHandle != nil) == (input.Method == TMPaypal) &&
		(input.VenmoUsername != nil) == (input.Method == TMVenmo)
}

func countSet(set ...bool) int {
	count := 0
	for _, isSet := range set {
		if isSet {
			count++
		}
	}
	return count
}
