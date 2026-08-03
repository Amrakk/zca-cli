-- name: GetMessage :one
SELECT * FROM messages WHERE id = ?;

-- name: CreateMessage :exec
INSERT INTO messages (id, user_local_id, thread_id, is_self, is_group, data)
VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateMessage :exec
UPDATE messages SET data = ?
WHERE id = ?;

-- name: DeleteMessage :exec
DELETE FROM messages WHERE id = ?;

-- name: GetMessagesByThread :many
SELECT * FROM messages WHERE thread_id = ? ORDER BY id;