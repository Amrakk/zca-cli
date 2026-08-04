-- name: GetMessage :one
SELECT * FROM messages WHERE id = ?;

-- name: CreateMessage :exec
INSERT INTO messages (
    id, user_local_id, thread_id, sender_id, sender_name,
    is_self, is_group, data, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpsertMessage :exec
INSERT INTO messages (
    id, user_local_id, thread_id, sender_id, sender_name,
    is_self, is_group, data, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    user_local_id = excluded.user_local_id,
    thread_id = excluded.thread_id,
    sender_id = excluded.sender_id,
    sender_name = excluded.sender_name,
    is_self = excluded.is_self,
    is_group = excluded.is_group,
    data = excluded.data,
    created_at = excluded.created_at;

-- name: UpdateMessage :exec
UPDATE messages SET data = ?, sender_name = ?
WHERE id = ?;

-- name: DeleteMessage :exec
DELETE FROM messages WHERE id = ?;

-- name: GetMessagesByThread :many
SELECT * FROM (
    SELECT * FROM messages
    WHERE user_local_id = ? AND thread_id = ? AND is_group = ?
    ORDER BY created_at DESC, id DESC
    LIMIT 200
)
ORDER BY created_at, id;

-- name: GetLatestMessageID :one
SELECT id FROM messages
WHERE user_local_id = ? AND is_group = ?
ORDER BY created_at DESC, id DESC
LIMIT 1;
