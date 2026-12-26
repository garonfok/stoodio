-- +goose Up
-- Store money as whole cents: 70.50 becomes 7050. The columns are renamed so
-- the unit is always visible

-- billing_profiles.default_rate
ALTER TABLE payments.billing_profiles
DROP CONSTRAINT billing_profiles_default_rate_check;

ALTER TABLE payments.billing_profiles
ALTER COLUMN default_rate DROP DEFAULT;

ALTER TABLE payments.billing_profiles
ALTER COLUMN default_rate TYPE BIGINT USING (default_rate * 100)::BIGINT;

ALTER TABLE payments.billing_profiles
RENAME COLUMN default_rate TO default_rate_cents;

ALTER TABLE payments.billing_profiles
ALTER COLUMN default_rate_cents SET DEFAULT 10000;

ALTER TABLE payments.billing_profiles
ADD CONSTRAINT billing_profiles_default_rate_cents_check CHECK (default_rate_cents >= 0);

-- payments.amount
ALTER TABLE payments.payments
DROP CONSTRAINT payments_amount_check;

ALTER TABLE payments.payments
ALTER COLUMN amount TYPE BIGINT USING (amount * 100)::BIGINT;

ALTER TABLE payments.payments
RENAME COLUMN amount TO amount_cents;

ALTER TABLE payments.payments
ADD CONSTRAINT payments_amount_cents_check CHECK (amount_cents > 0);

-- charges.amount. The trigger uses the column, so it has to be recreated
DROP TRIGGER charges_only_void ON payments.charges;

ALTER TABLE payments.charges
DROP CONSTRAINT charges_amount_check;

ALTER TABLE payments.charges
ALTER COLUMN amount TYPE BIGINT USING (amount * 100)::BIGINT;

ALTER TABLE payments.charges
RENAME COLUMN amount TO amount_cents;

ALTER TABLE payments.charges
ADD CONSTRAINT charges_amount_cents_check CHECK (amount_cents >= 0);

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount_cents, NEW.description, NEW.source_type, NEW.source_id, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount_cents, OLD.description, OLD.source_type, OLD.source_id, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();

-- +goose Down
DROP TRIGGER charges_only_void ON payments.charges;

ALTER TABLE payments.charges
DROP CONSTRAINT charges_amount_cents_check;

ALTER TABLE payments.charges
RENAME COLUMN amount_cents TO amount;

ALTER TABLE payments.charges
ALTER COLUMN amount TYPE NUMERIC(10, 2) USING amount / 100.0;

ALTER TABLE payments.charges
ADD CONSTRAINT charges_amount_check CHECK (amount >= 0);

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount, NEW.description, NEW.source_type, NEW.source_id, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount, OLD.description, OLD.source_type, OLD.source_id, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();

ALTER TABLE payments.payments
DROP CONSTRAINT payments_amount_cents_check;

ALTER TABLE payments.payments
RENAME COLUMN amount_cents TO amount;

ALTER TABLE payments.payments
ALTER COLUMN amount TYPE NUMERIC(10, 2) USING amount / 100.0;

ALTER TABLE payments.payments
ADD CONSTRAINT payments_amount_check CHECK (amount > 0);

ALTER TABLE payments.billing_profiles
DROP CONSTRAINT billing_profiles_default_rate_cents_check;

ALTER TABLE payments.billing_profiles
ALTER COLUMN default_rate_cents DROP DEFAULT;

ALTER TABLE payments.billing_profiles
RENAME COLUMN default_rate_cents TO default_rate;

ALTER TABLE payments.billing_profiles
ALTER COLUMN default_rate TYPE NUMERIC(10, 2) USING default_rate / 100.0;

ALTER TABLE payments.billing_profiles
ALTER COLUMN default_rate SET DEFAULT 100.00;

ALTER TABLE payments.billing_profiles
ADD CONSTRAINT billing_profiles_default_rate_check CHECK (default_rate >= 0);
