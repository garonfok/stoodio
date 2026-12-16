-- name: CreateBillingProfile :one
-- Inserts a new billing profile and returns the created record
INSERT INTO
  payments.billing_profiles (student_id, default_rate)
VALUES
  (sqlc.arg (student_id), sqlc.arg (default_rate))
RETURNING
  *;

-- name: CreatePaymentMethod :one
-- Inserts a new payment method and returns the created record
INSERT INTO
  payments.payment_methods (billing_profile_id, method)
VALUES
  (sqlc.arg (billing_profile_id), sqlc.arg (method))
RETURNING
  *;

-- name: CreatePaymentMethodZelle :one
-- Inserts a new Zelle payment method and returns the created record
INSERT INTO
  payments.payment_method_zelle (
    payment_method_id,
    recipient_name,
    phone_number,
    email,
    zelle_tag
  )
VALUES
  (
    sqlc.arg (payment_method_id),
    sqlc.arg (recipient_name),
    sqlc.narg (phone_number),
    sqlc.narg (email),
    sqlc.narg (zelle_tag)
  )
RETURNING
  *;

-- name: CreatePaymentMethodPaypal :one
-- Inserts a new Paypal payment method and returns the created record
INSERT INTO
  payments.payment_method_paypal (payment_method_id, handle)
VALUES
  (sqlc.arg (payment_method_id), sqlc.arg (handle))
RETURNING
  *;

-- name: CreatePaymentMethodVenmo :one
-- Inserts a new Venmo payment method and returns the created record
INSERT INTO
  payments.payment_method_venmo (payment_method_id, username)
VALUES
  (sqlc.arg (payment_method_id), sqlc.arg (username))
RETURNING
  *;

-- name: GetBillingProfileByStudent :one
-- Retrieves a billing profile associated with a student
SELECT
  *
FROM
  payments.billing_profiles
WHERE
  student_id = sqlc.arg (student_id);

-- name: UpdateBillingProfile :one
-- Updates a billing profile and returns the updated record
UPDATE payments.billing_profiles
SET
  default_rate = CASE
    WHEN sqlc.arg ('update_default_rate')::boolean THEN sqlc.arg ('default_rate')::NUMERIC(10, 2)
    ELSE default_rate
  END,
  preferred_payment_method_id = CASE
    WHEN sqlc.arg ('update_preferred_payment_method_id')::boolean THEN sqlc.narg ('preferred_payment_method_id')::UUID
    ELSE preferred_payment_method_id
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: DeleteBillingProfile :one
-- Removes a billing profile from the database
DELETE FROM payments.billing_profiles
WHERE
  id = sqlc.arg (id)
RETURNING
  id;
