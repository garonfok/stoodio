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

-- name: CreatePaymentMethodZelle :exec
-- Inserts a new Zelle payment method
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
  );

-- name: CreatePaymentMethodPaypal :exec
-- Inserts a new Paypal payment method
INSERT INTO
  payments.payment_method_paypal (payment_method_id, handle)
VALUES
  (sqlc.arg (payment_method_id), sqlc.arg (handle));

-- name: CreatePaymentMethodVenmo :exec
-- Inserts a new Venmo payment method
INSERT INTO
  payments.payment_method_venmo (payment_method_id, username)
VALUES
  (sqlc.arg (payment_method_id), sqlc.arg (username));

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
    sqlc.arg (status),
    sqlc.narg (external_reference),
    sqlc.arg (received_at),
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

-- name: ListBillingProfiles :many
-- Retrieves every student's billing profile
SELECT
  *
FROM
  payments.billing_profiles
ORDER BY
  created_at ASC,
  id ASC;

-- name: ListBilledStudentIDs :many
-- Retrieves the ids of students who have a billing profile
SELECT
  student_id
FROM
  payments.billing_profiles;

-- name: UpdateBillingProfile :one
-- Updates a billing profile and returns the updated record. Null leaves
-- the rate as it is
UPDATE payments.billing_profiles
SET
  default_rate_cents = COALESCE(sqlc.narg (default_rate_cents), default_rate_cents),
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
-- Replaces a Zelle payment method's details
UPDATE payments.payment_method_zelle
SET
  recipient_name = sqlc.arg (recipient_name),
  phone_number = sqlc.narg (phone_number),
  email = sqlc.narg (email),
  zelle_tag = sqlc.narg (zelle_tag)
WHERE
  payment_method_id = sqlc.arg (payment_method_id)
RETURNING
  payment_method_id;

-- name: UpdatePaymentMethodPaypal :one
-- Replaces a Paypal payment method's handle
UPDATE payments.payment_method_paypal
SET
  handle = sqlc.arg (handle)
WHERE
  payment_method_id = sqlc.arg (payment_method_id)
RETURNING
  payment_method_id;

-- name: UpdatePaymentMethodVenmo :one
-- Replaces a Venmo payment method's username
UPDATE payments.payment_method_venmo
SET
  username = sqlc.arg (username)
WHERE
  payment_method_id = sqlc.arg (payment_method_id)
RETURNING
  payment_method_id;

-- name: UpdatePayment :one
-- Updates a payment and returns the updated record. Returns no rows if it
-- doesn't exist or is voided. Null leaves a required field as it is, but clears
-- settled_at
UPDATE payments.payments
SET
  amount_cents = COALESCE(sqlc.narg (amount_cents), amount_cents),
  transaction_method = COALESCE(sqlc.narg (transaction_method), transaction_method),
  status = COALESCE(sqlc.narg (status), status),
  received_at = COALESCE(sqlc.narg (received_at), received_at),
  settled_at = sqlc.narg (settled_at)::TIMESTAMPTZ,
  external_reference = CASE
    WHEN sqlc.arg (update_external_reference)::BOOLEAN THEN sqlc.narg (external_reference)::TEXT
    ELSE external_reference
  END
WHERE
  id = sqlc.arg (id)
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

-- name: ListPreferredPaymentMethods :many
-- Retrieves the payment method each student usually uses, with its details
SELECT
  m.id,
  m.billing_profile_id,
  m.method,
  m.created_at,
  TRUE::BOOLEAN AS is_preferred,
  z.recipient_name AS zelle_recipient_name,
  z.phone_number AS zelle_phone_number,
  z.email AS zelle_email,
  z.zelle_tag,
  p.handle AS paypal_handle,
  v.username AS venmo_username
FROM
  payments.payment_methods m
  INNER JOIN payments.billing_profiles bp ON bp.preferred_payment_method_id = m.id
  LEFT JOIN payments.payment_method_zelle z ON z.payment_method_id = m.id
  LEFT JOIN payments.payment_method_paypal p ON p.payment_method_id = m.id
  LEFT JOIN payments.payment_method_venmo v ON v.payment_method_id = m.id;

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

-- name: ListPayments :many
-- Retrieves every student's payments, newest first. Leaves out voided ones. Null
-- leaves that end of the range open
SELECT
  *
FROM
  payments.payments
WHERE
  voided_at IS NULL
  AND (
    sqlc.narg (starts_at)::TIMESTAMPTZ IS NULL
    OR received_at >= sqlc.narg (starts_at)::TIMESTAMPTZ
  )
  AND (
    sqlc.narg (ends_at)::TIMESTAMPTZ IS NULL
    OR received_at < sqlc.narg (ends_at)::TIMESTAMPTZ
  )
ORDER BY
  received_at DESC,
  id DESC;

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

-- name: ListPendingPayments :many
-- Retrieves payments that haven't cleared or bounced yet, oldest first. Leaves
-- out voided ones
SELECT
  *
FROM
  payments.payments
WHERE
  status = 'pending'
  AND voided_at IS NULL
ORDER BY
  received_at ASC,
  id ASC;

-- name: SumClearedPayments :one
-- Sums the cleared payments received between two timestamps. Leaves out voided
-- ones
SELECT
  COALESCE(SUM(amount_cents), 0)::BIGINT AS received_cents
FROM
  payments.payments
WHERE
  status = 'cleared'
  AND voided_at IS NULL
  AND received_at >= sqlc.arg (starts_at)
  AND received_at < sqlc.arg (ends_at);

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

-- name: ListCharges :many
-- Retrieves every student's charges, newest first. Leaves out voided ones. Null
-- leaves that end of the range open
SELECT
  *
FROM
  payments.charges
WHERE
  voided_at IS NULL
  AND (
    sqlc.narg (starts_on)::DATE IS NULL
    OR charge_date >= sqlc.narg (starts_on)::DATE
  )
  AND (
    sqlc.narg (ends_on)::DATE IS NULL
    OR charge_date < sqlc.narg (ends_on)::DATE
  )
ORDER BY
  charge_date DESC,
  id DESC;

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
  COALESCE(c.charged_cents, 0)::BIGINT AS charged_cents,
  COALESCE(p.pending_cents, 0)::BIGINT AS pending_cents,
  COALESCE(p.cleared_cents, 0)::BIGINT AS cleared_cents,
  COALESCE(p.bounced_cents, 0)::BIGINT AS bounced_cents,
  COALESCE(p.refunded_cents, 0)::BIGINT AS refunded_cents
FROM
  student_ids s
  LEFT JOIN charge_totals c ON c.student_id = s.student_id
  LEFT JOIN payment_totals p ON p.student_id = s.student_id
ORDER BY
  s.student_id;

-- name: DeleteBillingProfile :one
-- Removes a billing profile from the database
DELETE FROM payments.billing_profiles
WHERE
  id = sqlc.arg (id)
RETURNING
  id;

-- name: DeletePaymentMethod :one
-- Removes a payment method and its details; clears it as the preferred method if needed
DELETE FROM payments.payment_methods
WHERE
  id = sqlc.arg (id)
RETURNING
  id;
