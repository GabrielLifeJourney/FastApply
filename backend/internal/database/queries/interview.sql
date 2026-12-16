-- name: OwnsApplication :one
SELECT EXISTS (SELECT 1 FROM application WHERE id = $1 AND account_id = $2);

-- Returns no row when the account already used this key.
-- name: CreateInterview :one
INSERT INTO interview (account_id, application_id, idempotency_key, request_hash, title, starts_at, minutes, time_zone, updated_at)
VALUES (@account_id, @application_id, @idempotency_key, @request_hash, @title, @starts_at, @minutes, @time_zone, @updated_at)
ON CONFLICT (account_id, idempotency_key) DO NOTHING
RETURNING id;

-- name: FindInterviewByKey :one
SELECT id, request_hash FROM interview WHERE account_id = $1 AND idempotency_key = $2;

-- name: FindInterview :one
SELECT id, application_id, title, starts_at, minutes, time_zone, cancelled, updated_at
FROM interview
WHERE id = $1 AND account_id = $2;

-- name: ListApplicationInterviews :many
SELECT id, application_id, title, starts_at, minutes, time_zone, cancelled, updated_at
FROM interview
WHERE application_id = $1 AND account_id = $2
ORDER BY starts_at, id;
