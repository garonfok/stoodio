-- +goose Up
CREATE SCHEMA settings;

-- The studio's settings. There's no row until something is changed, and never
-- more than one
CREATE TABLE settings.studio (
  id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
  timezone TEXT NOT NULL, -- IANA name, e.g. America/Los_Angeles
  default_duration_mins INT NOT NULL CHECK (default_duration_mins > 0),
  default_rate_cents BIGINT CHECK (default_rate_cents >= 0),
  -- These are all null if there's no address
  address_name TEXT,
  address_line_1 TEXT,
  address_line_2 TEXT,
  locality TEXT,
  administrative_area TEXT,
  postal_code TEXT,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER set_updated_at BEFORE UPDATE ON settings.studio FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();

-- +goose Down
DROP SCHEMA settings CASCADE;
