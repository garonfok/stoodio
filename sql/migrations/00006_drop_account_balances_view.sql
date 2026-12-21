-- +goose Up
-- Balances are worked out in the payments service from ListLedgerTotals
DROP VIEW payments.account_balances;

-- +goose Down
CREATE VIEW payments.account_balances AS
WITH
  ledger AS (
    SELECT
      student_id,
      amount AS signed
    FROM
      payments.charges
    UNION ALL
    SELECT
      student_id,
      - amount
    FROM
      payments.payments
    WHERE
      status = 'cleared'
  ),
  ids AS (
    SELECT
      student_id
    FROM
      payments.billing_profiles
    UNION
    SELECT
      student_id
    FROM
      ledger
  )
SELECT
  i.student_id,
  bp.id AS billing_profile_id, -- NULL = ledger activity, no profile
  COALESCE(SUM(l.signed), 0) AS balance_due -- positive = student owes
FROM
  ids i
  LEFT JOIN payments.billing_profiles bp ON bp.student_id = i.student_id
  LEFT JOIN ledger l ON l.student_id = i.student_id
GROUP BY
  i.student_id,
  bp.id;
