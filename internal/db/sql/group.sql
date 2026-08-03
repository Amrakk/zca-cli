-- name: GetGroup :one
SELECT * FROM groups WHERE id = ?;

-- name: CreateGroup :exec
INSERT INTO groups (id, local_id, name, name_normalized, avatar)
VALUES (?, ?, ?, ?, ?);

-- name: UpsertGroup :exec
INSERT INTO groups (id, local_id, name, name_normalized, avatar)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(local_id) DO UPDATE SET
    id = excluded.id,
    name = excluded.name,
    name_normalized = excluded.name_normalized,
    avatar = excluded.avatar;

-- name: UpdateGroup :exec
UPDATE groups SET name = ?, name_normalized = ?, avatar = ?
WHERE id = ?;

-- name: DeleteGroup :exec
DELETE FROM groups WHERE id = ?;
