-- name: GetLocalSession :one
SELECT * FROM local_sessions WHERE id = ?;

-- name: CreateLocalSession :exec
INSERT INTO local_sessions (id, user_id, credentials, updated_at)
VALUES (?, ?, ?, ?);

-- name: UpsertLocalSession :exec
INSERT INTO local_sessions (id, user_id, credentials, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    user_id = excluded.user_id,
    credentials = excluded.credentials,
    updated_at = excluded.updated_at;

-- name: UpdateLocalSession :exec
UPDATE local_sessions SET credentials = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteLocalSession :exec
DELETE FROM local_sessions WHERE id = ?;

-- name: GetLocalSessionByUser :one
SELECT * FROM local_sessions WHERE user_id = ?;
