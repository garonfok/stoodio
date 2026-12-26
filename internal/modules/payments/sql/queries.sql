-- name: CreateBillingProfile :one
-- Inserts a new billing profile and returns the created record
INSERT INTO
  payments.billing_profiles (student_id, default_rate_cents)
VALUES
  (sqlc.arg (student_id), sqlc.arg (default_rate_cents))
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

-- name: CreatePayment :one
-- Inserts a new payment and returns the created record. Returns no rows if the
-- idempotency key was already used
INSERT INTO
  payments.payments (
    idempotency_key,
    student_id,
    amount_cents,
    transaction_method,
    status,
    external_reference,
    received_at,
    settled_at
  )
VALUES
  (
    sqlc.arg (idempotency_key),
    sqlc.arg (student_id),
    sqlc.arg (amount_cents),
    sqlc.arg (transaction_method),
    COALESCE(
      sqlc.narg (status)::payments.payment_status,
      'pending'
    ),
    sqlc.narg (external_reference),
    COALESCE(
      sqlc.narg (received_at)::TIMESTAMPTZ,
      CURRENT_TIMESTAMP
    ),
    sqlc.narg (settled_at)
  )
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING
  *;

-- name: CreateCharge :one
-- Creates a new charge and returns the created record
INSERT INTO
  payments.charges (
    student_id,
    amount_cents,
    description,
    source_type,
    source_id,
    charge_date
  )
VALUES
  (
    sqlc.arg (student_id),
    sqlc.arg (amount_cents),
    sqlc.arg (description),
    sqlc.arg (source_type),
    sqlc.arg (source_id),
    sqlc.arg (charge_date)
  )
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
  default_rate_cents = CASE
    WHEN sqlc.arg (update_default_rate_cents)::BOOLEAN THEN sqlc.arg (default_rate_cents)::BIGINT
    ELSE default_rate_cents
  END,
  preferred_payment_method_id = CASE
    WHEN sqlc.arg (update_preferred_payment_method_id)::BOOLEAN THEN sqlc.narg (preferred_payment_method_id)::UUID
    ELSE preferred_payment_method_id
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: VoidPayment :one
-- Voids a payment and returns the updated record. Returns no rows if it doesn't
-- exist or is already voided
UPDATE payments.payments
SET
  voided_at = sqlc.arg (voided_at)::TIMESTAMPTZ
WHERE
  id = sqlc.arg (id)
  AND voided_at IS NULL
RETURNING
  *;

-- name: VoidCharge :one
-- Voids a charge and returns the updated record. Returns no rows if it doesn't
-- exist or is already voided
UPDATE payments.charges
SET
  voided_at = sqlc.arg (voided_at)::TIMESTAMPTZ
WHERE
  id = sqlc.arg (id)
  AND voided_at IS NULL
RETURNING
  *;

-- name: UpdatePaymentMethodZelle :one
-- Replaces a Zelle payment method's details and returns the updated record
UPDATE payments.payment_method_zelle
SET
  recipient_name = sqlc.arg (recipient_name),
  phone_number = sqlc.narg (phone_number),
  email = sqlc.narg (email),
  zelle_tag = sqlc.narg (zelle_tag)
WHERE
  payment_method_id = sqlc.arg (payment_method_id)
RETURNING
  *;

-- name: UpdatePaymentMethodPaypal :one
-- Replaces a Paypal payment method's handle and returns the updated record
UPDATE payments.payment_method_paypal
SET
  handle = sqlc.arg (handle)
WHERE
  payment_method_id = sqlc.arg (payment_method_id)
RETURNING
  *;

-- name: UpdatePaymentMethodVenmo :one
-- Replaces a Venmo payment method's username and returns the updated record
UPDATE payments.payment_method_venmo
SET
  username = sqlc.arg (username)
WHERE
  payment_method_id = sqlc.arg (payment_method_id)
RETURNING
  *;

-- name: UpdatePayment :one
-- Updates a payment and returns the updated record. Returns no rows if it
-- doesn't exist or is voided
UPDATE payments.payments
SET
  amount_cents = CASE
    WHEN sqlc.arg (update_amount_cents)::BOOLEAN THEN sqlc.arg (amount_cents)::BIGINT
    ELSE amount_cents
  END,
  transaction_method = CASE
    WHEN sqlc.arg (update_transaction_method)::BOOLEAN THEN sqlc.arg (transaction_method)::payments.transaction_method
    ELSE transaction_method
  END,
  external_reference = CASE
    WHEN sqlc.arg (update_external_reference)::BOOLEAN THEN sqlc.narg (external_reference)::TEXT
    ELSE external_reference
  END,
  received_at = CASE
    WHEN sqlc.arg (update_received_at)::BOOLEAN THEN sqlc.arg (received_at)::TIMESTAMPTZ
    ELSE received_at
  END
WHERE
  id = sqlc.arg (id)
  AND voided_at IS NULL
RETURNING
  *;

-- name: UpdatePaymentStatus :one
-- Updates a payment status and returns the updated record
UPDATE payments.payments
SET
  status = sqlc.arg (status)::payments.payment_status,
  settled_at = sqlc.narg (settled_at)::TIMESTAMPTZ
WHERE
  id = sqlc.arg (id)
  AND status = sqlc.arg (expected_status)::payments.payment_status
  AND voided_at IS NULL
RETURNING
  *;

-- name: ListPaymentMethodsByBillingProfile :many
-- Retrieves a billing profile's payment methods with their details
SELECT
  m.id,
  m.billing_profile_id,
  m.method,
  m.created_at,
  COALESCE(bp.preferred_payment_method_id = m.id, FALSE)::BOOLEAN AS is_preferred,
  z.recipient_name AS zelle_recipient_name,
  z.phone_number AS zelle_phone_number,
  z.email AS zelle_email,
  z.zelle_tag,
  p.handle AS paypal_handle,
  v.username AS venmo_username
