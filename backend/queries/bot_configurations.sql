-- name: GetBotConfigsByOrgID :many
SELECT * FROM bot_configurations 
WHERE organization_id = $1 
ORDER BY created_at DESC;

-- name: GetBotConfigByID :one
SELECT * FROM bot_configurations 
WHERE id = $1;

-- name: GetBotConfigByOrgID :one
SELECT * FROM bot_configurations 
WHERE organization_id = $1 
LIMIT 1;

-- name: GetBotConfigByEmail :one
SELECT * FROM bot_configurations 
WHERE bot_email = $1;

-- name: CreateBotConfiguration :one
INSERT INTO bot_configurations (
    organization_id, bot_email, bot_name, bot_display_name, bot_signature,
    bot_alias, shared_email_address, use_shared_email, shared_email_account_id,
    email_provider, email_username, email_password_encrypted,
    imap_host, imap_port, imap_use_ssl, imap_use_starttls,
    smtp_host, smtp_port, smtp_use_ssl, smtp_use_starttls,
    email_check_interval_minutes, auto_join_meetings, auto_leave_after_minutes,
    join_early_minutes, meeting_url_patterns, subject_keywords,
    is_active, status, created_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18, $19, $20,
    $21, $22, $23,
    $24, $25, $26,
    $27, $28, $29
) RETURNING *;

-- name: UpdateBotConfiguration :one
UPDATE bot_configurations SET
    bot_email = COALESCE($2, bot_email),
    bot_name = COALESCE($3, bot_name),
    bot_display_name = COALESCE($4, bot_display_name),
    bot_signature = COALESCE($5, bot_signature),
    bot_alias = COALESCE($6, bot_alias),
    shared_email_address = COALESCE($7, shared_email_address),
    use_shared_email = COALESCE($8, use_shared_email),
    shared_email_account_id = COALESCE($9, shared_email_account_id),
    email_provider = COALESCE($10, email_provider),
    email_username = COALESCE($11, email_username),
    email_password_encrypted = COALESCE($12, email_password_encrypted),
    imap_host = COALESCE($13, imap_host),
    imap_port = COALESCE($14, imap_port),
    imap_use_ssl = COALESCE($15, imap_use_ssl),
    imap_use_starttls = COALESCE($16, imap_use_starttls),
    smtp_host = COALESCE($17, smtp_host),
    smtp_port = COALESCE($18, smtp_port),
    smtp_use_ssl = COALESCE($19, smtp_use_ssl),
    smtp_use_starttls = COALESCE($20, smtp_use_starttls),
    email_check_interval_minutes = COALESCE($21, email_check_interval_minutes),
    auto_join_meetings = COALESCE($22, auto_join_meetings),
    auto_leave_after_minutes = COALESCE($23, auto_leave_after_minutes),
    join_early_minutes = COALESCE($24, join_early_minutes),
    meeting_url_patterns = COALESCE($25, meeting_url_patterns),
    subject_keywords = COALESCE($26, subject_keywords),
    is_active = COALESCE($27, is_active),
    status = COALESCE($28, status),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateBotStatus :exec
UPDATE bot_configurations SET
    is_active = $2,
    status = CASE WHEN $2 THEN 'active' ELSE 'disabled' END,
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateBotConnectionStatus :exec
UPDATE bot_configurations SET
    connection_test_passed = $2,
    last_error = CASE WHEN $2 THEN NULL ELSE $3 END,
    last_error_at = CASE WHEN $2 THEN NULL ELSE NOW() END,
    status = CASE WHEN $2 THEN 'active' ELSE 'error' END,
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateBotLastEmailCheck :exec
UPDATE bot_configurations SET
    last_email_check_at = NOW(),
    last_successful_check_at = CASE WHEN $2 THEN NOW() ELSE last_successful_check_at END,
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteBotConfiguration :exec
DELETE FROM bot_configurations WHERE id = $1;

-- name: CheckBotEmailExists :one
SELECT COUNT(*) FROM bot_configurations WHERE bot_email = $1;

-- name: GetActiveBotConfigurations :many
SELECT * FROM bot_configurations 
WHERE is_active = true 
ORDER BY last_email_check_at ASC NULLS FIRST;

-- Email monitoring logs queries
-- name: CreateEmailMonitoringLog :one
INSERT INTO email_monitoring_logs (
    bot_configuration_id, message_id, subject, sender_email, sender_name,
    received_at, status, processing_result, meeting_detected, meeting_url,
    meeting_start_time, meeting_end_time, meeting_type, session_created,
    session_id, error_message, retry_count
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10,
    $11, $12, $13, $14,
    $15, $16, $17
) RETURNING *;

-- name: CheckEmailAlreadyProcessed :one
SELECT id FROM email_monitoring_logs 
WHERE bot_configuration_id = $1 AND message_id = $2 
LIMIT 1;

-- name: GetEmailLogsByBotID :many
SELECT * FROM email_monitoring_logs 
WHERE bot_configuration_id = $1 
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetEmailLogsCount :one
SELECT COUNT(*) FROM email_monitoring_logs 
WHERE bot_configuration_id = $1;

-- name: GetEmailStatsByBotID :one
SELECT 
    COUNT(*) as emails_processed,
    COUNT(*) FILTER (WHERE meeting_detected = true) as meetings_detected,
    COUNT(*) FILTER (WHERE session_created = true) as sessions_created,
    COUNT(*) FILTER (WHERE status = 'error') as error_count,
    MAX(created_at) as last_check
FROM email_monitoring_logs 
WHERE bot_configuration_id = $1 
AND created_at >= NOW() - INTERVAL '1 day' * $2;

-- Bot health checks
-- name: CreateBotHealthCheck :one
INSERT INTO bot_health_checks (
    bot_configuration_id, check_type, status, response_time_ms, 
    error_message, details
) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetLatestHealthCheck :one
SELECT * FROM bot_health_checks 
WHERE bot_configuration_id = $1 AND check_type = $2 
ORDER BY created_at DESC 
LIMIT 1;
