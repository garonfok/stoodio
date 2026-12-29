-- Fictional students, lessons and payments for UI development. Never run this
-- against a real database.
--
--   goose -dir ./sql/seeds -no-versioning redo
--
-- "redo" clears the last seed and adds a fresh one. It also works on a newly
-- migrated database, and stops without changing anything if the database has
-- data that didn't come from this file. After that check it empties every
-- table, including anything you added through the UI.
--
-- Use "down" instead of "redo" to only clear it. Do that before rolling back
-- migrations, because some of them can't be undone while there are voided
-- payments.
--
-- Lessons run from 8 weeks before today to 4 weeks after it, so run it again
-- when "this week" looks stale. Student, parent, billing profile and payment
-- method ids never change, so bookmarked URLs keep working.
--
-- Student ids end in:
--   01 Margaret     adult who pays every lesson; next week cancelled
--   02 Amara        paid up; two parents, shared with Julian
--   03 Julian       check still pending; the same check voided once
--   04 Hiroshi      inactive; billing profile deleted, history kept
--   05 Theo         owes money; no-show, late fee, no preferred method
--   06 Priya        two lessons a week; voided and extra charges
--   07 Bartholomew  very long name; a past lesson nobody marked
--   08 Sofía        accents; duplicate payment refunded
--   09 Elliot       paused, then came back; bounced check
--   10 Naomi        monthly retainer, so lessons cost 0; a rescheduled lesson
--   11 Caleb        deleted, so GET /students leaves him out, but /lessons and
--                   /balances still return his id
--   12 Wren         no last name; changed slots, so old lessons have no schedule
--   13 Grace        New York timezone; paid ahead, so the balance is negative
--   14 Zoë          no weekly slot; free trial, next lesson has no link yet
--   15 Mateo        brand new, so every section is empty

-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT FROM students.students)
    OR EXISTS (SELECT FROM schedules.lesson_schedules)
    OR EXISTS (SELECT FROM schedules.lesson_occurrences)
    OR EXISTS (SELECT FROM payments.billing_profiles)
    OR EXISTS (SELECT FROM payments.payments)
    OR EXISTS (SELECT FROM payments.charges) THEN
    RAISE EXCEPTION 'the database already has data; use redo to replace an earlier seed';
  END IF;
END
$$;
-- +goose StatementEnd

-- Monday of this week. Weeks below count from here: 0 is this week, -1 is last
-- week and 1 is next week
CREATE TEMP TABLE seed_clock ON COMMIT DROP AS
SELECT
  date_trunc('week', now() AT TIME ZONE 'America/Los_Angeles')::DATE AS monday;

-- ---------------------------------------------------------------------------
-- Students
-- ---------------------------------------------------------------------------

INSERT INTO
  students.students (id, first_name, last_name, instrument, email, phone_number, notes, created_at)
VALUES
  ('01900000-0000-7000-8000-000000000001', 'Margaret', 'Lindqvist', 'Cello', 'margaret.lindqvist@example.com', '+16265550121', 'Preparing for a community orchestra audition in May. Prefers to start with scales.', now() - INTERVAL '4 years'),
  ('01900000-0000-7000-8000-000000000002', 'Amara', 'Okafor', 'Piano', NULL, '+12135550122', 'Working toward the spring recital. Loves film music. Allergic to nuts.', now() - INTERVAL '3 years'),
  ('01900000-0000-7000-8000-000000000003', 'Julian', 'Okafor', 'Violin', NULL, NULL, NULL, now() - INTERVAL '25 months'),
  ('01900000-0000-7000-8000-000000000004', 'Hiroshi', 'Tanaka', 'Saxophone', 'hiroshi.tanaka@example.com', '+12135550123', NULL, now() - INTERVAL '22 months'),
  ('01900000-0000-7000-8000-000000000005', 'Theo', 'Marchetti', 'Drums', NULL, NULL, 'Practices on a pad at home, so save the full kit for lessons.', now() - INTERVAL '18 months'),
  ('01900000-0000-7000-8000-000000000006', 'Priya', 'Raghunathan', 'Voice', 'priya.r@example.com', '+16265550124', 'Sings with her school choir. Check their concert dates before booking Fridays.', now() - INTERVAL '14 months'),
  ('01900000-0000-7000-8000-000000000007', 'Bartholomew', 'Featherstonehaugh-Villanueva', 'Classical Guitar', 'bartholomew.featherstonehaugh-villanueva@example.com', NULL, NULL, now() - INTERVAL '11 months'),
  ('01900000-0000-7000-8000-000000000008', 'Sofía', 'Núñez', 'Piano', NULL, NULL, NULL, now() - INTERVAL '9 months'),
  ('01900000-0000-7000-8000-000000000009', 'Elliot', 'Brandt', 'Bass Guitar', 'elliot.brandt@example.com', '+13235550125', NULL, now() - INTERVAL '8 months'),
  ('01900000-0000-7000-8000-000000000010', 'Naomi', 'Feld', 'Flute', 'naomi.feld@example.com', NULL, NULL, now() - INTERVAL '6 months'),
  ('01900000-0000-7000-8000-000000000011', 'Caleb', 'Osei', 'Trumpet', NULL, NULL, NULL, now() - INTERVAL '5 months'),
  ('01900000-0000-7000-8000-000000000012', 'Wren', NULL, 'Ukulele', NULL, NULL, NULL, now() - INTERVAL '4 months'),
  ('01900000-0000-7000-8000-000000000013', 'Grace', 'Whitlock', 'Harp', 'grace.whitlock@example.com', NULL, NULL, now() - INTERVAL '40 days'),
  ('01900000-0000-7000-8000-000000000014', 'Zoë', 'Abernathy', 'Oboe', 'zoe.abernathy@example.com', NULL, NULL, now() - INTERVAL '17 days'),
  ('01900000-0000-7000-8000-000000000015', 'Mateo', 'Silva', 'Piano', NULL, NULL, NULL, now() - INTERVAL '2 days');

