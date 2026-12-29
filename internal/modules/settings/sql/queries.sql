-- name: GetStudio :one
-- Retrieves the studio's settings. Returns no rows if they were never changed
SELECT
  timezone,
  default_duration_mins,
  default_rate_cents,
  address_name,
  address_line_1,
  address_line_2,
  locality,
  administrative_area,
  postal_code
FROM
  settings.studio;

-- name: SaveStudio :exec
-- Replaces the studio's settings
INSERT INTO
  settings.studio (
    timezone,
    default_duration_mins,
    default_rate_cents,
    address_name,
    address_line_1,
    address_line_2,
    locality,
    administrative_area,
    postal_code
  )
VALUES
  (
    sqlc.arg (timezone),
    sqlc.arg (default_duration_mins),
    sqlc.arg (default_rate_cents),
    sqlc.arg (address_name),
    sqlc.arg (address_line_1),
    sqlc.arg (address_line_2),
    sqlc.arg (locality),
    sqlc.arg (administrative_area),
    sqlc.arg (postal_code)
  )
ON CONFLICT (id) DO UPDATE
SET
  timezone = EXCLUDED.timezone,
  default_duration_mins = EXCLUDED.default_duration_mins,
  default_rate_cents = EXCLUDED.default_rate_cents,
  address_name = EXCLUDED.address_name,
  address_line_1 = EXCLUDED.address_line_1,
  address_line_2 = EXCLUDED.address_line_2,
  locality = EXCLUDED.locality,
  administrative_area = EXCLUDED.administrative_area,
  postal_code = EXCLUDED.postal_code;
