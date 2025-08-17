-- name: GetBotTemplates :many
SELECT 
    id,
    template_name,
    template_description,
    bot_purpose,
    default_bot_name,
    default_display_name,
    default_description,
    default_instructions,
    default_persona,
    default_system_prompt,
    default_meeting_goals,
    recommended_ai_model,
    recommended_temperature,
    recommended_max_tokens,
    is_active,
    created_at
FROM bot_templates 
WHERE is_active = true
ORDER BY template_name;

-- name: GetBotTemplateByID :one
SELECT 
    id,
    template_name,
    template_description,
    bot_purpose,
    default_bot_name,
    default_display_name,
    default_description,
    default_instructions,
    default_persona,
    default_system_prompt,
    default_meeting_goals,
    recommended_ai_model,
    recommended_temperature,
    recommended_max_tokens,
    is_active,
    created_at
FROM bot_templates 
WHERE id = $1 AND is_active = true;

-- name: CreateBotTemplate :one
INSERT INTO bot_templates (
    template_name,
    template_description,
    bot_purpose,
    default_bot_name,
    default_display_name,
    default_description,
    default_instructions,
    default_persona,
    default_system_prompt,
    default_meeting_goals,
    recommended_ai_model,
    recommended_temperature,
    recommended_max_tokens
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
) RETURNING *;

-- name: UpdateBotTemplate :one
UPDATE bot_templates 
SET 
    template_name = $2,
    template_description = $3,
    bot_purpose = $4,
    default_bot_name = $5,
    default_display_name = $6,
    default_description = $7,
    default_instructions = $8,
    default_persona = $9,
    default_system_prompt = $10,
    default_meeting_goals = $11,
    recommended_ai_model = $12,
    recommended_temperature = $13,
    recommended_max_tokens = $14
WHERE id = $1
RETURNING *;

-- name: DeleteBotTemplate :exec
UPDATE bot_templates 
SET is_active = false 
WHERE id = $1;
