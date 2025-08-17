-- Fix the current session to link to the behavioral bot configuration
WITH bot_config AS (
  SELECT bc.id as bot_config_id, bc.bot_alias, bc.organization_id
  FROM bot_configurations bc
  JOIN organizations o ON bc.organization_id = o.id
  WHERE o.domain = 'cvseeyou'
    AND bc.bot_alias = 'behavioralbot'
    AND bc.is_active = true
  LIMIT 1
),
session_info AS (
  SELECT is2.id, is2.title, is2.organization_id
  FROM interview_sessions is2
  WHERE is2.id = '5e612682-450f-4b91-a269-d7e673d4f8b6'
)
UPDATE interview_sessions 
SET bot_configuration_id = (SELECT bot_config_id FROM bot_config)
FROM session_info
WHERE interview_sessions.id = session_info.id
  AND EXISTS (SELECT 1 FROM bot_config)
RETURNING 
  interview_sessions.id, 
  interview_sessions.title,
  interview_sessions.bot_configuration_id,
  (SELECT bot_alias FROM bot_configurations WHERE id = interview_sessions.bot_configuration_id) as linked_bot_alias;
