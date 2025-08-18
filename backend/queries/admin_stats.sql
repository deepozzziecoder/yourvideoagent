-- Admin Statistics queries

-- name: GetTotalUsers :one
SELECT COUNT(*) FROM users WHERE is_active = TRUE;

-- name: GetTotalInterviews :one
SELECT COUNT(*) FROM interview_sessions;

-- name: GetActiveInterviews :one
SELECT COUNT(*) FROM interview_sessions WHERE status = 'active';

-- name: GetRecentInterviews :one
SELECT COUNT(*) FROM interview_sessions 
WHERE created_at >= CURRENT_DATE - INTERVAL '30 days';

-- name: GetMonthlyRevenue :one
SELECT COALESCE(SUM(
    CASE 
        WHEN o.plan_type = 'pro' THEN 29.0
        WHEN o.plan_type = 'enterprise' THEN 99.0
        ELSE 0.0
    END
), 0.0) as monthly_revenue
FROM organizations o 
WHERE o.is_active = TRUE;

-- name: GetTotalRevenue :one
SELECT COALESCE(SUM(
    CASE 
        WHEN o.plan_type = 'pro' THEN 29.0 * EXTRACT(month FROM AGE(CURRENT_DATE, o.created_at))
        WHEN o.plan_type = 'enterprise' THEN 99.0 * EXTRACT(month FROM AGE(CURRENT_DATE, o.created_at))
        ELSE 0.0
    END
), 0.0) as total_revenue
FROM organizations o 
WHERE o.is_active = TRUE;

-- name: GetGrowthRate :one
SELECT 
    CASE 
        WHEN prev_month.count = 0 THEN 0.0
        ELSE ((curr_month.count - prev_month.count)::float / prev_month.count::float) * 100
    END as growth_rate
FROM 
    (SELECT COUNT(*) as count FROM organizations 
     WHERE created_at >= CURRENT_DATE - INTERVAL '30 days') curr_month,
    (SELECT COUNT(*) as count FROM organizations 
     WHERE created_at >= CURRENT_DATE - INTERVAL '60 days' 
     AND created_at < CURRENT_DATE - INTERVAL '30 days') prev_month;

-- name: GetSystemUptime :one
SELECT EXTRACT(EPOCH FROM (CURRENT_TIMESTAMP - pg_postmaster_start_time()))::bigint as uptime_seconds
FROM pg_postmaster_start_time();

-- name: GetSystemResponseTime :one
SELECT EXTRACT(milliseconds FROM (CURRENT_TIMESTAMP - CURRENT_TIMESTAMP))::int as response_time_ms;

-- name: GetErrorRate :one
SELECT 
    CASE 
        WHEN total_sessions.count = 0 THEN 0.0
        ELSE (failed_sessions.count::float / total_sessions.count::float) * 100
    END as error_rate
FROM 
    (SELECT COUNT(*) as count FROM interview_sessions 
     WHERE created_at >= CURRENT_DATE - INTERVAL '24 hours') total_sessions,
    (SELECT COUNT(*) as count FROM interview_sessions 
     WHERE status = 'failed' 
     AND created_at >= CURRENT_DATE - INTERVAL '24 hours') failed_sessions;

-- name: GetRecentOrganizations :many
SELECT id, name, plan_type, is_active, created_at
FROM organizations 
ORDER BY created_at DESC 
LIMIT $1;
