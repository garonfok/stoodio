-- +goose Up
-- Lets a payment that was recorded by mistake be voided, like a charge. A
-- voided payment can't be changed again
ALTER TABLE payments.payments
ADD COLUMN voided_at TIMESTAMPTZ;

CREATE TRIGGER payments_voided_is_final BEFORE UPDATE ON payments.payments FOR EACH ROW WHEN (OLD.voided_at IS NOT NULL)
EXECUTE FUNCTION payments.reject_mutation();

-- The day a charge is for, such as the day of the lesson, which can be earlier
-- than the day it was created. Existing charges get the day they were created
DROP TRIGGER charges_only_void ON payments.charges;

ALTER TABLE payments.charges
ADD COLUMN charge_date DATE;

UPDATE payments.charges
SET
  charge_date = created_at::DATE;

ALTER TABLE payments.charges
ALTER COLUMN charge_date SET NOT NULL;

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount_cents, NEW.description, NEW.source_type, NEW.source_id, NEW.charge_date, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount_cents, OLD.description, OLD.source_type, OLD.source_id, OLD.charge_date, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();

-- +goose Down
DROP TRIGGER charges_only_void ON payments.charges;

ALTER TABLE payments.charges
DROP COLUMN charge_date;

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount_cents, NEW.description, NEW.source_type, NEW.source_id, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount_cents, OLD.description, OLD.source_type, OLD.source_id, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();

-- Voided payments would count toward the balance again, so this fails if there
-- are any
ALTER TABLE payments.payments
ADD CONSTRAINT no_voided_payments CHECK (voided_at IS NULL);

DROP TRIGGER payments_voided_is_final ON payments.payments;

ALTER TABLE payments.payments
DROP COLUMN voided_at;
