-- Check what bot configurations exist for cvseeyou organization
SELECT 
  bc.id,
  bc.bot_alias,
  bc.bot_email,
  bc.bot_name,
  bc.bot_purpose,
  bc.is_active,
  o.domain as org_domain
FROM bot_configurations bc
JOIN organizations o ON bc.organization_id = o.id
WHERE o.domain = 'cvseeyou'
ORDER BY bc.created_at DESC;
