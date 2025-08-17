-- Users queries

-- name: CreateUser :one
INSERT INTO users (
    id, organization_id, email, password_hash, name, role,
    email_verified, email_verification_token, password_reset_token,
    password_reset_expires, preferences, is_active, last_login_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
) RETURNING *;

-- name: GetUserByID :one
SELECT id, organization_id, email, password_hash, name, role, email_verified, 
       email_verification_token, password_reset_token, password_reset_expires, 
       preferences, is_active, last_login_at, created_at, updated_at,
       is_super_admin, super_admin_permissions
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, organization_id, email, password_hash, name, role, email_verified, 
       email_verification_token, password_reset_token, password_reset_expires, 
       preferences, is_active, last_login_at, created_at, updated_at,
       is_super_admin, super_admin_permissions
FROM users
WHERE email = $1;

-- name: GetUsersByOrganization :many
SELECT * FROM users
WHERE organization_id = $1 AND is_active = TRUE
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetUserWithOrganization :one
SELECT 
    u.*,
    o.id as org_id,
    o.name as org_name,
    o.slug as org_slug,
    o.domain as org_domain,
    o.brand_name as org_brand_name,
    o.primary_color as org_primary_color,
    o.secondary_color as org_secondary_color
FROM users u
JOIN organizations o ON u.organization_id = o.id
WHERE u.id = $1;

-- name: UpdateUser :one
UPDATE users SET
    organization_id = $2,
    email = $3,
    password_hash = $4,
    name = $5,
    role = $6,
    email_verified = $7,
    email_verification_token = $8,
    password_reset_token = $9,
    password_reset_expires = $10,
    preferences = $11,
    is_active = $12,
    last_login_at = $13,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateUserLastLogin :one
UPDATE users SET
    last_login_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: CountUsersByOrganization :one
SELECT COUNT(*) FROM users
WHERE organization_id = $1 AND is_active = TRUE;

-- name: VerifyUserEmail :one
UPDATE users SET
    email_verified = TRUE,
    email_verification_token = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE email_verification_token = $1
RETURNING *;

-- name: SetPasswordResetToken :one
UPDATE users SET
    password_reset_token = $2,
    password_reset_expires = $3,
    updated_at = CURRENT_TIMESTAMP
WHERE email = $1
RETURNING *;

-- name: ResetPassword :one
UPDATE users SET
    password_hash = $2,
    password_reset_token = NULL,
    password_reset_expires = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE password_reset_token = $1 AND password_reset_expires > CURRENT_TIMESTAMP
RETURNING *;

-- name: UpdateUserPassword :one
UPDATE users SET
    password_hash = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;
