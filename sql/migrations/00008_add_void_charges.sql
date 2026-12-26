-- +goose Up
-- Mistakes are fixed by voiding a charge instead of adding a negative one

-- Remove everything that only existed for reversals
DROP TRIGGER charges_reversal_amount ON payments.charges;

DROP FUNCTION payments.check_reversal_amount();

ALTER TABLE payments.charges
DROP CONSTRAINT charges_reversal_shape;

ALTER TABLE payments.charges
DROP CONSTRAINT charges_source_unique;

ALTER TABLE payments.charges
DROP COLUMN reverses_charge_id;

-- Postgres can't remove a value from an enum, so replace the type. This fails
-- if any reversals exist, rather than losing them
ALTER TYPE payments.charge_source
RENAME TO charge_source_old;

CREATE TYPE payments.charge_source AS ENUM('lesson_occurrence', 'late_fee', 'monthly_retainer', 'manual_adjustment');

ALTER TABLE payments.charges
ALTER COLUMN source_type TYPE payments.charge_source USING source_type::TEXT::payments.charge_source;

DROP TYPE payments.charge_source_old;

ALTER TABLE payments.charges
ADD COLUMN voided_at TIMESTAMPTZ;

-- 0 is allowed, for free lessons
ALTER TABLE payments.charges
ADD CONSTRAINT charges_amount_check CHECK (amount >= 0);

-- A lesson can only have one active charge. Voided charges don't count, so it
-- can be billed again after a void
CREATE UNIQUE INDEX charges_source_unique ON payments.charges (source_type, source_id)
WHERE
  voided_at IS NULL;

-- Charges still can't be edited or deleted. The only change allowed is voiding
-- one, once
DROP TRIGGER charges_append_only ON payments.charges;

CREATE TRIGGER charges_no_delete BEFORE DELETE ON payments.charges FOR EACH ROW
EXECUTE FUNCTION payments.reject_mutation();

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount, NEW.description, NEW.source_type, NEW.source_id, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount, OLD.description, OLD.source_type, OLD.source_id, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();

-- +goose Down
-- Fails if there are free charges, or anything was billed again after a void,
-- because the old rules don't allow either
DROP TRIGGER charges_only_void ON payments.charges;

DROP TRIGGER charges_no_delete ON payments.charges;

CREATE TRIGGER charges_append_only BEFORE UPDATE OR DELETE ON payments.charges FOR EACH ROW
EXECUTE FUNCTION payments.reject_mutation();

DROP INDEX payments.charges_source_unique;

ALTER TABLE payments.charges
DROP CONSTRAINT charges_amount_check;

ALTER TABLE payments.charges
DROP COLUMN voided_at;

ALTER TYPE payments.charge_source
RENAME TO charge_source_old;

CREATE TYPE payments.charge_source AS ENUM('lesson_occurrence', 'late_fee', 'monthly_retainer', 'manual_adjustment', 'reversal');

ALTER TABLE payments.charges
ALTER COLUMN source_type TYPE payments.charge_source USING source_type::TEXT::payments.charge_source;

DROP TYPE payments.charge_source_old;

ALTER TABLE payments.charges
ADD COLUMN reverses_charge_id UUID UNIQUE REFERENCES payments.charges (id);

ALTER TABLE payments.charges
ADD CONSTRAINT charges_source_unique UNIQUE (source_type, source_id);

ALTER TABLE payments.charges
ADD CONSTRAINT charges_reversal_shape CHECK (
  (reverses_charge_id IS NULL AND source_type <> 'reversal' AND amount > 0)
  OR (reverses_charge_id IS NOT NULL AND source_type = 'reversal' AND amount < 0)
);

-- +goose StatementBegin
CREATE FUNCTION payments.check_reversal_amount() RETURNS TRIGGER AS $$
DECLARE
  orig payments.charges%ROWTYPE;
BEGIN
  IF NEW.reverses_charge_id IS NULL THEN
    RETURN NEW;
  END IF;

  SELECT * INTO orig FROM payments.charges WHERE id = NEW.reverses_charge_id;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'reversed charge % does not exist', NEW.reverses_charge_id;
  END IF;

  IF NEW.amount <> -orig.amount THEN
    RAISE EXCEPTION 'reversal of % must be exactly %, got %', orig.id, -orig.amount, NEW.amount;
  END IF;

  IF NEW.student_id <> orig.student_id THEN
    RAISE EXCEPTION 'reversal must belong to the same student as the original charge';
  END IF;

  RETURN NEW;
END
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER charges_reversal_amount BEFORE INSERT ON payments.charges FOR EACH ROW
EXECUTE FUNCTION payments.check_reversal_amount();
