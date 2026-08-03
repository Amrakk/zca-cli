-- +goose Up

CREATE TABLE IF NOT EXISTS users (
    id TEXT NOT NULL PRIMARY KEY,          -- global user id
    local_id TEXT NOT NULL,                -- zalo local user id
    name TEXT NOT NULL,
    name_normalized TEXT NOT NULL,
    avatar TEXT,
    phone_number TEXT,
    gender TINYINT DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_local_id
ON users (local_id);

CREATE TABLE IF NOT EXISTS groups (
    id TEXT NOT NULL PRIMARY KEY,          -- global group id
    local_id TEXT NOT NULL,                -- zalo local group id
    name TEXT NOT NULL,
    name_normalized TEXT NOT NULL,
    avatar TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_groups_local_id
ON groups (local_id);

CREATE TABLE IF NOT EXISTS conversations (
    id TEXT NOT NULL PRIMARY KEY,
    user_local_id TEXT NOT NULL,            -- self (zalo local id)
    thread_id TEXT NOT NULL,                -- zalo thread id
    thread_type TINYINT NOT NULL DEFAULT 0 CHECK (thread_type IN (0, 1)), -- 0=user, 1=group
    last_message_id TEXT NOT NULL DEFAULT '',
    last_interaction INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_conversations_user_thread
ON conversations (user_local_id, thread_id, thread_type);

CREATE INDEX IF NOT EXISTS idx_conversations_user_last_interaction
ON conversations (user_local_id, last_interaction DESC);

CREATE TABLE IF NOT EXISTS local_sessions (
    id TEXT NOT NULL PRIMARY KEY,
    user_id TEXT NOT NULL,                  -- global user id (self)
    credentials TEXT NOT NULL,              -- JSON-encoded zcago.Credentials
    updated_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_local_sessions_user
ON local_sessions (user_id);

CREATE TABLE IF NOT EXISTS messages (
    id TEXT NOT NULL PRIMARY KEY,            -- zalo message id
    user_local_id TEXT NOT NULL,             -- self local id
    thread_id TEXT NOT NULL,                 -- user or group local id
    sender_id TEXT NOT NULL,
    sender_name TEXT NOT NULL DEFAULT '',
    is_self BOOLEAN NOT NULL CHECK (is_self IN (0, 1)),
    is_group TINYINT NOT NULL CHECK (is_group IN (0, 1)),
    data TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_messages_user_thread
ON messages (user_local_id, thread_id, is_group, created_at, id);

-- +goose Down

DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS local_sessions;
DROP TABLE IF EXISTS groups;
DROP TABLE IF EXISTS users;
