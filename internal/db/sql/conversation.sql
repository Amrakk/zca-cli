-- name: GetConversation :one
SELECT * FROM conversations WHERE id = ?;

-- name: CreateConversation :exec
INSERT INTO conversations (id, user_local_id, thread_id, thread_type, last_message_id, last_interaction)
VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateConversation :exec
UPDATE conversations SET last_message_id = ?, last_interaction = ?
WHERE id = ?;

-- name: DeleteConversation :exec
DELETE FROM conversations WHERE id = ?;

-- name: GetConversationsByUser :many
SELECT * FROM conversations WHERE user_local_id = ?;
