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
	ListBillingProfiles(ctx context.Context) ([]BillingProfileSummary, error)
	ListStudentsWithoutBillingProfile(ctx context.Context) ([]uuid.UUID, error)

	// Payment methods
	AddPaymentMethod(ctx context.Context, input AddPaymentMethodInput) (PaymentMethod, error)
	ListPaymentMethods(ctx context.Context, billingProfileId uuid.UUID) ([]PaymentMethod, error)
	UpdatePaymentMethod(ctx context.Context, input UpdatePaymentMethodInput) error
	DeletePaymentMethod(ctx context.Context, id uuid.UUID) error

	// Payments
	RecordPayment(ctx context.Context, input RecordPaymentInput) (Payment, error)
	GetPayment(ctx context.Context, id uuid.UUID) (Payment, error)
	ListPayments(ctx context.Context, startsAt *time.Time, endsAt *time.Time) ([]Payment, error)
	ListPaymentsByStudent(ctx context.Context, studentId uuid.UUID) ([]Payment, error)
	ListPendingPayments(ctx context.Context) ([]Payment, error)
	GetReceivedCents(ctx context.Context, startsAt time.Time, endsAt time.Time) (int64, error)
	UpdatePayment(ctx context.Context, input UpdatePaymentInput) (Payment, error)
	VoidPayment(ctx context.Context, id uuid.UUID) (Payment, error)

	// Charges
	AddCharge(ctx context.Context, input AddChargeInput) (Charge, error)
	ListCharges(ctx context.Context, startsOn *time.Time, endsOn *time.Time) ([]Charge, error)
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