INSERT INTO
  students.parents (id, first_name, last_name, email, phone_number)
VALUES
  ('01900000-0000-7000-8001-000000000001', 'Ngozi', 'Okafor', 'ngozi.okafor@example.com', '+12135550101'),
  ('01900000-0000-7000-8001-000000000002', 'Chidi', 'Okafor', 'chidi.okafor@example.com', '+12135550102'),
  ('01900000-0000-7000-8001-000000000003', 'Dana', 'Reyes', NULL, '+13235550103'),
  ('01900000-0000-7000-8001-000000000004', 'Lakshmi', 'Raghunathan', 'lakshmi.raghunathan@example.com', '+16265550104'),
  ('01900000-0000-7000-8001-000000000005', 'Lucía', 'Núñez', 'lucia.nunez@example.com', '+18185550105'),
  ('01900000-0000-7000-8001-000000000006', 'Javier', 'Núñez-Ortega', 'javier.no@example.com', NULL),
  ('01900000-0000-7000-8001-000000000007', 'Rebecca', 'Feld', 'rebecca.feld@example.com', '+13105550107'),
  ('01900000-0000-7000-8001-000000000008', 'Kwame', 'Osei', 'kwame.osei@example.com', '+13105550108'),
  ('01900000-0000-7000-8001-000000000009', 'Sky', NULL, NULL, '+13235550109'),
  ('01900000-0000-7000-8001-000000000010', 'Harriet', 'Whitlock', 'harriet.whitlock@example.com', '+12125550110'),
  ('01900000-0000-7000-8001-000000000011', 'Camila', 'Silva', 'camila.silva@example.com', '+16265550111');

INSERT INTO
  students.students_parents (student_id, parent_id)
VALUES
  ('01900000-0000-7000-8000-000000000002', '01900000-0000-7000-8001-000000000001'), -- Amara: Ngozi
  ('01900000-0000-7000-8000-000000000002', '01900000-0000-7000-8001-000000000002'), -- Amara: Chidi
  ('01900000-0000-7000-8000-000000000003', '01900000-0000-7000-8001-000000000001'), -- Julian: Ngozi
  ('01900000-0000-7000-8000-000000000003', '01900000-0000-7000-8001-000000000002'), -- Julian: Chidi
  ('01900000-0000-7000-8000-000000000005', '01900000-0000-7000-8001-000000000003'), -- Theo: Dana
  ('01900000-0000-7000-8000-000000000006', '01900000-0000-7000-8001-000000000004'), -- Priya: Lakshmi
  ('01900000-0000-7000-8000-000000000008', '01900000-0000-7000-8001-000000000005'), -- Sofía: Lucía
  ('01900000-0000-7000-8000-000000000008', '01900000-0000-7000-8001-000000000006'), -- Sofía: Javier
  ('01900000-0000-7000-8000-000000000010', '01900000-0000-7000-8001-000000000007'), -- Naomi: Rebecca
  ('01900000-0000-7000-8000-000000000011', '01900000-0000-7000-8001-000000000008'), -- Caleb: Kwame
  ('01900000-0000-7000-8000-000000000012', '01900000-0000-7000-8001-000000000009'), -- Wren: Sky
  ('01900000-0000-7000-8000-000000000013', '01900000-0000-7000-8001-000000000010'), -- Grace: Harriet
  ('01900000-0000-7000-8000-000000000015', '01900000-0000-7000-8001-000000000011'); -- Mateo: Camila

-- Every student starts active, like in CreateStudent
INSERT INTO
  students.student_status_history (student_id, is_active, created_at)
SELECT
  id,
  TRUE,
  created_at
FROM
  students.students
ORDER BY
  created_at;

-- Everyone leaves and comes back on a Sunday evening
INSERT INTO
  students.student_status_history (student_id, is_active, created_at)
SELECT
  v.student_id::UUID,
  v.is_active,
  (c.monday + v.week * 7 + 6 + TIME '18:00') AT TIME ZONE 'America/Los_Angeles'
FROM
  (
    VALUES
      ('01900000-0000-7000-8000-000000000009', FALSE, -7), -- Elliot pauses
      ('01900000-0000-7000-8000-000000000004', FALSE, -5), -- Hiroshi stops
      ('01900000-0000-7000-8000-000000000009', TRUE, -3) -- Elliot comes back
  ) AS v (student_id, is_active, week)
  CROSS JOIN seed_clock c
ORDER BY
  v.week;

UPDATE students.students
SET
  deleted_at = (
    SELECT
      (monday - 6 * 7 + 6 + TIME '18:00') AT TIME ZONE 'America/Los_Angeles'
    FROM
      seed_clock
  )
WHERE
  id = '01900000-0000-7000-8000-000000000011'; -- Caleb

-- ---------------------------------------------------------------------------
-- Schedules
-- ---------------------------------------------------------------------------

