-- name: GetGroup :one
SELECT * FROM groups WHERE id = ?;

-- name: CreateGroup :exec
INSERT INTO groups (id, local_id, name, name_normalized, avatar)
VALUES (?, ?, ?, ?, ?);

-- name: UpdateGroup :exec
UPDATE groups SET name = ?, name_normalized = ?, avatar = ?
WHERE id = ?;

-- name: DeleteGroup :exec
DELETE FROM groups WHERE id = ?;