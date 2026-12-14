-- name: CreateBillingProfile :one
-- Inserts a new billing profile and returns the created record
INSERT INTO payments.billing_profiles (student_id,
                                       default_rate,
                                       preferred_transaction_method,
                                       payment_details,
                                       account_balance)
VALUES (@student_id, @default_rate, @preferred_transaction_method, @payment_details, @account_balance) RETURNING
  *;

-- name: CreatePaymentLog :one
-- Inserts a new payment log and returns the created record
INSERT INTO payments.payment_logs (student_id,
                                   lesson_occurrence_id,
                                   amount,
                                   transaction_method,
                                   is_paid)
VALUES (@student_id, @lesson_occurence_id, @amount, @transaction_method, @is_paid) RETURNING
  *;

-- name: GetBillingProfileByStudent :one
-- Retrieves a billing profile associated with a student
SELECT *
FROM payments.billing_profiles
WHERE student_id = @student_id LIMIT 1;

-- name: GetAllPayments :many
-- Retrieves all payments ordered by lesson date
SELECT *
FROM payments.payment_logs
ORDER BY created_at ASC LIMIT
  1000;

-- name: GetPaymentsByStudent :many
-- Retrieves all payment logs associated with a student ordered by date
SELECT *
FROM payments.payment_logs
WHERE student_id = @student_id
ORDER BY created_at ASC LIMIT
  1000;

-- name: GetPaymentByLesson :one
-- Retrieves a payment log associated with a lesson
SELECT *
FROM payments.payment_logs
WHERE lesson_occurrence_id = @lesson_occurrence_id LIMIT
  1;

-- name: UpdateBillingProfile :one
-- Updates a billing profile and returns the created record
UPDATE payments.billing_profiles
SET default_rate                 = COALESCE(sqlc.narg(default_rate), default_rate),
    preferred_transaction_method = COALESCE(sqlc.narg(preferred_transaction_method), preferred_transaction_method),
    WHERE id = @id RETURNING
  *;

-- name: UpdatePaymentLog :one
-- Updates a payment log and returns the created record
UPDATE payments.payment_logs
SET amount             = COALESCE(sqlc.narg(amount), amount),
    transaction_method = COALESCE(sqlc.narg(transaction_method), transaction_method),
    is_paid            = COALESCE(sqlc.narg(is_paid), is_paid),
    WHERE id = @id RETURNING
  *;

-- name: DeleteBillingProfile :exec
-- Removes a billing profile from the database
DELETE
FROM payments.billing_profiles
WHERE id = @id;

-- name: DeletePaymentLog :exec
-- Removes a payment log from the database
DELETE
FROM payments.payment_logs
WHERE id = @id;