// ListBillingProfiles lists every student's rate and how they usually pay
func (s *service) ListBillingProfiles(ctx context.Context) ([]BillingProfileSummary, error) {
	profiles, err := s.repo.ListBillingProfiles(ctx)
	if err != nil {
		return nil, err
	}
	methods, err := s.repo.ListPreferredPaymentMethods(ctx)
	if err != nil {
		return nil, err
	}

	return list.Map(profiles, func(profile BillingProfile) BillingProfileSummary {
		summary := BillingProfileSummary{Profile: profile}
		for _, method := range methods {
			if method.BillingProfileID == profile.ID {
				summary.PreferredMethod = &method
			}
		}
		return summary
	}), nil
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
// check starts as pending and anything else has already cleared. Give pending for
// a request that isn't paid yet, such as on Zelle.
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
		return Payment{}, ErrInvalidNewPaymentStatus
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

// ListPayments lists every student's payments, newest first. It includes startsAt
// but not endsAt, and nil leaves that end open. It leaves out voided ones
func (s *service) ListPayments(ctx context.Context, startsAt *time.Time, endsAt *time.Time) ([]Payment, error) {
	if err := checkRange(startsAt, endsAt); err != nil {
		return nil, err
	}
	return s.repo.ListPayments(ctx, startsAt, endsAt)
}

// ListPaymentsByStudent includes voided payments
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

// UpdatePayment corrects a payment, or says what happened to it: a check clears or
// bounces, a request is paid or declined, and money can be given back. Its status
// can go from any to any other, so a mistake can be fixed.
//
// Refunding doesn't void what the payment was for, so the student owes it again
func (s *service) UpdatePayment(ctx context.Context, input UpdatePaymentInput) (Payment, error) {
	payment, err := s.getActivePayment(ctx, input.ID)
	if err != nil {
		return Payment{}, err
	}
	return s.repo.UpdatePayment(ctx, input, settledAt(payment, input, s.now()))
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

// ListCharges lists every student's charges, newest first. It includes startsOn
// but not endsOn, and nil leaves that end open. It leaves out voided ones
func (s *service) ListCharges(ctx context.Context, startsOn *time.Time, endsOn *time.Time) ([]Charge, error) {
	if err := checkRange(startsOn, endsOn); err != nil {
		return nil, err
	}
	return s.repo.ListCharges(ctx, startsOn, endsOn)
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
	charges, err := s.repo.ListChargesByStudent(ctx, studentId)
	if err != nil {
		return AccountBalance{}, err
	}
	payments, err := s.repo.ListPaymentsByStudent(ctx, studentId)
	if err != nil {
		return AccountBalance{}, err
	}
	return toAccountBalance(studentId, totals, charges, payments), nil
}

// ListAccountBalances lists whoever owes the most first
func (s *service) ListAccountBalances(ctx context.Context) ([]AccountBalance, error) {
	students, err := s.repo.ListLedgerTotals(ctx)
	if err != nil {
		return nil, err
	}
	charges, err := s.repo.ListCharges(ctx, nil, nil)
	if err != nil {
		return nil, err
	}
	payments, err := s.repo.ListPayments(ctx, nil, nil)
	if err != nil {
		return nil, err
	}

	chargesOf := list.GroupBy(charges, func(charge Charge) uuid.UUID { return charge.StudentID })
	paymentsOf := list.GroupBy(payments, func(payment Payment) uuid.UUID { return payment.StudentID })
	balances := list.Map(students, func(student StudentLedgerTotals) AccountBalance {
		id := student.StudentID
		return toAccountBalance(id, student.Totals, chargesOf[id], paymentsOf[id])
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

// settledAt is when a payment will have gone through after an update, or nil if it
// hasn't. A check clears after the day it was received, and anything else goes
// through that day
func settledAt(payment Payment, input UpdatePaymentInput, now time.Time) *time.Time {
	status, method, receivedAt := payment.Status, payment.Method, payment.ReceivedAt
	if input.Status.Value != nil {
		status = *input.Status.Value
	}
	if input.Method.Value != nil {
		method = *input.Method.Value
	}
	if input.ReceivedAt.Value != nil {
		receivedAt = *input.ReceivedAt.Value
	}

	switch {
	case status == PSPending || status == PSBounced:
		return nil
	case status == PSRefunded:
		return payment.SettledAt // A refund keeps the time it originally cleared
	case method != TMCheck:
		return &receivedAt
	case payment.SettledAt != nil:
		return payment.SettledAt
	default:
		return &now
	}
}

// toAccountBalance is the balance formula: only cleared payments count against
// what was charged. charges and payments must be newest first
func toAccountBalance(studentId uuid.UUID, totals LedgerTotals, charges []Charge, payments []Payment) AccountBalance {
	balanceCents := totals.ChargedCents - totals.ClearedCents
	return AccountBalance{
		StudentID:    studentId,
		BalanceCents: balanceCents,
		Totals:       totals,
		Unpaid:       unpaidCharges(charges, balanceCents),
		LastPayment:  lastPayment(payments),
	}
}

// unpaidCharges lists what a balance is for, oldest first. Payments cover the
// oldest charges first, so it's the newest ones that add up to the balance. The
// oldest of those can be partly paid
func unpaidCharges(newestFirst []Charge, balanceCents int64) []UnpaidCharge {
	unpaid := []UnpaidCharge{}
	for _, charge := range newestFirst {
		cents := min(charge.AmountCents, balanceCents)
		if charge.VoidedAt != nil || cents <= 0 {
			continue
		}
		unpaid = append(unpaid, UnpaidCharge{Charge: charge, UnpaidCents: cents})
		balanceCents -= cents
	}
	slices.Reverse(unpaid)
	return unpaid
}

// lastPayment is the last time a student paid. A check counts before it clears,
// but a request doesn't until it's paid
func lastPayment(newestFirst []Payment) *Payment {
	for _, payment := range newestFirst {
		isWaitingCheck := payment.Status == PSPending && payment.Method == TMCheck
		if payment.VoidedAt == nil && (payment.Status == PSCleared || isWaitingCheck) {
			return &payment
		}
	}
	return nil
}

// checkRange allows a range with an open end
func checkRange(start *time.Time, end *time.Time) error {
	if start != nil && end != nil && !end.After(*start) {
		return ErrInvalidDateRange
	}
	return nil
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
