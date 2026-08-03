-- name: GetConversation :one
SELECT * FROM conversations WHERE id = ?;

-- name: CreateConversation :exec
INSERT INTO conversations (id, user_local_id, thread_id, thread_type, last_message_id, last_interaction)
VALUES (?, ?, ?, ?, ?, ?);

-- name: UpsertConversation :exec
INSERT INTO conversations (id, user_local_id, thread_id, thread_type, last_message_id, last_interaction)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(user_local_id, thread_id, thread_type) DO UPDATE SET
    last_message_id = excluded.last_message_id,
    last_interaction = excluded.last_interaction
WHERE excluded.last_interaction >= conversations.last_interaction;

-- name: UpdateConversation :exec
UPDATE conversations SET last_message_id = ?, last_interaction = ?
WHERE id = ?;

-- name: DeleteConversation :exec
DELETE FROM conversations WHERE id = ?;

-- name: GetConversationsByUser :many
SELECT * FROM conversations
WHERE user_local_id = ?
ORDER BY last_interaction DESC, id;

-- name: GetChatsByUser :many
SELECT
    conversations.*,
    CAST(CASE conversations.thread_type
        WHEN 0 THEN COALESCE(users.name, conversations.thread_id)
        ELSE COALESCE(groups.name, conversations.thread_id)
    END AS TEXT) AS name,
    COALESCE(messages.data, '') AS last_message
FROM conversations
LEFT JOIN users
    ON conversations.thread_type = 0
    AND users.local_id = conversations.thread_id
LEFT JOIN groups
    ON conversations.thread_type = 1
    AND groups.local_id = conversations.thread_id
LEFT JOIN messages
    ON messages.id = conversations.last_message_id
WHERE conversations.user_local_id = ?
ORDER BY conversations.last_interaction DESC, name COLLATE NOCASE, conversations.id;