INSERT INTO
  schedules.lesson_schedules (id, student_id, day_of_week, start_time, timezone, duration_mins, lesson_format)
OVERRIDING SYSTEM VALUE
VALUES
  (1, '01900000-0000-7000-8000-000000000001', 'thu', '11:00', 'America/Los_Angeles', 60, 'in_person'), -- Margaret
  (2, '01900000-0000-7000-8000-000000000002', 'mon', '15:30', 'America/Los_Angeles', 45, 'in_person'), -- Amara
  (3, '01900000-0000-7000-8000-000000000003', 'mon', '16:15', 'America/Los_Angeles', 45, 'in_person'), -- Julian
  (4, '01900000-0000-7000-8000-000000000004', 'tue', '18:30', 'America/Los_Angeles', 60, 'in_person'), -- Hiroshi
  (5, '01900000-0000-7000-8000-000000000005', 'tue', '16:00', 'America/Los_Angeles', 30, 'in_person'), -- Theo
  (6, '01900000-0000-7000-8000-000000000006', 'tue', '17:00', 'America/Los_Angeles', 45, 'online'), -- Priya
  (7, '01900000-0000-7000-8000-000000000006', 'fri', '16:00', 'America/Los_Angeles', 45, 'in_person'), -- Priya
  (8, '01900000-0000-7000-8000-000000000007', 'sat', '10:00', 'America/Los_Angeles', 60, 'online'), -- Bartholomew
  (9, '01900000-0000-7000-8000-000000000008', 'wed', '16:00', 'America/Los_Angeles', 45, 'online'), -- Sofía
  (10, '01900000-0000-7000-8000-000000000009', 'sat', '11:30', 'America/Los_Angeles', 60, 'in_person'), -- Elliot
  (11, '01900000-0000-7000-8000-000000000010', 'mon', '17:30', 'America/Los_Angeles', 60, 'in_person'), -- Naomi
  (12, '01900000-0000-7000-8000-000000000011', 'thu', '17:00', 'America/Los_Angeles', 45, 'in_person'), -- Caleb
  (13, '01900000-0000-7000-8000-000000000012', 'wed', '15:00', 'America/Los_Angeles', 30, 'in_person'), -- Wren
  (14, '01900000-0000-7000-8000-000000000013', 'thu', '18:00', 'America/New_York', 45, 'online'), -- Grace, 3pm in Los Angeles
  (15, '01900000-0000-7000-8000-000000000012', 'fri', '15:00', 'America/Los_Angeles', 30, 'in_person'); -- Wren's old slot, deleted below

-- Ids given by hand don't move the sequence
SELECT
  setval(pg_get_serial_sequence('schedules.lesson_schedules', 'id'), 15);

-- A student's weekly schedules stop the day they leave
UPDATE schedules.lesson_schedules s
SET
  stops_on = c.monday + v.week * 7 + 6
FROM
  seed_clock c,
  (
    VALUES
      (4, -5), -- Hiroshi
      (12, -6) -- Caleb
  ) AS v (schedule_id, week)
WHERE
  s.id = v.schedule_id;

INSERT INTO
  schedules.default_online_link (schedule_id, link)
VALUES
  (6, 'https://meet.example.com/priya-voice'),
  (7, 'https://meet.example.com/priya-voice'), -- in person, but has a link in case it moves online
  (8, 'https://meet.example.com/bartholomew-guitar'),
  (9, 'https://meet.example.com/sofia-piano'),
  (14, 'https://meet.example.com/grace-harp?pwd=ZXhhbXBsZS1sb25nLW1lZXRpbmctbGluaw');

INSERT INTO
  schedules.default_address (schedule_id, address_name, line_1, line_2, locality, administrative_area, postal_code)
VALUES
  (1, NULL, '48 Example Terrace', NULL, 'Pasadena', 'CA', '91101'), -- Margaret's home
  (5, 'Reyes residence', '900 Sample Street', 'Apt 12B', 'Los Angeles', 'CA', NULL); -- Theo's home

INSERT INTO
  schedules.default_address (schedule_id, address_name, line_1, line_2, locality, administrative_area, postal_code)
SELECT
  id,
  'Main studio',
  '123 Example Avenue',
  'Suite 4',
  'Los Angeles',
  'CA',
  '90012'
FROM
  schedules.lesson_schedules
WHERE
  id IN (2, 3, 4, 7, 10, 11, 12, 13, 15);

-- The weeks each schedule has lessons in
CREATE TEMP TABLE seed_weeks (schedule_id BIGINT, first_week INT, last_week INT) ON COMMIT DROP;

INSERT INTO
  seed_weeks
VALUES
  (1, -8, 4),
  (2, -8, 4),
  (3, -8, 4),
  (4, -8, -3), -- Hiroshi left after week -5
  (5, -8, 4),
  (6, -8, 4),
  (7, -8, 4),
  (8, -8, 4),
  (9, -8, 4),
  (10, -8, -5), -- Elliot paused after week -7
  (10, -2, 4),
  (11, -8, 4),
  (12, -8, -4), -- Caleb left after week -6
  (13, -4, 4),
  (14, -4, 4), -- Grace started recently
  (15, -8, -5);

-- A past lesson is completed and a future one is scheduled, except for these.
-- NULL keeps what the schedule says
CREATE TEMP TABLE seed_lesson_changes (
  schedule_id BIGINT,
  week INT,
  status schedules.lesson_status,
  lesson_format schedules.lesson_format,
  duration_mins INT,
  moved_by INTERVAL,
  notes TEXT
) ON COMMIT DROP;

