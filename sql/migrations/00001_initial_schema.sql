-- +goose Up
CREATE SCHEMA students;

CREATE SCHEMA schedules;

CREATE SCHEMA payments;

CREATE TABLE
    students.students
(
    id         UUID                 DEFAULT uuidv7() PRIMARY KEY,
    first_name TEXT        NOT NULL,
    last_name  TEXT,
    instrument TEXT        NOT NULL,
    email      TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE TABLE
    students.parents
(
    id           UUID DEFAULT uuidv7() PRIMARY KEY,
    first_name   TEXT NOT NULL,
    last_name    TEXT,
    email        TEXT,
    phone_number TEXT -- ITU E.164 format, e.g. +14155550199 for (415) 555-0199
);

CREATE TABLE
    students.students_parents
(
    student_id UUID REFERENCES students.students (id) ON DELETE CASCADE,
    parent_id  UUID REFERENCES students.parents (id) ON DELETE CASCADE,
    PRIMARY KEY (student_id, parent_id)
);

CREATE TABLE
    students.student_status_history
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    student_id UUID        NOT NULL REFERENCES students.students (id) ON DELETE CASCADE,
    is_active  BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TYPE schedules.lesson_format AS ENUM('in_person', 'online');

CREATE TYPE schedules.lesson_status AS ENUM(
  'scheduled',
  'completed',
  'cancelled_by_student',
  'cancelled_by_teacher',
  'no_show'
);

CREATE TYPE schedules.day_of_week AS ENUM('sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat');

CREATE TABLE
    schedules.lesson_schedules
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    student_id    UUID                    NOT NULL, -- soft link
    day_of_week   schedules.day_of_week   NOT NULL,
    start_time    TIME                    NOT NULL,
    timezone      TEXT                    NOT NULL, -- e.g. 'America/Los_Angeles'
    duration_mins INT                     NOT NULL DEFAULT 60,
    lesson_format schedules.lesson_format NOT NULL
);

CREATE TABLE
    schedules.default_online_link
(
    schedule_id BIGINT PRIMARY KEY REFERENCES schedules.lesson_schedules (id) ON DELETE CASCADE,
    link        TEXT NOT NULL
);

CREATE TABLE
    schedules.default_address
(
    schedule_id         BIGINT PRIMARY KEY REFERENCES schedules.lesson_schedules (id) ON DELETE CASCADE,
    address_name        TEXT,
    line_1              TEXT    NOT NULL,
    line_2              TEXT,
    locality            TEXT    NOT NULL,
    administrative_area CHAR(2) NOT NULL,
    postal_code         TEXT
);

CREATE TABLE
    schedules.lesson_occurrences
