package payments

import (
	"api/internal/platform/httpx"
	"api/internal/platform/list"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error, msg string) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrBillingProfileNotFound), errors.Is(err, ErrPaymentMethodNotFound),
		errors.Is(err, ErrPaymentNotFound), errors.Is(err, ErrChargeNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)

	case errors.Is(err, ErrBillingProfileExists), errors.Is(err, ErrPaymentMethodExists), errors.Is(err, ErrIdempotencyKeyReused),
		errors.Is(err, ErrPaymentNotActive), errors.Is(err, ErrChargeExists), errors.Is(err, ErrChargeNotActive):
		http.Error(w, err.Error(), http.StatusConflict)

	case errors.Is(err, ErrInvalidPaymentMethodDetails), errors.Is(err, ErrInvalidNewPaymentStatus),
		errors.Is(err, ErrInvalidChargeSource), errors.Is(err, ErrInvalidDateRange):
		http.Error(w, err.Error(), http.StatusBadRequest)

	default:
		slog.ErrorContext(r.Context(), msg, "error", err)
		http.Error(w, msg, http.StatusInternalServerError)
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Billing profiles
	mux.HandleFunc("POST /billing-profiles", h.handleCreateBillingProfile)
	mux.HandleFunc("GET /billing-profiles", h.handleListBillingProfiles)
	mux.HandleFunc("GET /billing-profiles/missing", h.handleListMissingBillingProfiles)
	mux.HandleFunc("PATCH /billing-profiles/{id}", h.handlePatchBillingProfile)
	mux.HandleFunc("DELETE /billing-profiles/{id}", h.handleDeleteBillingProfile)

	// Payment methods
	mux.HandleFunc("POST /billing-profiles/{id}/payment-methods", h.handleAddPaymentMethod)
	mux.HandleFunc("GET /billing-profiles/{id}/payment-methods", h.handleListPaymentMethods)
	mux.HandleFunc("PUT /payment-methods/{id}", h.handleUpdatePaymentMethod)
	mux.HandleFunc("DELETE /payment-methods/{id}", h.handleDeletePaymentMethod)

	// Payments
	mux.HandleFunc("POST /payments", h.handleRecordPayment)
	mux.HandleFunc("GET /payments", h.handleListPayments)
	mux.HandleFunc("GET /payments/pending", h.handleListPendingPayments)
	mux.HandleFunc("GET /payments/received", h.handleGetReceived)
	mux.HandleFunc("GET /payments/{id}", h.handleGetPayment)
	mux.HandleFunc("PATCH /payments/{id}", h.handlePatchPayment)
	mux.HandleFunc("POST /payments/{id}/void", h.handleVoidPayment)

	// Charges
	mux.HandleFunc("POST /charges", h.handleAddCharge)
	mux.HandleFunc("GET /charges", h.handleListCharges)
	mux.HandleFunc("POST /charges/{id}/replace", h.handleReplaceCharge)
	mux.HandleFunc("POST /charges/{id}/void", h.handleVoidCharge)

	// Every student's balance
	mux.HandleFunc("GET /balances", h.handleListBalances)

	// One student's billing
	mux.HandleFunc("GET /students/{id}/billing-profile", h.handleGetStudentBillingProfile)
	mux.HandleFunc("GET /students/{id}/payments", h.handleListStudentPayments)
	mux.HandleFunc("GET /students/{id}/charges", h.handleListStudentCharges)
	mux.HandleFunc("GET /students/{id}/balance", h.handleGetStudentBalance)
}

// ---------------------------------------------------------------------------
// Billing profiles
// ---------------------------------------------------------------------------

