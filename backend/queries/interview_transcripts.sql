-- Interview Transcripts queries

-- name: CreateInterviewTranscript :one
INSERT INTO interview_transcripts (
    id, interview_session_id, speaker_id, speaker_name, speaker_email,
    is_host, content, original_content, start_time_ms, end_time_ms,
    sequence_number, confidence_score, word_count, is_final, is_partial,
    source, language_code, language_confidence, webhook_id, processed_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
) RETURNING *;

-- name: GetTranscriptsBySession :many
SELECT * FROM interview_transcripts
WHERE interview_session_id = $1
ORDER BY sequence_number ASC;

-- name: GetFinalTranscriptsBySession :many
SELECT * FROM interview_transcripts
WHERE interview_session_id = $1 AND is_final = TRUE
ORDER BY sequence_number ASC;

-- name: GetLatestTranscripts :many
SELECT * FROM interview_transcripts
WHERE interview_session_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetTranscriptsBySpeaker :many
SELECT * FROM interview_transcripts
WHERE interview_session_id = $1 AND speaker_id = $2
ORDER BY sequence_number ASC;

-- name: UpdateTranscript :one
UPDATE interview_transcripts SET
    content = $2,
    is_final = $3,
    is_partial = $4,
    confidence_score = $5,
    word_count = $6
WHERE id = $1
RETURNING *;

-- name: DeleteTranscript :exec
DELETE FROM interview_transcripts
WHERE id = $1;

-- name: CountTranscriptsBySession :one
SELECT COUNT(*) FROM interview_transcripts
WHERE interview_session_id = $1;

-- name: GetTranscriptStatsBySession :one
SELECT 
    COUNT(*) as total_transcripts,
    COUNT(*) FILTER (WHERE is_final = TRUE) as final_transcripts,
    COUNT(*) FILTER (WHERE is_partial = TRUE) as partial_transcripts,
    AVG(confidence_score) as avg_confidence,
    SUM(word_count) as total_words
FROM interview_transcripts
WHERE interview_session_id = $1;