(
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    schedule_id    BIGINT                  REFERENCES schedules.lesson_schedules (id) ON DELETE SET NULL,
    student_id     UUID                    NOT NULL, -- Soft link to students.students
    scheduled_date TIMESTAMPTZ             NOT NULL,
    status         schedules.lesson_status NOT NULL DEFAULT 'scheduled',
    notes          TEXT,
    lesson_format  schedules.lesson_format NOT NULL,
    created_at     TIMESTAMPTZ             NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ             NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE
    schedules.lesson_online_link
(
    lesson_id BIGINT PRIMARY KEY NOT NULL REFERENCES schedules.lesson_occurrences (id) ON DELETE CASCADE,
    link      TEXT   NOT NULL
);

CREATE TABLE
    schedules.lesson_address
(
    lesson_id           BIGINT PRIMARY KEY NOT NULL REFERENCES schedules.lesson_occurrences (id) ON DELETE CASCADE,
    address_name        TEXT,
    line_1              TEXT    NOT NULL,
    line_2              TEXT,
    locality            TEXT    NOT NULL,
    administrative_area CHAR(2) NOT NULL,
    postal_code         TEXT
);

CREATE TYPE payments.transaction_method AS ENUM('cash', 'check', 'zelle', 'paypal', 'venmo');

CREATE TYPE payments.charge_source AS ENUM (
    'lesson_occurrence',
    'late_fee',
    'monthly_retainer',
    'manual_adjustment',
    'reversal'
);

CREATE TYPE payments.payment_status AS ENUM ('pending', 'cleared', 'bounced', 'refunded');

CREATE TABLE
    payments.billing_profiles
(
    id                          UUID PRIMARY KEY        DEFAULT uuidv7(),
    student_id                  UUID           NOT NULL UNIQUE, -- Soft link to students.students
    default_rate                NUMERIC(10, 2) NOT NULL DEFAULT 100.00 CHECK (default_rate >= 0),
    preferred_payment_method_id UUID,
    created_at                  TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                  TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE
    payments.payment_methods
(
    id                 UUID PRIMARY KEY                     DEFAULT uuidv7(),
    billing_profile_id UUID                        NOT NULL REFERENCES payments.billing_profiles (id) ON DELETE CASCADE,
    method             payments.transaction_method NOT NULL,
    created_at         TIMESTAMPTZ                 NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (billing_profile_id, method), -- at most one Venmo, one Zelle, etc. per profile
    UNIQUE (id, method),                 -- FK target: pins detail rows to the right subtype
    UNIQUE (id, billing_profile_id)      -- FK target: pins preferred method to its own profile
);

ALTER TABLE payments.billing_profiles
    ADD CONSTRAINT billing_profiles_preferred_method_fk
        FOREIGN KEY (preferred_payment_method_id, id)
            REFERENCES payments.payment_methods (id, billing_profile_id)
            ON DELETE NO ACTION
            DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE
    payments.payment_zelle
(
    payment_method_id UUID PRIMARY KEY,
    method            payments.transaction_method NOT NULL DEFAULT 'zelle' CHECK (method = 'zelle'),
    recipient_name    TEXT                        NOT NULL,
    phone_number      TEXT,
    email             TEXT,
    zelle_tag         TEXT,
    CONSTRAINT check_only_one_not_null CHECK (num_nonnulls(phone_number, email, zelle_tag) = 1),
    FOREIGN KEY (payment_method_id, method)
        REFERENCES payments.payment_methods (id, method) ON DELETE CASCADE
);

CREATE TABLE
    payments.payment_paypal
(
    payment_method_id UUID PRIMARY KEY,
    method            payments.transaction_method NOT NULL DEFAULT 'paypal' CHECK (method = 'paypal'),
    handle            TEXT                        NOT NULL,
    FOREIGN KEY (payment_method_id, method)
        REFERENCES payments.payment_methods (id, method) ON DELETE CASCADE
);

CREATE TABLE
    payments.payment_venmo
(
    payment_method_id UUID PRIMARY KEY,
    method            payments.transaction_method NOT NULL DEFAULT 'venmo' CHECK (method = 'venmo'),
    username          TEXT                        NOT NULL,
    FOREIGN KEY (payment_method_id, method)
        REFERENCES payments.payment_methods (id, method) ON DELETE CASCADE
);

CREATE TABLE
    payments.payments
(
    id                 UUID PRIMARY KEY                     DEFAULT uuidv7(),
    student_id         UUID                        NOT NULL, -- soft link
    amount             NUMERIC(10, 2)              NOT NULL CHECK (amount > 0),
    transaction_method payments.transaction_method NOT NULL,
    status             payments.payment_status     NOT NULL DEFAULT 'pending',
    external_reference TEXT,                                 -- check no., Zelle confirmation, PayPal txn id
    received_at        TIMESTAMPTZ                 NOT NULL DEFAULT CURRENT_TIMESTAMP,
    settled_at         TIMESTAMPTZ,
    created_at         TIMESTAMPTZ                 NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMPTZ                 NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT payments_settled_shape CHECK (
        settled_at IS NULL OR status IN ('cleared', 'refunded')
        )
);

CREATE TABLE
    payments.charges
(
    id                 UUID PRIMARY KEY                DEFAULT uuidv7(),
    student_id         UUID                   NOT NULL, -- soft link
    amount             NUMERIC(10, 2)         NOT NULL,
    description        TEXT                   NOT NULL,
    source_type        payments.charge_source NOT NULL,
    source_id          TEXT                   NOT NULL, -- for reversals: the reversed charge's id
    reverses_charge_id UUID UNIQUE REFERENCES payments.charges (id),
    created_at         TIMESTAMPTZ            NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- bill a given lesson (or fee) exactly once, no matter how many times the job retries
    CONSTRAINT charges_source_unique UNIQUE (source_type, source_id),

    CONSTRAINT charges_reversal_shape CHECK (
        (reverses_charge_id IS NULL AND source_type <> 'reversal' AND amount > 0)
            OR
        (reverses_charge_id IS NOT NULL AND source_type = 'reversal' AND amount < 0)
        )
);

CREATE VIEW payments.account_balances AS
WITH ledger AS (SELECT student_id, amount AS signed
                FROM payments.charges
                UNION ALL
                SELECT student_id, -amount
                FROM payments.payments
                WHERE status = 'cleared'),
     ids AS (SELECT student_id FROM payments.billing_profiles
             UNION
             SELECT student_id FROM ledger)
SELECT i.student_id,
       bp.id                      AS billing_profile_id, -- NULL = ledger activity, no profile
       COALESCE(sum(l.signed), 0) AS balance_due         -- positive = student owes
FROM ids i
         LEFT JOIN payments.billing_profiles bp ON bp.student_id = i.student_id
         LEFT JOIN ledger l ON l.student_id = i.student_id
GROUP BY i.student_id, bp.id;

CREATE INDEX idx_lesson_schedules_student_id ON schedules.lesson_schedules (student_id);

CREATE INDEX idx_lesson_occurrences_student_id ON schedules.lesson_occurrences (student_id);

CREATE INDEX idx_charges_student_id ON payments.charges (student_id, created_at DESC);

CREATE INDEX idx_payments_student_id ON payments.payments (student_id, received_at DESC);

CREATE INDEX idx_payment_methods_billing_profile_id ON payments.payment_methods (billing_profile_id);

-- +goose StatementBegin
CREATE FUNCTION public.set_updated_at() RETURNS TRIGGER AS
    $$
BEGIN
    NEW.updated_at := CURRENT_TIMESTAMP;
RETURN NEW;
END
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION payments.reject_mutation() RETURNS TRIGGER AS
    $$
BEGIN
    RAISE EXCEPTION '%.% does not permit % on existing rows',
        TG_TABLE_SCHEMA, TG_TABLE_NAME, TG_OP;
END
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER charges_append_only
    BEFORE UPDATE OR DELETE
    ON payments.charges
    FOR EACH ROW
EXECUTE FUNCTION payments.reject_mutation();

CREATE TRIGGER charges_no_truncate
    BEFORE TRUNCATE
    ON payments.charges
    FOR EACH STATEMENT
EXECUTE FUNCTION payments.reject_mutation();

CREATE TRIGGER payments_no_delete
    BEFORE DELETE
    ON payments.payments
    FOR EACH ROW
EXECUTE FUNCTION payments.reject_mutation();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE
    ON schedules.lesson_occurrences
    FOR EACH ROW
    EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE
    ON payments.billing_profiles
    FOR EACH ROW
    EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE
    ON payments.payments
    FOR EACH ROW
    EXECUTE FUNCTION public.set_updated_at();

-- +goose StatementBegin
CREATE FUNCTION payments.check_reversal_amount() RETURNS TRIGGER AS
    $$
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

CREATE TRIGGER charges_reversal_amount
    BEFORE INSERT
    ON payments.charges
    FOR EACH ROW
    EXECUTE FUNCTION payments.check_reversal_amount();

-- +goose Down

DROP SCHEMA IF EXISTS payments CASCADE;

DROP SCHEMA IF EXISTS schedules CASCADE;

DROP SCHEMA IF EXISTS students CASCADE;

DROP FUNCTION IF EXISTS public.set_updated_at ();

