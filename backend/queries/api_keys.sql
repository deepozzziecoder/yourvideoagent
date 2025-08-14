-- API Keys queries

-- name: CreateAPIKey :one
INSERT INTO api_keys (
    id, user_id, organization_id, name, key_hash, key_prefix,
    permissions, scopes, expires_at, is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetAPIKeyByHash :one
SELECT * FROM api_keys
WHERE key_hash = $1 AND is_active = TRUE;

-- name: GetAPIKeysByUser :many
SELECT * FROM api_keys
WHERE user_id = $1 AND is_active = TRUE
ORDER BY created_at DESC;

-- name: GetAPIKeysByOrganization :many
SELECT * FROM api_keys
WHERE organization_id = $1 AND is_active = TRUE
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateAPIKeyUsage :one
UPDATE api_keys SET
    last_used_at = CURRENT_TIMESTAMP,
    usage_count = usage_count + 1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateAPIKey :one
UPDATE api_keys SET
    name = $2,
    permissions = $3,
    scopes = $4,
    expires_at = $5,
    is_active = $6,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeactivateAPIKey :one
UPDATE api_keys SET
    is_active = FALSE,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteAPIKey :exec
DELETE FROM api_keys
WHERE id = $1;

-- name: CountAPIKeysByUser :one
SELECT COUNT(*) FROM api_keys
WHERE user_id = $1 AND is_active = TRUE;

-- name: GetExpiredAPIKeys :many
SELECT * FROM api_keys
WHERE expires_at < CURRENT_TIMESTAMP AND is_active = TRUE;

-- User Sessions queries

-- name: CreateUserSession :one
INSERT INTO user_sessions (
    id, user_id, refresh_token_hash, device_info, ip_address, user_agent, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetUserSessionByRefreshToken :one
SELECT * FROM user_sessions
WHERE refresh_token_hash = $1 AND is_active = TRUE AND expires_at > CURRENT_TIMESTAMP;

-- name: GetUserSessions :many
SELECT * FROM user_sessions
WHERE user_id = $1 AND is_active = TRUE
ORDER BY last_used_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateUserSessionUsage :one
UPDATE user_sessions SET
    last_used_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeactivateUserSession :one
UPDATE user_sessions SET
    is_active = FALSE,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeactivateAllUserSessions :exec
UPDATE user_sessions SET
    is_active = FALSE,
    updated_at = CURRENT_TIMESTAMP
WHERE user_id = $1;

-- name: CleanupExpiredSessions :exec
DELETE FROM user_sessions
WHERE expires_at < CURRENT_TIMESTAMP;

-- Auth Audit Log queries

-- name: CreateAuthAuditLog :one
INSERT INTO auth_audit_log (
    id, user_id, organization_id, event_type, ip_address, user_agent, metadata, success, failure_reason
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING *;

-- name: GetAuthAuditLogByUser :many
SELECT * FROM auth_audit_log
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetAuthAuditLogByOrganization :many
SELECT * FROM auth_audit_log
WHERE organization_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetFailedLoginAttempts :many
SELECT * FROM auth_audit_log
WHERE event_type = 'failed_login' 
  AND ip_address = $1 
  AND created_at > $2
ORDER BY created_at DESC;
