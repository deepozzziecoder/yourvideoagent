-- Shared email accounts management queries

-- name: CreateSharedEmailAccount :one
INSERT INTO shared_email_accounts (
    organization_id, email_address, email_name, email_provider,
    email_password_encrypted, imap_host, imap_port, imap_use_ssl, imap_use_starttls,
    smtp_host, smtp_port, smtp_use_ssl, smtp_use_starttls,
    is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
) RETURNING *;

-- name: GetSharedEmailAccountsByOrgID :many
SELECT * FROM shared_email_accounts 
WHERE organization_id = $1 AND is_active = true
ORDER BY email_address;

-- name: GetSharedEmailAccountByID :one
SELECT * FROM shared_email_accounts 
WHERE id = $1;

-- name: UpdateSharedEmailAccount :one
UPDATE shared_email_accounts SET
    email_address = COALESCE($2, email_address),
    email_name = COALESCE($3, email_name),
    email_provider = COALESCE($4, email_provider),
    email_password_encrypted = COALESCE($5, email_password_encrypted),
    imap_host = COALESCE($6, imap_host),
    imap_port = COALESCE($7, imap_port),
    imap_use_ssl = COALESCE($8, imap_use_ssl),
    imap_use_starttls = COALESCE($9, imap_use_starttls),
    smtp_host = COALESCE($10, smtp_host),
    smtp_port = COALESCE($11, smtp_port),
    smtp_use_ssl = COALESCE($12, smtp_use_ssl),
    smtp_use_starttls = COALESCE($13, smtp_use_starttls),
    is_active = COALESCE($14, is_active),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateSharedEmailConnectionStatus :exec
UPDATE shared_email_accounts SET
    connection_test_passed = $2,
    last_connection_test_at = NOW(),
    last_error = CASE WHEN $2 THEN NULL ELSE $3 END,
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteSharedEmailAccount :exec
DELETE FROM shared_email_accounts WHERE id = $1;

-- name: CheckSharedEmailExists :one
SELECT COUNT(*) FROM shared_email_accounts 
WHERE organization_id = $1 AND email_address = $2;

-- name: GetBotsUsingSharedEmail :many
SELECT bc.*, sea.email_address as shared_email_address
FROM bot_configurations bc
JOIN shared_email_accounts sea ON bc.shared_email_account_id = sea.id
WHERE sea.id = $1;
