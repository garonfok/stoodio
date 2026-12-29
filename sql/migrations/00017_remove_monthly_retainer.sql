-- +goose Up
-- Everyone pays per lesson, so there are no monthly retainers. Any that were
-- charged become charges added by hand, and keep their amount and description
--
-- Postgres can't change the type of a column that a trigger uses
DROP TRIGGER charges_only_void ON payments.charges;

ALTER TYPE payments.charge_source
RENAME TO charge_source_old;

CREATE TYPE payments.charge_source AS ENUM('lesson_occurrence', 'late_fee', 'manual_adjustment');

ALTER TABLE payments.charges
ALTER COLUMN source_type TYPE payments.charge_source USING (
  CASE source_type::TEXT
    WHEN 'monthly_retainer' THEN 'manual_adjustment'
    ELSE source_type::TEXT
  END
)::payments.charge_source;

DROP TYPE payments.charge_source_old;

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount_cents, NEW.description, NEW.source_type, NEW.source_id, NEW.charge_date, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount_cents, OLD.description, OLD.source_type, OLD.source_id, OLD.charge_date, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();

-- +goose Down
-- Old retainers stay as charges added by hand
DROP TRIGGER charges_only_void ON payments.charges;

ALTER TYPE payments.charge_source
RENAME TO charge_source_old;

CREATE TYPE payments.charge_source AS ENUM('lesson_occurrence', 'late_fee', 'monthly_retainer', 'manual_adjustment');

ALTER TABLE payments.charges
ALTER COLUMN source_type TYPE payments.charge_source USING source_type::TEXT::payments.charge_source;

DROP TYPE payments.charge_source_old;

CREATE TRIGGER charges_only_void BEFORE UPDATE ON payments.charges FOR EACH ROW WHEN (
  OLD.voided_at IS NOT NULL
  OR NEW.voided_at IS NULL
  OR (NEW.id, NEW.student_id, NEW.amount_cents, NEW.description, NEW.source_type, NEW.source_id, NEW.charge_date, NEW.created_at)
  IS DISTINCT FROM (OLD.id, OLD.student_id, OLD.amount_cents, OLD.description, OLD.source_type, OLD.source_id, OLD.charge_date, OLD.created_at)
)
EXECUTE FUNCTION payments.reject_mutation();
