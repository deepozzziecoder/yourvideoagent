-- Interview Sessions queries

-- name: CreateInterviewSession :one
INSERT INTO interview_sessions (
    id, organization_id, user_id, interview_id, title, description,
    meeting_url, meeting_platform, meeting_id, recall_bot_id,
    recall_bot_status, recall_bot_join_time, recall_bot_leave_time,
    transcription_provider, language_code, scheduled_start_time,
    scheduled_end_time, actual_start_time, actual_end_time,
    status, security_token, public_access, metadata, bot_configuration_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24
) RETURNING *;

-- name: GetInterviewSessionByID :one
SELECT * FROM interview_sessions
WHERE id = $1;

-- name: GetInterviewSessionByInterviewID :one
SELECT * FROM interview_sessions
WHERE interview_id = $1;

-- name: GetInterviewSessionsByOrganization :many
SELECT * FROM interview_sessions
WHERE organization_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetInterviewSessionsByUser :many
SELECT * FROM interview_sessions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetActiveInterviewSessions :many
SELECT * FROM interview_sessions
WHERE status = 'active'
ORDER BY actual_start_time DESC;

-- name: UpdateInterviewSession :one
UPDATE interview_sessions SET
    title = $2,
    description = $3,
    meeting_url = $4,
    meeting_platform = $5,
    meeting_id = $6,
    recall_bot_id = $7,
    recall_bot_status = $8,
    recall_bot_join_time = $9,
    recall_bot_leave_time = $10,
    scheduled_start_time = $11,
    scheduled_end_time = $12,
    actual_start_time = $13,
    actual_end_time = $14,
    status = $15,
    security_token = $16,
    public_access = $17,
    metadata = $18,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateInterviewSessionStatus :one
UPDATE interview_sessions SET
    status = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateRecallBotInfo :one
UPDATE interview_sessions SET
    recall_bot_id = $2,
    recall_bot_status = $3,
    recall_bot_join_time = $4,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteInterviewSession :exec
DELETE FROM interview_sessions
WHERE id = $1;

-- name: CountInterviewSessionsByBot :one
SELECT COUNT(*) FROM interview_sessions
WHERE bot_configuration_id = $1;