FROM
  payments.payment_methods m
  INNER JOIN payments.billing_profiles bp ON bp.id = m.billing_profile_id
  LEFT JOIN payments.payment_method_zelle z ON z.payment_method_id = m.id
  LEFT JOIN payments.payment_method_paypal p ON p.payment_method_id = m.id
  LEFT JOIN payments.payment_method_venmo v ON v.payment_method_id = m.id
WHERE
  m.billing_profile_id = sqlc.arg (billing_profile_id)
ORDER BY
  is_preferred DESC,
  m.created_at ASC;

-- name: GetPayment :one
-- Retrieves a payment by its id
SELECT
  *
FROM
  payments.payments
WHERE
  id = sqlc.arg (id);

-- name: GetPaymentByIdempotencyKey :one
-- Retrieves the payment that was created with an idempotency key
SELECT
  *
FROM
  payments.payments
WHERE
  idempotency_key = sqlc.arg (idempotency_key);

-- name: ListPaymentsByStudent :many
-- Retrieves all payments associated with a student id, including voided ones
SELECT
  *
FROM
  payments.payments
WHERE
  student_id = sqlc.arg (student_id)
ORDER BY
  received_at DESC,
  id DESC;

-- name: GetCharge :one
-- Retrieves a charge by its id
SELECT
  *
FROM
  payments.charges
WHERE
  id = sqlc.arg (id);

-- name: GetActiveChargeBySource :one
-- Retrieves the charge for a source that hasn't been voided. There is at most one
SELECT
  *
FROM
  payments.charges
WHERE
  source_type = sqlc.arg (source_type)
  AND source_id = sqlc.arg (source_id)
  AND voided_at IS NULL;

-- name: ListChargesByStudent :many
-- Retrieves all charges associated with a student id, including voided ones
SELECT
  *
FROM
  payments.charges
WHERE
  student_id = sqlc.arg (student_id)
ORDER BY
  charge_date DESC,
  id DESC;

-- name: GetLedgerTotals :one
-- Retrieves the sum of a student's charges, and payments by status. Leaves out
-- anything voided
SELECT
  COALESCE(
    (
      SELECT
        SUM(c.amount_cents)
      FROM
        payments.charges c
      WHERE
        c.student_id = sqlc.arg (student_id)
        AND c.voided_at IS NULL
    ),
    0
  )::BIGINT AS charged_cents,
  COALESCE(
    SUM(p.amount_cents) FILTER (
      WHERE
        p.status = 'pending'
    ),
    0
  )::BIGINT AS pending_cents,
  COALESCE(
    SUM(p.amount_cents) FILTER (
      WHERE
        p.status = 'cleared'
    ),
    0
  )::BIGINT AS cleared_cents,
  COALESCE(
    SUM(p.amount_cents) FILTER (
      WHERE
        p.status = 'bounced'
    ),
    0
  )::BIGINT AS bounced_cents,
  COALESCE(
    SUM(p.amount_cents) FILTER (
      WHERE
        p.status = 'refunded'
    ),
    0
  )::BIGINT AS refunded_cents
FROM
  payments.payments p
WHERE
  p.student_id = sqlc.arg (student_id)
  AND p.voided_at IS NULL;

-- name: ListLedgerTotals :many
-- Sums each student's charges, and payments by status. Leaves out anything voided
WITH
  charge_totals AS (
    SELECT
      student_id,
      SUM(amount_cents) AS charged_cents
    FROM
      payments.charges
    WHERE
      voided_at IS NULL
    GROUP BY
      student_id
  ),
  payment_totals AS (
    SELECT
      student_id,
      SUM(amount_cents) FILTER (
        WHERE
          status = 'pending'
      ) AS pending_cents,
      SUM(amount_cents) FILTER (
        WHERE
          status = 'cleared'
      ) AS cleared_cents,
      SUM(amount_cents) FILTER (
        WHERE
          status = 'bounced'
      ) AS bounced_cents,
      SUM(amount_cents) FILTER (
        WHERE
          status = 'refunded'
      ) AS refunded_cents
    FROM
      payments.payments
    WHERE
      voided_at IS NULL
    GROUP BY
      student_id
  ),
  student_ids AS (
    SELECT
      student_id
    FROM
      payments.billing_profiles
    UNION
    SELECT
      student_id
    FROM
      charge_totals
    UNION
    SELECT
      student_id
    FROM
      payment_totals
  )
SELECT
  s.student_id,
  bp.id AS billing_profile_id,
  COALESCE(c.charged_cents, 0)::BIGINT AS charged_cents,
  COALESCE(p.pending_cents, 0)::BIGINT AS pending_cents,
  COALESCE(p.cleared_cents, 0)::BIGINT AS cleared_cents,
  COALESCE(p.bounced_cents, 0)::BIGINT AS bounced_cents,
  COALESCE(p.refunded_cents, 0)::BIGINT AS refunded_cents
FROM
  student_ids s
  LEFT JOIN payments.billing_profiles bp ON bp.student_id = s.student_id
  LEFT JOIN charge_totals c ON c.student_id = s.student_id
  LEFT JOIN payment_totals p ON p.student_id = s.student_id
ORDER BY
  s.student_id;

-- name: DeleteBillingProfile :execrows
-- Removes a billing profile from the database
DELETE FROM payments.billing_profiles
WHERE
  id = sqlc.arg (id);

-- name: DeletePaymentMethod :execrows
-- Removes a payment method and its details; clears it as the preferred method if needed
DELETE FROM payments.payment_methods
WHERE
  id = sqlc.arg (id);
