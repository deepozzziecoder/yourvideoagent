-- Fix the current session to link to the behavioral bot configuration
-- Handle case differences in bot alias matching
UPDATE interview_sessions 
SET bot_configuration_id = '5bde7c74-7901-4538-b39e-cdeb4d44d249'
WHERE id = '5e612682-450f-4b91-a269-d7e673d4f8b6'
RETURNING 
  id, 
  title,
  bot_configuration_id,
  (SELECT bot_alias FROM bot_configurations WHERE id = bot_configuration_id) as linked_bot_alias;
