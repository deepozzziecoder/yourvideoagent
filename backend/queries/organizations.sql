-- Organizations queries

-- name: CreateOrganization :one
INSERT INTO organizations (
    id, name, slug, domain, subdomain, brand_name, logo_url,
    primary_color, secondary_color, custom_css, plan_type,
    max_monthly_interviews, interviews_used_this_month,
    is_active, trial_ends_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
) RETURNING *;

-- name: GetOrganizationByID :one
SELECT * FROM organizations
WHERE id = $1;

-- name: GetOrganizationBySlug :one
SELECT * FROM organizations
WHERE slug = $1 AND is_active = TRUE;

-- name: GetOrganizationByDomain :one
SELECT * FROM get_organization_by_domain($1);

-- name: UpdateOrganization :one
UPDATE organizations SET
    name = $2,
    slug = $3,
    domain = $4,
    subdomain = $5,
    brand_name = $6,
    logo_url = $7,
    primary_color = $8,
    secondary_color = $9,
    custom_css = $10,
    plan_type = $11,
    max_monthly_interviews = $12,
    interviews_used_this_month = $13,
    is_active = $14,
    trial_ends_at = $15,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteOrganization :exec
DELETE FROM organizations
WHERE id = $1;

-- name: ListOrganizations :many
SELECT * FROM organizations
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: IncrementOrganizationInterviewCount :one
SELECT increment_organization_interview_count($1) as success;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM organizations;

-- name: GetActiveOrganizations :many
SELECT * FROM organizations
WHERE is_active = TRUE
ORDER BY created_at DESC;