INSERT INTO
  seed_lesson_changes
VALUES
  (1, -8, NULL, NULL, NULL, NULL, 'Bach Suite No. 1 Prelude: even bow distribution, slow practice at 60 bpm.'),
  (1, -4, 'cancelled_by_teacher', NULL, NULL, NULL, 'I was sick. Offered to extend the next two lessons.'),
  (1, -2, NULL, NULL, 75, NULL, 'Ran 15 minutes long to make up for the week I was sick.'),
  (1, -1, NULL, NULL, NULL, NULL, 'Prelude is performance-ready. Started the Allemande.'),
  (1, 1, 'cancelled_by_student', NULL, NULL, NULL, 'Traveling, gave a week''s notice.'),
  (2, -7, NULL, NULL, NULL, NULL, 'C and G major scales, hands together.'),
  (2, -3, 'cancelled_by_student', NULL, NULL, NULL, 'School concert.'),
  (2, -1, NULL, NULL, NULL, NULL, 'Clementi Sonatina Op. 36 No. 1, first movement up to tempo. Left hand still rushes in the development, so practice with the metronome on beats 2 and 4. Bring the theory workbook next time, pages 14 to 18. The recital piece needs to be chosen by the end of the month, so ask Ngozi about dates.'),
  (2, 2, 'cancelled_by_teacher', NULL, NULL, NULL, 'Away at a workshop.'),
  (3, -5, 'cancelled_by_teacher', NULL, NULL, NULL, NULL),
  (3, -1, NULL, NULL, NULL, NULL, 'Third position shifts.'),
  (3, 2, 'cancelled_by_teacher', NULL, NULL, NULL, 'Away at a workshop.'),
  (4, -5, NULL, NULL, NULL, NULL, 'Last lesson, moving away.'),
  (4, -4, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (4, -3, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (5, -6, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (5, -3, 'no_show', NULL, NULL, NULL, 'Waited 15 minutes, no answer on the phone.'),
  (6, -4, 'no_show', NULL, NULL, NULL, 'Marked as completed by mistake at first.'),
  (6, -1, NULL, NULL, NULL, NULL, 'Breath support exercises, Caro mio ben.'),
  (7, -6, NULL, 'online', NULL, NULL, 'Moved online, car trouble.'),
  (7, -2, 'cancelled_by_teacher', NULL, NULL, NULL, NULL),
  (8, -5, NULL, NULL, NULL, NULL, 'Tárrega: Lágrima.'),
  (8, -1, 'scheduled', NULL, NULL, NULL, NULL), -- in the past, but nobody marked it
  (9, -2, 'cancelled_by_student', NULL, NULL, NULL, 'Family trip.'),
  (9, 1, NULL, 'in_person', NULL, NULL, 'Trying one lesson at the studio.'),
  (10, -6, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (10, -5, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (10, -2, NULL, NULL, NULL, NULL, 'First lesson back. Review of major scale shapes.'),
  (11, -2, NULL, NULL, NULL, NULL, 'Long tones, Telemann Fantasia No. 2.'),
  (11, 1, NULL, NULL, NULL, '1 day 30 minutes', 'Moved from Monday to Tuesday, just this week.'),
  (12, -5, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (12, -4, 'cancelled_by_student', NULL, NULL, NULL, NULL),
  (13, -1, NULL, NULL, NULL, NULL, 'Learned F and G7. 🎉'),
  (14, -4, NULL, NULL, NULL, NULL, 'First lesson. Posture and hand position.');

WITH
  slots AS (
    SELECT
      s.*,
      w.week,
      c.monday + w.week * 7 + array_position(ARRAY['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun']::schedules.day_of_week[], s.day_of_week) - 1 AS occurrence_date
    FROM
      schedules.lesson_schedules s
      INNER JOIN seed_weeks sw ON sw.schedule_id = s.id
      CROSS JOIN LATERAL generate_series(sw.first_week, sw.last_week) AS w (week)
      CROSS JOIN seed_clock c
  ),
  lessons AS (
    SELECT
      s.id AS schedule_id,
      s.student_id,
      s.occurrence_date,
      s.timezone,
      (s.occurrence_date + s.start_time + COALESCE(ch.moved_by, INTERVAL '0')) AT TIME ZONE s.timezone AS starts_at,
      COALESCE(ch.duration_mins, s.duration_mins) AS duration_mins,
      COALESCE(ch.lesson_format, s.lesson_format) AS lesson_format,
      ch.status,
      ch.notes,
      st.created_at AS student_since
    FROM
      slots s
      INNER JOIN students.students st ON st.id = s.student_id
      LEFT JOIN seed_lesson_changes ch ON ch.schedule_id = s.id
      AND ch.week = s.week
  ),
  timed AS (
    SELECT
      l.*,
      l.starts_at + make_interval(mins => l.duration_mins) AS ends_at,
      GREATEST(l.starts_at - INTERVAL '5 weeks', l.student_since) AS booked_at
    FROM
      lessons l
  )
INSERT INTO
  schedules.lesson_occurrences (schedule_id, student_id, occurrence_date, scheduled_date, timezone, duration_mins, status, notes, lesson_format, created_at, updated_at)
SELECT
  t.schedule_id,
  t.student_id,
  t.occurrence_date,
  t.starts_at,
  t.timezone,
  t.duration_mins,
  COALESCE(t.status, CASE WHEN t.ends_at <= now() THEN 'completed' ELSE 'scheduled' END::schedules.lesson_status),
  t.notes,
  t.lesson_format,
  t.booked_at,
  CASE
    WHEN t.status IN ('cancelled_by_student', 'cancelled_by_teacher') THEN GREATEST(LEAST(t.starts_at - INTERVAL '1 day', now()), t.booked_at)
    WHEN t.status = 'scheduled' OR t.ends_at > now() THEN t.booked_at
    ELSE t.ends_at
  END
FROM
  timed t
ORDER BY
  t.starts_at;

-- Lessons outside any schedule, all on a Sunday
INSERT INTO
  schedules.lesson_occurrences (student_id, scheduled_date, timezone, duration_mins, status, notes, lesson_format, created_at, updated_at)
SELECT
  v.student_id::UUID,
  t.starts_at,
  'America/Los_Angeles',
  v.duration_mins,
  v.status::schedules.lesson_status,
  v.notes,
  v.lesson_format::schedules.lesson_format,
  LEAST(t.starts_at - INTERVAL '2 days', now()),
  LEAST(t.starts_at + make_interval(mins => v.duration_mins), now())
FROM
  (
    VALUES
      ('01900000-0000-7000-8000-000000000014', -2, TIME '14:00', 45, 'completed', 'in_person', 'Trial lesson. Reads well, still deciding on a weekly slot.'), -- Zoë
      ('01900000-0000-7000-8000-000000000005', 1, TIME '13:00', 60, 'scheduled', 'in_person', 'Extra lesson, recital run-through.'), -- Theo
      ('01900000-0000-7000-8000-000000000014', 1, TIME '15:00', 45, 'scheduled', 'online', NULL) -- Zoë, no link yet
  ) AS v (student_id, week, start_time, duration_mins, status, lesson_format, notes)
  CROSS JOIN seed_clock c
  CROSS JOIN LATERAL (
    SELECT
      (c.monday + v.week * 7 + 6 + v.start_time) AT TIME ZONE 'America/Los_Angeles' AS starts_at
  ) AS t;

-- Lessons get their schedule's link and address, like in createFromSchedule
INSERT INTO
  schedules.lesson_online_link (lesson_id, link)
SELECT
  o.id,
  d.link
FROM
  schedules.lesson_occurrences o
  INNER JOIN schedules.default_online_link d ON d.schedule_id = o.schedule_id;

INSERT INTO
  schedules.lesson_address (lesson_id, address_name, line_1, line_2, locality, administrative_area, postal_code)
SELECT
  o.id,
  d.address_name,
  d.line_1,
  d.line_2,
  d.locality,
  d.administrative_area,
  d.postal_code
FROM
  schedules.lesson_occurrences o
  INNER JOIN schedules.default_address d ON d.schedule_id = o.schedule_id;

-- In-person lessons that had no default address to copy
INSERT INTO
  schedules.lesson_address (lesson_id, address_name, line_1, line_2, locality, administrative_area, postal_code)
SELECT
  o.id,
  v.address_name,
  v.line_1,
  v.line_2,
  v.locality,
  'CA',
  v.postal_code
FROM
  schedules.lesson_occurrences o
  INNER JOIN (
    VALUES
      ('01900000-0000-7000-8000-000000000005', 'Sample Community Recital Hall', '2000 Placeholder Boulevard', NULL, 'Glendale', '91203'), -- Theo
      ('01900000-0000-7000-8000-000000000008', 'Main studio', '123 Example Avenue', 'Suite 4', 'Los Angeles', '90012'), -- Sofía
      ('01900000-0000-7000-8000-000000000014', 'Main studio', '123 Example Avenue', 'Suite 4', 'Los Angeles', '90012') -- Zoë
  ) AS v (student_id, address_name, line_1, line_2, locality, postal_code) ON v.student_id::UUID = o.student_id
WHERE
  o.lesson_format = 'in_person'
  AND NOT EXISTS (
    SELECT
    FROM
      schedules.lesson_address a
    WHERE
      a.lesson_id = o.id
  );

-- Wren's old slot. Its lessons stay, without a schedule
DELETE FROM schedules.lesson_schedules
WHERE
  id = 15;

-- ---------------------------------------------------------------------------
-- Payments. All money is in cents
-- ---------------------------------------------------------------------------

-- Hiroshi (04) has none because it was deleted, and Mateo (15) is too new
INSERT INTO
  payments.billing_profiles (id, student_id, default_rate_cents, preferred_payment_method_id, created_at, updated_at)
SELECT
  v.id::UUID,
  s.id,
  v.rate_cents,
  v.preferred_id::UUID,
  s.created_at,
  s.created_at
FROM
  (
    VALUES
      ('01900000-0000-7000-8002-000000000001', '01900000-0000-7000-8000-000000000001', 11000, '01900000-0000-7000-8003-000000000001'),
      ('01900000-0000-7000-8002-000000000002', '01900000-0000-7000-8000-000000000002', 7500, '01900000-0000-7000-8003-000000000002'),
      ('01900000-0000-7000-8002-000000000003', '01900000-0000-7000-8000-000000000003', 7500, '01900000-0000-7000-8003-000000000003'),
      ('01900000-0000-7000-8002-000000000005', '01900000-0000-7000-8000-000000000005', 5000, NULL),
      ('01900000-0000-7000-8002-000000000006', '01900000-0000-7000-8000-000000000006', 8000, '01900000-0000-7000-8003-000000000006'),
      ('01900000-0000-7000-8002-000000000007', '01900000-0000-7000-8000-000000000007', 10000, '01900000-0000-7000-8003-000000000007'),
      ('01900000-0000-7000-8002-000000000008', '01900000-0000-7000-8000-000000000008', 8000, '01900000-0000-7000-8003-000000000008'),
      ('01900000-0000-7000-8002-000000000009', '01900000-0000-7000-8000-000000000009', 10000, '01900000-0000-7000-8003-000000000009'),
      ('01900000-0000-7000-8002-000000000010', '01900000-0000-7000-8000-000000000010', 0, '01900000-0000-7000-8003-000000000010'),
      ('01900000-0000-7000-8002-000000000011', '01900000-0000-7000-8000-000000000011', 7500, '01900000-0000-7000-8003-000000000011'),
      ('01900000-0000-7000-8002-000000000012', '01900000-0000-7000-8000-000000000012', 4750, '01900000-0000-7000-8003-000000000012'),
      ('01900000-0000-7000-8002-000000000013', '01900000-0000-7000-8000-000000000013', 8500, '01900000-0000-7000-8003-000000000013'),
      ('01900000-0000-7000-8002-000000000014', '01900000-0000-7000-8000-000000000014', 9000, NULL)
  ) AS v (id, student_id, rate_cents, preferred_id)
  INNER JOIN students.students s ON s.id = v.student_id::UUID;

INSERT INTO
  payments.payment_methods (id, billing_profile_id, method, created_at)
SELECT
  v.id::UUID,
  bp.id,
  v.method::payments.transaction_method,
  bp.created_at
FROM
  (
    VALUES
      ('01900000-0000-7000-8003-000000000001', '01900000-0000-7000-8002-000000000001', 'zelle'),
      ('01900000-0000-7000-8003-000000000002', '01900000-0000-7000-8002-000000000002', 'check'),
      ('01900000-0000-7000-8003-000000000003', '01900000-0000-7000-8002-000000000003', 'check'),
      ('01900000-0000-7000-8003-000000000005', '01900000-0000-7000-8002-000000000005', 'cash'),
      ('01900000-0000-7000-8003-000000000006', '01900000-0000-7000-8002-000000000006', 'venmo'),
      ('01900000-0000-7000-8003-000000000007', '01900000-0000-7000-8002-000000000007', 'venmo'),
      ('01900000-0000-7000-8003-000000000008', '01900000-0000-7000-8002-000000000008', 'paypal'),
      ('01900000-0000-7000-8003-000000000009', '01900000-0000-7000-8002-000000000009', 'check'),
      ('01900000-0000-7000-8003-000000000010', '01900000-0000-7000-8002-000000000010', 'zelle'),
      ('01900000-0000-7000-8003-000000000011', '01900000-0000-7000-8002-000000000011', 'cash'),
      ('01900000-0000-7000-8003-000000000012', '01900000-0000-7000-8002-000000000012', 'cash'),
      ('01900000-0000-7000-8003-000000000013', '01900000-0000-7000-8002-000000000013', 'zelle'),
      ('01900000-0000-7000-8003-000000000014', '01900000-0000-7000-8002-000000000006', 'paypal'), -- Priya's second method
      ('01900000-0000-7000-8003-000000000015', '01900000-0000-7000-8002-000000000006', 'cash'), -- and third
      ('01900000-0000-7000-8003-000000000016', '01900000-0000-7000-8002-000000000009', 'cash') -- Elliot's second method
  ) AS v (id, billing_profile_id, method)
  INNER JOIN payments.billing_profiles bp ON bp.id = v.billing_profile_id::UUID;

INSERT INTO
  payments.payment_method_zelle (payment_method_id, recipient_name, phone_number, email, zelle_tag)
VALUES
  ('01900000-0000-7000-8003-000000000001', 'Margaret Lindqvist', NULL, 'margaret.lindqvist@example.com', NULL),
  ('01900000-0000-7000-8003-000000000010', 'Rebecca Feld', NULL, NULL, 'rebecca-feld-demo'),
  ('01900000-0000-7000-8003-000000000013', 'Harriet Whitlock', '+12125550110', NULL, NULL);

INSERT INTO
  payments.payment_method_paypal (payment_method_id, handle)
VALUES
  ('01900000-0000-7000-8003-000000000008', 'lucia-nunez-demo'),
  ('01900000-0000-7000-8003-000000000014', 'raghunathan-family-demo');

INSERT INTO
  payments.payment_method_venmo (payment_method_id, username)
VALUES
  ('01900000-0000-7000-8003-000000000006', 'lakshmi-r-demo'),
  ('01900000-0000-7000-8003-000000000007', 'bartholomew-fv-demo');

-- One charge per completed lesson, like in ChargeLesson. Priya's no-show has one
-- too, voided when the lesson was reopened
INSERT INTO
  payments.charges (student_id, amount_cents, description, source_type, source_id, charge_date, created_at, voided_at)
SELECT
  o.student_id,
  COALESCE(bp.default_rate_cents, 10000), -- Hiroshi's old rate
  'Lesson on ' || to_char(t.lesson_date, 'FMMonth FMDD, YYYY'),
  'lesson_occurrence',
  o.id::TEXT,
  t.lesson_date,
  t.charged_at,
  CASE WHEN o.status = 'no_show' THEN t.charged_at + INTERVAL '10 minutes' END
FROM
  schedules.lesson_occurrences o
  LEFT JOIN payments.billing_profiles bp ON bp.student_id = o.student_id
  CROSS JOIN LATERAL (
    SELECT
      (o.scheduled_date AT TIME ZONE o.timezone)::DATE AS lesson_date,
      o.scheduled_date + make_interval(mins => o.duration_mins) AS charged_at
  ) AS t
WHERE
  o.status = 'completed'
  OR (o.status = 'no_show' AND o.student_id = '01900000-0000-7000-8000-000000000006')
ORDER BY
  o.scheduled_date;

-- Zoë's trial was made free, like in ReplaceCharge
UPDATE payments.charges
SET
  voided_at = created_at + INTERVAL '5 minutes'
WHERE
  student_id = '01900000-0000-7000-8000-000000000014';

INSERT INTO
  payments.charges (student_id, amount_cents, description, source_type, source_id, charge_date, created_at)
SELECT
  student_id,
  0,
  'Free trial lesson',
  source_type,
  source_id,
  charge_date,
  voided_at
FROM
  payments.charges
WHERE
  student_id = '01900000-0000-7000-8000-000000000014';

-- Charges added by hand. Priya was charged for the same book twice
INSERT INTO
  payments.charges (student_id, amount_cents, description, source_type, source_id, charge_date, created_at, voided_at)
SELECT
  v.student_id::UUID,
  v.amount_cents,
  v.description,
  v.source_type::payments.charge_source,
  gen_random_uuid()::TEXT,
  c.monday - 8,
  t.added_at,
  CASE WHEN v.is_voided THEN t.added_at + INTERVAL '5 minutes' END
FROM
  (
    VALUES
      ('01900000-0000-7000-8000-000000000005', 1500, 'Late payment fee', 'late_fee', FALSE),
      ('01900000-0000-7000-8000-000000000006', 2450, 'Sheet music: 24 Italian Songs and Arias', 'manual_adjustment', TRUE),
      ('01900000-0000-7000-8000-000000000006', 2450, 'Sheet music: 24 Italian Songs and Arias', 'manual_adjustment', FALSE)
  ) AS v (student_id, amount_cents, description, source_type, is_voided)
  CROSS JOIN seed_clock c
  CROSS JOIN LATERAL (
    SELECT
      (c.monday - 8 + TIME '09:00') AT TIME ZONE 'America/Los_Angeles' AS added_at
  ) AS t;

-- Naomi's retainer, for this month and the two before it
INSERT INTO
  payments.charges (student_id, amount_cents, description, source_type, source_id, charge_date, created_at)
SELECT
  '01900000-0000-7000-8000-000000000010',
  32000,
  'Retainer for ' || to_char(m.first_day, 'FMMonth YYYY'),
  'monthly_retainer',
  gen_random_uuid()::TEXT,
  m.first_day,
  LEAST((m.first_day + TIME '08:00') AT TIME ZONE 'America/Los_Angeles', now())
FROM
  (
    SELECT
      (date_trunc('month', now() AT TIME ZONE 'America/Los_Angeles') - make_interval(months => n))::DATE AS first_day
    FROM
      generate_series(2, 0, -1) AS n
  ) AS m;

-- Students who pay right after each lesson, so they never owe anything
INSERT INTO
  payments.payments (idempotency_key, student_id, amount_cents, transaction_method, status, external_reference, received_at, settled_at, created_at, updated_at)
SELECT
  gen_random_uuid(),
  p.student_id,
  p.amount_cents,
  p.method::payments.transaction_method,
  'cleared',
  CASE p.method
    WHEN 'check' THEN (1040 + p.n)::TEXT
    WHEN 'zelle' THEN 'ZL-DEMO-' || lpad(p.n::TEXT, 4, '0')
    WHEN 'venmo' THEN 'VN-DEMO-' || lpad(p.n::TEXT, 4, '0')
  END,
  p.created_at,
  p.settled_at,
  p.created_at,
  p.settled_at
FROM
  (
    SELECT
      ch.student_id,
      ch.amount_cents,
      ch.created_at,
      v.method,
      LEAST(ch.created_at + CASE WHEN v.method = 'check' THEN INTERVAL '3 days' ELSE INTERVAL '0' END, now()) AS settled_at,
      row_number() OVER (PARTITION BY ch.student_id ORDER BY ch.created_at) AS n
    FROM
      payments.charges ch
      INNER JOIN (
        VALUES
          ('01900000-0000-7000-8000-000000000001', 'zelle'), -- Margaret
          ('01900000-0000-7000-8000-000000000002', 'check'), -- Amara
          ('01900000-0000-7000-8000-000000000004', 'venmo'), -- Hiroshi
          ('01900000-0000-7000-8000-000000000011', 'cash'), -- Caleb
          ('01900000-0000-7000-8000-000000000012', 'cash') -- Wren
      ) AS v (student_id, method) ON v.student_id::UUID = ch.student_id
  ) AS p
ORDER BY
  p.created_at;

-- Everyone else pays for several lessons at once. Day 0 is Monday
INSERT INTO
  payments.payments (idempotency_key, student_id, amount_cents, transaction_method, status, external_reference, received_at, settled_at, created_at, updated_at, voided_at)
SELECT
  gen_random_uuid(),
  v.student_id::UUID,
  v.amount_cents,
  v.method::payments.transaction_method,
  v.status::payments.payment_status,
  v.reference,
  t.received_at,
  CASE WHEN v.status IN ('cleared', 'refunded') THEN t.received_at END,
  t.received_at,
  CASE WHEN v.is_voided THEN t.received_at + INTERVAL '5 minutes' ELSE t.received_at END,
  CASE WHEN v.is_voided THEN t.received_at + INTERVAL '5 minutes' END
FROM
  (
    VALUES
      ('01900000-0000-7000-8000-000000000003', 22500, 'check', 'cleared', '1038', -6, 6, FALSE), -- Julian
      ('01900000-0000-7000-8000-000000000003', 30000, 'check', 'pending', '1052', -1, 6, TRUE), -- recorded twice
      ('01900000-0000-7000-8000-000000000003', 30000, 'check', 'pending', '1052', -1, 6, FALSE),
      ('01900000-0000-7000-8000-000000000005', 10000, 'cash', 'cleared', NULL, -7, 6, FALSE), -- Theo
      ('01900000-0000-7000-8000-000000000006', 56000, 'venmo', 'cleared', 'VN-DEMO-7731', -5, 6, FALSE), -- Priya
      ('01900000-0000-7000-8000-000000000006', 40000, 'paypal', 'cleared', 'PP-DEMO-5K2901', -1, 6, FALSE),
      ('01900000-0000-7000-8000-000000000007', 40000, 'venmo', 'cleared', 'VN-DEMO-6204', -5, 6, FALSE), -- Bartholomew
      ('01900000-0000-7000-8000-000000000007', 30000, 'venmo', 'cleared', 'VN-DEMO-8815', -2, 6, FALSE),
      ('01900000-0000-7000-8000-000000000008', 32000, 'paypal', 'cleared', 'PP-DEMO-1X7740', -5, 3, FALSE), -- Sofía
      ('01900000-0000-7000-8000-000000000008', 32000, 'paypal', 'refunded', 'PP-DEMO-1X7741', -5, 3, FALSE),
      ('01900000-0000-7000-8000-000000000008', 24000, 'paypal', 'cleared', 'PP-DEMO-9B3318', -1, 3, FALSE),
      ('01900000-0000-7000-8000-000000000009', 20000, 'check', 'cleared', '307', -7, 6, FALSE), -- Elliot
      ('01900000-0000-7000-8000-000000000009', 20000, 'check', 'bounced', '311', -1, 6, FALSE),
      ('01900000-0000-7000-8000-000000000013', 85000, 'zelle', 'cleared', 'ZL-DEMO-4420', -4, 0, FALSE) -- Grace, 10 lessons up front
  ) AS v (student_id, amount_cents, method, status, reference, week, day, is_voided)
  CROSS JOIN seed_clock c
  CROSS JOIN LATERAL (
    SELECT
      (c.monday + v.week * 7 + v.day + TIME '10:00') AT TIME ZONE 'America/Los_Angeles' AS received_at
  ) AS t
ORDER BY
  t.received_at;

-- Naomi has paid for the two earlier months, but not this one
INSERT INTO
  payments.payments (idempotency_key, student_id, amount_cents, transaction_method, status, external_reference, received_at, settled_at, created_at, updated_at)
SELECT
  gen_random_uuid(),
  ch.student_id,
  ch.amount_cents,
  'zelle',
  'cleared',
  'ZL-DEMO-' || to_char(ch.charge_date, 'YYYYMM'),
  t.paid_at,
  t.paid_at,
  t.paid_at,
  t.paid_at
FROM
  payments.charges ch
  CROSS JOIN LATERAL (
    SELECT
      ch.created_at + INTERVAL '2 days' AS paid_at
  ) AS t
WHERE
  ch.source_type = 'monthly_retainer'
  AND ch.charge_date < date_trunc('month', now() AT TIME ZONE 'America/Los_Angeles')
ORDER BY
  t.paid_at;

-- +goose Down
-- Margaret's id shows that the data came from this file
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM students.students WHERE id = '01900000-0000-7000-8000-000000000001')
    AND (
      EXISTS (SELECT FROM students.students)
      OR EXISTS (SELECT FROM schedules.lesson_schedules)
      OR EXISTS (SELECT FROM schedules.lesson_occurrences)
      OR EXISTS (SELECT FROM payments.billing_profiles)
      OR EXISTS (SELECT FROM payments.payments)
      OR EXISTS (SELECT FROM payments.charges)
    ) THEN
    RAISE EXCEPTION 'this data did not come from the dev seed, so nothing was removed';
  END IF;
END
$$;
-- +goose StatementEnd

-- Charges can't be truncated, so allow it only inside this transaction
ALTER TABLE payments.charges DISABLE TRIGGER charges_no_truncate;

TRUNCATE
  students.student_status_history,
  students.students_parents,
  students.parents,
  students.students,
  schedules.lesson_address,
  schedules.lesson_online_link,
  schedules.lesson_occurrences,
  schedules.default_address,
  schedules.default_online_link,
  schedules.lesson_schedules,
  payments.payments,
  payments.charges,
  payments.payment_method_zelle,
  payments.payment_method_paypal,
  payments.payment_method_venmo,
  payments.payment_methods,
  payments.billing_profiles
RESTART IDENTITY;

ALTER TABLE payments.charges ENABLE TRIGGER charges_no_truncate;
