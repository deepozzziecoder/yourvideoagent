-- name: CreateAIInsight :one
INSERT INTO ai_insights (
    id, session_id, insight_type, category, title, 
    description, confidence, severity, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING *;

-- name: GetSessionInsights :many
SELECT * FROM ai_insights 
WHERE session_id = $1 
ORDER BY created_at DESC;

-- name: GetInsightsByType :many
SELECT * FROM ai_insights 
WHERE session_id = $1 AND insight_type = $2 
ORDER BY confidence DESC, created_at DESC;

-- name: GetHighConfidenceInsights :many
SELECT * FROM ai_insights 
WHERE session_id = $1 AND confidence >= $2 
ORDER BY confidence DESC, created_at DESC;

-- name: GetInsightByID :one
SELECT * FROM ai_insights 
WHERE id = $1;

-- name: UpdateAIInsight :one
UPDATE ai_insights 
SET 
    title = $2,
    description = $3,
    confidence = $4,
    severity = $5,
    metadata = $6,
    updated_at = NOW()
WHERE id = $1 
RETURNING *;

-- name: DeleteAIInsight :exec
DELETE FROM ai_insights 
WHERE id = $1;
