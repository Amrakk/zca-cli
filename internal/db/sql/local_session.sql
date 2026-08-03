-- name: GetLocalSession :one
SELECT * FROM local_sessions WHERE id = ?;

-- name: CreateLocalSession :exec
INSERT INTO local_sessions (id, user_id, imei, cookie)
VALUES (?, ?, ?, ?);

-- name: UpdateLocalSession :exec
UPDATE local_sessions SET imei = ?, cookie = ?
WHERE id = ?;

-- name: DeleteLocalSession :exec
DELETE FROM local_sessions WHERE id = ?;

-- name: GetLocalSessionByUser :one
SELECT * FROM local_sessions WHERE user_id = ?;