func (h *Handler) handleCreateBillingProfile(w http.ResponseWriter, r *http.Request) {
	body, ok := httpx.ReadBody[CreateBillingProfileRequest](w, r)
	if !ok {
		return
	}

	profile, err := h.service.CreateBillingProfile(r.Context(), CreateBillingProfileInput{
		StudentID:        body.StudentID,
		DefaultRateCents: *body.DefaultRateCents,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to create billing profile")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, BillingProfileResponse(profile))
}

func (h *Handler) handleListBillingProfiles(w http.ResponseWriter, r *http.Request) {
	profiles, err := h.service.ListBillingProfiles(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to list billing profiles")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(profiles, toBillingProfileSummaryResponse))
}

func (h *Handler) handleListMissingBillingProfiles(w http.ResponseWriter, r *http.Request) {
	studentIds, err := h.service.ListStudentsWithoutBillingProfile(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to list students without a billing profile")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, MissingBillingProfilesResponse{StudentIDs: studentIds})
}

func (h *Handler) handleGetStudentBillingProfile(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	profile, err := h.service.GetBillingProfile(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to get billing profile")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, BillingProfileResponse(profile))
}

func (h *Handler) handlePatchBillingProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "billing profile")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[PatchBillingProfileRequest](w, r)
	if !ok {
		return
	}

	profile, err := h.service.UpdateBillingProfile(r.Context(), UpdateBillingProfileInput{
		ID:                       id,
		DefaultRateCents:         body.DefaultRateCents,
		PreferredPaymentMethodID: body.PreferredPaymentMethodID,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update billing profile")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, BillingProfileResponse(profile))
}

func (h *Handler) handleDeleteBillingProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "billing profile")
	if !ok {
		return
	}

	if err := h.service.DeleteBillingProfile(r.Context(), id); err != nil {
		h.writeError(w, r, err, "Failed to delete billing profile")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------------------
// Payment methods
// ---------------------------------------------------------------------------

func (h *Handler) handleAddPaymentMethod(w http.ResponseWriter, r *http.Request) {
	billingProfileId, ok := httpx.ReadUUID(w, r, "id", "billing profile")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[AddPaymentMethodRequest](w, r)
	if !ok {
		return
	}

	method, err := h.service.AddPaymentMethod(r.Context(), AddPaymentMethodInput{
		BillingProfileID: billingProfileId,
		Method:           body.Method,
		Zelle:            (*ZelleDetails)(body.Zelle),
		PaypalHandle:     body.PaypalHandle,
		VenmoUsername:    body.VenmoUsername,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to add payment method")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, toPaymentMethodResponse(method))
}

func (h *Handler) handleListPaymentMethods(w http.ResponseWriter, r *http.Request) {
	billingProfileId, ok := httpx.ReadUUID(w, r, "id", "billing profile")
	if !ok {
		return
	}

	methods, err := h.service.ListPaymentMethods(r.Context(), billingProfileId)
	if err != nil {
		h.writeError(w, r, err, "Failed to list payment methods")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(methods, toPaymentMethodResponse))
}

func (h *Handler) handleUpdatePaymentMethod(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "payment method")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[UpdatePaymentMethodRequest](w, r)
	if !ok {
		return
	}

	err := h.service.UpdatePaymentMethod(r.Context(), UpdatePaymentMethodInput{
		ID:            id,
		Zelle:         (*ZelleDetails)(body.Zelle),
		PaypalHandle:  body.PaypalHandle,
		VenmoUsername: body.VenmoUsername,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update payment method")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleDeletePaymentMethod(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "payment method")
	if !ok {
		return
	}

	if err := h.service.DeletePaymentMethod(r.Context(), id); err != nil {
		h.writeError(w, r, err, "Failed to delete payment method")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

func (h *Handler) handleRecordPayment(w http.ResponseWriter, r *http.Request) {
	idempotencyKey, ok := readIdempotencyKey(w, r)
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[RecordPaymentRequest](w, r)
	if !ok {
		return
	}

	payment, err := h.service.RecordPayment(r.Context(), RecordPaymentInput{
		IdempotencyKey:    idempotencyKey,
		StudentID:         body.StudentID,
		AmountCents:       body.AmountCents,
		Method:            body.Method,
		Status:            body.Status,
		ExternalReference: body.ExternalReference,
		ReceivedAt:        body.ReceivedAt,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to record payment")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, toPaymentResponse(payment))
}

func (h *Handler) handleGetPayment(w http.ResponseWriter, r *http.Request) {
	h.respondWithPayment(w, r, h.service.GetPayment, "Failed to get payment")
}

func (h *Handler) handleListPayments(w http.ResponseWriter, r *http.Request) {
	startsAt, ok := httpx.ReadOptionalTimeQuery(w, r, "starts_at")
	if !ok {
		return
	}
	endsAt, ok := httpx.ReadOptionalTimeQuery(w, r, "ends_at")
	if !ok {
		return
	}

	payments, err := h.service.ListPayments(r.Context(), startsAt, endsAt)
	if err != nil {
		h.writeError(w, r, err, "Failed to list payments")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(payments, toPaymentResponse))
}

func (h *Handler) handleListPendingPayments(w http.ResponseWriter, r *http.Request) {
	payments, err := h.service.ListPendingPayments(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to list pending payments")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(payments, toPaymentResponse))
}

func (h *Handler) handleGetReceived(w http.ResponseWriter, r *http.Request) {
	startsAt, ok := httpx.ReadTimeQuery(w, r, "starts_at")
	if !ok {
		return
	}
	endsAt, ok := httpx.ReadTimeQuery(w, r, "ends_at")
	if !ok {
		return
	}

	cents, err := h.service.GetReceivedCents(r.Context(), startsAt, endsAt)
	if err != nil {
		h.writeError(w, r, err, "Failed to add up received payments")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, ReceivedResponse{ReceivedCents: cents})
}

func (h *Handler) handlePatchPayment(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "payment")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[PatchPaymentRequest](w, r)
	if !ok {
		return
	}

	payment, err := h.service.UpdatePayment(r.Context(), UpdatePaymentInput{
		ID:                id,
		AmountCents:       body.AmountCents,
		Method:            body.Method,
		Status:            body.Status,
		ExternalReference: body.ExternalReference,
		ReceivedAt:        body.ReceivedAt,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update payment")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toPaymentResponse(payment))
}

func (h *Handler) handleVoidPayment(w http.ResponseWriter, r *http.Request) {
	h.respondWithPayment(w, r, h.service.VoidPayment, "Failed to void payment")
}

func (h *Handler) handleListStudentPayments(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	payments, err := h.service.ListPaymentsByStudent(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to list student's payments")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(payments, toPaymentResponse))
}

// ---------------------------------------------------------------------------
// Charges
// ---------------------------------------------------------------------------

func (h *Handler) handleAddCharge(w http.ResponseWriter, r *http.Request) {
	idempotencyKey, ok := readIdempotencyKey(w, r)
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[AddChargeRequest](w, r)
	if !ok {
		return
	}
	chargeDate, _ := time.Parse(time.DateOnly, body.ChargeDate) // Validate already checked it

	charge, err := h.service.AddCharge(r.Context(), AddChargeInput{
		IdempotencyKey: idempotencyKey,
		StudentID:      body.StudentID,
		AmountCents:    body.AmountCents,
		Description:    body.Description,
		SourceType:     body.SourceType,
		ChargeDate:     chargeDate,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to add charge")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, toChargeResponse(charge))
}

// handleReplaceCharge returns the new charge, which has a different id
func (h *Handler) handleListCharges(w http.ResponseWriter, r *http.Request) {
	startsOn, ok := httpx.ReadOptionalDateQuery(w, r, "starts_on")
	if !ok {
		return
	}
	endsOn, ok := httpx.ReadOptionalDateQuery(w, r, "ends_on")
	if !ok {
		return
	}

	charges, err := h.service.ListCharges(r.Context(), startsOn, endsOn)
	if err != nil {
		h.writeError(w, r, err, "Failed to list charges")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(charges, toChargeResponse))
}

func (h *Handler) handleReplaceCharge(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "charge")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[ReplaceChargeRequest](w, r)
	if !ok {
		return
	}

	charge, err := h.service.ReplaceCharge(r.Context(), ReplaceChargeInput{
		ID:          id,
		AmountCents: *body.AmountCents,
		Description: body.Description,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to replace charge")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, toChargeResponse(charge))
}

func (h *Handler) handleVoidCharge(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "charge")
	if !ok {
		return
	}

	charge, err := h.service.VoidCharge(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, "Failed to void charge")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toChargeResponse(charge))
}

func (h *Handler) handleListStudentCharges(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	charges, err := h.service.ListChargesByStudent(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to list student's charges")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(charges, toChargeResponse))
}

// ---------------------------------------------------------------------------
// Balances
// ---------------------------------------------------------------------------

func (h *Handler) handleGetStudentBalance(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	balance, err := h.service.GetAccountBalance(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to get student's balance")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toAccountBalanceResponse(balance))
}

func (h *Handler) handleListBalances(w http.ResponseWriter, r *http.Request) {
	balances, err := h.service.ListAccountBalances(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to list balances")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(balances, toAccountBalanceResponse))
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// respondWithPayment handles the routes that take a payment id and no body, and
// return the payment
func (h *Handler) respondWithPayment(w http.ResponseWriter, r *http.Request, action func(context.Context, uuid.UUID) (Payment, error), msg string) {
	id, ok := httpx.ReadUUID(w, r, "id", "payment")
	if !ok {
		return
	}

	payment, err := action(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, msg)
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toPaymentResponse(payment))
}

// readIdempotencyKey reads the key that stops a double-click or a retry from
// saving the same thing twice. The UI makes one when the form opens
func readIdempotencyKey(w http.ResponseWriter, r *http.Request) (key uuid.UUID, ok bool) {
	key, err := uuid.Parse(r.Header.Get("Idempotency-Key"))
	if err != nil {
		http.Error(w, "Idempotency-Key header is required and must be a UUID", http.StatusBadRequest)
		return uuid.Nil, false
	}
	return key, true
}

func toBillingProfileSummaryResponse(summary BillingProfileSummary) BillingProfileSummaryResponse {
	response := BillingProfileSummaryResponse{
		BillingProfileResponse: BillingProfileResponse(summary.Profile),
	}
	if summary.PreferredMethod != nil {
		method := toPaymentMethodResponse(*summary.PreferredMethod)
		response.PreferredPaymentMethod = &method
	}
	return response
}

func toPaymentMethodResponse(method PaymentMethod) PaymentMethodResponse {
	return PaymentMethodResponse{
		ID:               method.ID,
		BillingProfileID: method.BillingProfileID,
		Method:           method.Method,
		IsPreferred:      method.IsPreferred,
		Zelle:            (*ZelleBody)(method.Zelle),
		PaypalHandle:     method.PaypalHandle,
		VenmoUsername:    method.VenmoUsername,
		CreatedAt:        method.CreatedAt,
	}
}

func toPaymentResponse(payment Payment) PaymentResponse {
	return PaymentResponse(payment)
}

func toChargeResponse(charge Charge) ChargeResponse {
	return ChargeResponse{
		ID:          charge.ID,
		StudentID:   charge.StudentID,
		AmountCents: charge.AmountCents,
		Description: charge.Description,
		SourceType:  charge.SourceType,
		SourceID:    charge.SourceID,
		ChargeDate:  charge.ChargeDate.Format(time.DateOnly),
		CreatedAt:   charge.CreatedAt,
		VoidedAt:    charge.VoidedAt,
	}
}

func toAccountBalanceResponse(balance AccountBalance) AccountBalanceResponse {
	return AccountBalanceResponse{
		StudentID:     balance.StudentID,
		BalanceCents:  balance.BalanceCents,
		ChargedCents:  balance.Totals.ChargedCents,
		PendingCents:  balance.Totals.PendingCents,
		ClearedCents:  balance.Totals.ClearedCents,
		BouncedCents:  balance.Totals.BouncedCents,
		RefundedCents: balance.Totals.RefundedCents,
		Unpaid:        list.Map(balance.Unpaid, toUnpaidChargeResponse),
		LastPayment:   (*PaymentResponse)(balance.LastPayment),
	}
}

func toUnpaidChargeResponse(unpaid UnpaidCharge) UnpaidChargeResponse {
	return UnpaidChargeResponse{
		ChargeResponse: toChargeResponse(unpaid.Charge),
		UnpaidCents:    unpaid.UnpaidCents,
	}
}
