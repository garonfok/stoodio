-- +goose Up
-- Stops the same payment being recorded twice by a double-click or a retry.
-- The default gives existing payments a key; new ones have to bring their own
ALTER TABLE payments.payments
ADD COLUMN idempotency_key UUID NOT NULL DEFAULT gen_random_uuid();

ALTER TABLE payments.payments
ALTER COLUMN idempotency_key DROP DEFAULT;

ALTER TABLE payments.payments
ADD CONSTRAINT payments_idempotency_key_unique UNIQUE (idempotency_key);

-- +goose Down
ALTER TABLE payments.payments
DROP COLUMN idempotency_key;
