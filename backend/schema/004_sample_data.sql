-- Sample organization for testing
INSERT INTO organizations (
    id,
    name,
    slug,
    domain,
    brand_name,
    primary_color,
    secondary_color,
    plan_type,
    max_monthly_interviews
) VALUES (
    uuid_generate_v4(),
    'YourVideoAgent Demo',
    'demo',
    'demo.yourvideoagent.com',
    'YourVideoAgent Demo',
    '#3B82F6',
    '#1E40AF',
    'pro',
    500
);

-- Sample user
INSERT INTO users (
    organization_id,
    email,
    name,
    role,
    email_verified,
    is_active
) VALUES (
    (SELECT id FROM organizations WHERE slug = 'demo'),
    'demo@yourvideoagent.com',
    'Demo User',
    'admin',
    TRUE,
    TRUE
);
