-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: CreateUser :exec
INSERT INTO users (id, local_id, name, name_normalized, avatar, phone_number, gender)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpsertUser :exec
INSERT INTO users (id, local_id, name, name_normalized, avatar, phone_number, gender)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(local_id) DO UPDATE SET
    id = excluded.id,
    name = excluded.name,
    name_normalized = excluded.name_normalized,
    avatar = excluded.avatar,
    phone_number = excluded.phone_number,
    gender = excluded.gender;

-- name: UpdateUser :exec
UPDATE users SET name = ?, name_normalized = ?, avatar = ?, phone_number = ?, gender = ?
WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;
