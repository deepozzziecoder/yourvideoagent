-- Bot alias management queries for shared email system

-- name: CreateBotWithAlias :one
INSERT INTO bot_configurations (
    organization_id,
    bot_email,
    bot_name,
    bot_display_name,
    bot_alias,
    shared_email_address,
    use_shared_email,
    email_provider,
    email_username,
    email_password_encrypted,
    imap_host,
    imap_port,
    imap_use_ssl,
    smtp_host,
    smtp_port,
    smtp_use_ssl,
    smtp_use_starttls,
    email_check_interval_minutes,
    auto_join_meetings,
    is_active,
    status,
    created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22
) RETURNING *;

-- name: GetBotConfigsByOrgIDWithAliases :many
SELECT * FROM bot_configurations 
WHERE organization_id = $1 
ORDER BY created_at DESC;

-- name: GetBotConfigByAlias :one
SELECT * FROM bot_configurations 
WHERE organization_id = $1 
  AND bot_alias = $2 
  AND use_shared_email = true 
  AND is_active = true;

-- name: GetSharedEmailBots :many
SELECT * FROM bot_configurations 
WHERE organization_id = $1 
  AND use_shared_email = true 
  AND is_active = true
ORDER BY bot_alias;

-- name: UpdateBotAlias :one
UPDATE bot_configurations SET
    bot_name = $2,
    bot_display_name = $3,
    bot_alias = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;
