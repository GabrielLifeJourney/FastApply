-- name: SaveAccount :one
INSERT INTO account (discord_id, username, display_name, avatar)
VALUES ($1, $2, $3, $4)
ON CONFLICT (discord_id) DO UPDATE
SET username = EXCLUDED.username, display_name = EXCLUDED.display_name, avatar = EXCLUDED.avatar
RETURNING id;

-- The lifetime is fixed on purpose: membership is only checked at login, so using a session must not extend it.
-- name: CreateSession :exec
INSERT INTO session (account_id, token_hash, user_agent, expires_at)
VALUES ($1, $2, $3, now() + interval '168 hours');

-- name: DeleteExpiredSessions :exec
DELETE FROM session WHERE account_id = $1 AND expires_at <= now();

-- name: DeleteSessionByToken :exec
DELETE FROM session WHERE token_hash = $1;

-- name: FindSession :one
SELECT session.id AS session_id, account.id AS account_id, account.discord_id, account.username,
    account.display_name, account.avatar, account.created_at
FROM session
JOIN account ON account.id = session.account_id
WHERE session.token_hash = $1 AND session.expires_at > now();
