-- name: CreateBillingProfile :one
-- Inserts a new billing profile and returns the created record
INSERT INTO payments.billing_profiles (student_id,
                                       default_rate,
                                       preferred_transaction_method,
                                       payment_details,
                                       account_balance)
VALUES (@student_id, @default_rate, @preferred_transaction_method, @payment_details, @account_balance) RETURNING
  *;

-- name: GetBillingProfileByStudent :one
-- Retrieves a billing profile associated with a student
SELECT *
FROM payments.billing_profiles
WHERE student_id = @student_id LIMIT 1;

-- name: UpdateBillingProfile :one
-- Updates a billing profile and returns the created record
UPDATE payments.billing_profiles
SET default_rate                 = COALESCE(sqlc.narg(default_rate), default_rate),
    preferred_transaction_method = COALESCE(sqlc.narg(preferred_transaction_method), preferred_transaction_method)
    WHERE id = @id RETURNING
  *;

-- name: DeleteBillingProfile :exec
-- Removes a billing profile from the database
DELETE
FROM payments.billing_profiles
WHERE id = @id;
