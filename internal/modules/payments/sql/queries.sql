-- name: CreateBillingProfile :one
-- Inserts a new billing profile and returns the created record
INSERT INTO
  payments.billing_profiles (
    student_id,
    default_rate,
    preferred_transaction_method,
    payment_details,
    account_balance
  )
VALUES
  (
    sqlc.arg (student_id),
    sqlc.arg (default_rate),
    sqlc.arg (preferred_transaction_method),
    sqlc.arg (payment_details),
    sqlc.arg (account_balance)
  )
RETURNING
  *;

-- name: CreatePaymentMethod: one
-- Inserts a new payment method and returns the created record
INSERT INTO
  payments.payment_methods (billing_profile_id, method)
VALUES
  (sqlc.arg (billing_profile_id), sqlc.arg (method))
RETURNING
  *;

-- name: CreatePaymentZelle: one
-- Inserts a new Zelle payment and returns the created record
INSERT INTO
  payments.payment_zelle (
    payment_method_id,
    method,
    recipient_name,
    phone_number,
    email,
    zelle_tag
  )
VALUES
  (
    sqlc.arg (payment_method_id),
    sqlc.arg (method),
    sqlc.arg (recipient_name),
    sqlc.arg (phone_number),
    sqlc.arg (email),
    sqlc.arg (zelle_tag)
  )
RETURNING
  *;

-- name: CreatePaymentPaypal: one
-- Inserts a new Paypal payment and returns the created record
-- name: CreatePaymentVenmo: one
-- Inserts a new Venmo payment and returns the created record
-- name: GetBillingProfileByStudent :one
-- Retrieves a billing profile associated with a student
SELECT
  *
FROM
  payments.billing_profiles
WHERE
  student_id = sqlc.arg (student_id)
LIMIT
  1;

-- name: UpdateBillingProfile :one
-- Updates a billing profile and returns the created record
UPDATE payments.billing_profiles
SET
  default_rate = COALESCE(sqlc.narg (default_rate), default_rate),
  preferred_transaction_method = COALESCE(
    sqlc.narg (preferred_transaction_method),
    preferred_transaction_method
  )
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: DeleteBillingProfile :exec
-- Removes a billing profile from the database
DELETE FROM payments.billing_profiles
WHERE
  id = sqlc.arg (id);
