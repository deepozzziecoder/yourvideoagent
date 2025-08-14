package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
)

type OrganizationService struct {
	queries *db.Queries
}

type OrganizationConfig struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Slug     string                 `json:"slug"`
	Domain   string                 `json:"domain,omitempty"`
	Status   string                 `json:"status"`
	Plan     string                 `json:"plan"`
	Features map[string]interface{} `json:"features"`
	Limits   map[string]interface{} `json:"limits"`
	Branding *BrandingConfig        `json:"branding,omitempty"`
}

type BrandingConfig struct {
	LogoLightURL    string                 `json:"logo_light_url,omitempty"`
	LogoDarkURL     string                 `json:"logo_dark_url,omitempty"`
	FaviconURL      string                 `json:"favicon_url,omitempty"`
	BrandColors     map[string]interface{} `json:"brand_colors"`
	CustomCSS       string                 `json:"custom_css,omitempty"`
	ThemeConfig     map[string]interface{} `json:"theme_config"`
	PlatformName    string                 `json:"platform_name"`
	PlatformTagline string                 `json:"platform_tagline,omitempty"`
	SupportEmail    string                 `json:"support_email,omitempty"`
}

// Default feature flags
var DefaultFeatures = map[string]interface{}{
	"ai_insights":          true,
	"real_time_transcript": true,
	"bot_recording":        true,
	"export_pdf":           false,
	"custom_branding":      false,
	"api_access":           false,
	"sso":                  false,
	"advanced_analytics":   false,
	"admin_access":         false,
}

// Default limits
var DefaultLimits = map[string]interface{}{
	"interviews_per_month": 50,
	"max_users":            10,
	"storage_gb":           5,
	"api_calls_per_day":    1000,
}

func NewOrganizationService(queries *db.Queries) *OrganizationService {
	return &OrganizationService{
		queries: queries,
	}
}

// CreateOrganization creates a new organization with default settings
func (s *OrganizationService) CreateOrganization(ctx context.Context, name, slug string) (*OrganizationConfig, error) {
	// Generate organization ID
	orgID := uuid.New()

	// Create default branding colors
	primaryColor := "#3b82f6"
	secondaryColor := "#64748b"

	// Create organization in database
	orgDB, err := s.queries.CreateOrganization(ctx, db.CreateOrganizationParams{
		ID:                      pgtype.UUID{Bytes: orgID, Valid: true},
		Name:                    name,
		Slug:                    slug,
		Domain:                  pgtype.Text{},
		Subdomain:               pgtype.Text{},
		BrandName:               pgtype.Text{},
		LogoUrl:                 pgtype.Text{},
		PrimaryColor:            pgtype.Text{String: primaryColor, Valid: true},
		SecondaryColor:          pgtype.Text{String: secondaryColor, Valid: true},
		CustomCss:               pgtype.Text{},
		PlanType:                pgtype.Text{String: "free", Valid: true},
		MaxMonthlyInterviews:    pgtype.Int4{Int32: 50, Valid: true},
		InterviewsUsedThisMonth: pgtype.Int4{Int32: 0, Valid: true},
		IsActive:                pgtype.Bool{Bool: true, Valid: true},
		TrialEndsAt:             pgtype.Timestamptz{},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}

	// Convert to service model
	return s.convertDBToConfig(&orgDB), nil
}

// GetOrganizationConfig retrieves complete organization configuration
func (s *OrganizationService) GetOrganizationConfig(ctx context.Context, orgID string) (*OrganizationConfig, error) {
	// Parse UUID
	id, err := uuid.Parse(orgID)
	if err != nil {
		return nil, fmt.Errorf("invalid organization ID: %w", err)
	}

	// Query database
	org, err := s.queries.GetOrganizationByID(ctx, uuidToPgUUID(id))
	if err != nil {
		return nil, fmt.Errorf("failed to get organization: %w", err)
	}

	return s.convertDBToConfig(&org), nil
}

// GetOrganizationByDomain finds organization by custom domain
func (s *OrganizationService) GetOrganizationByDomain(ctx context.Context, domain string) (*OrganizationConfig, error) {
	// Use the database function for domain lookup
	org, err := s.queries.GetOrganizationByDomain(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("failed to get organization by domain: %w", err)
	}

	return s.convertDBToConfig(&org), nil
}

// GetOrganizationBySlug finds organization by slug
func (s *OrganizationService) GetOrganizationBySlug(ctx context.Context, slug string) (*OrganizationConfig, error) {
	org, err := s.queries.GetOrganizationBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to get organization by slug: %w", err)
	}

	return s.convertDBToConfig(&org), nil
}

// UpdateBranding updates organization branding configuration
func (s *OrganizationService) UpdateBranding(ctx context.Context, orgID string, branding *BrandingConfig) error {
	// Parse UUID
	id, err := uuid.Parse(orgID)
	if err != nil {
		return fmt.Errorf("invalid organization ID: %w", err)
	}

	// Get current organization
	org, err := s.queries.GetOrganizationByID(ctx, uuidToPgUUID(id))
	if err != nil {
		return fmt.Errorf("failed to get organization: %w", err)
	}

	// Extract brand colors
	primaryColor := "#3b82f6"
	secondaryColor := "#64748b"

	if branding.BrandColors != nil {
		if primary, ok := branding.BrandColors["primary"].(string); ok {
			primaryColor = primary
		}
		if secondary, ok := branding.BrandColors["secondary"].(string); ok {
			secondaryColor = secondary
		}
	}

	// Update organization with new branding
	_, err = s.queries.UpdateOrganization(ctx, db.UpdateOrganizationParams{
		ID:                      uuidToPgUUID(id),
		Name:                    org.Name,
		Slug:                    org.Slug,
		Domain:                  org.Domain,
		Subdomain:               org.Subdomain,
		BrandName:               stringToPgText(branding.PlatformName),
		LogoUrl:                 stringToPgText(branding.LogoLightURL),
		PrimaryColor:            stringToPgText(primaryColor),
		SecondaryColor:          stringToPgText(secondaryColor),
		CustomCss:               stringToPgText(branding.CustomCSS),
		PlanType:                org.PlanType,
		MaxMonthlyInterviews:    org.MaxMonthlyInterviews,
		InterviewsUsedThisMonth: org.InterviewsUsedThisMonth,
		IsActive:                org.IsActive,
		TrialEndsAt:             org.TrialEndsAt,
	})

	return err
}

// CheckFeatureEnabled checks if a feature is enabled for the organization
func (s *OrganizationService) CheckFeatureEnabled(ctx context.Context, orgID, feature string) (bool, error) {
	config, err := s.GetOrganizationConfig(ctx, orgID)
	if err != nil {
		return false, err
	}

	if enabled, exists := config.Features[feature]; exists {
		if enabledBool, ok := enabled.(bool); ok {
			return enabledBool, nil
		}
	}

	// Default to false if feature not found
	return false, nil
}

// ValidateSlug checks if a slug is available
func (s *OrganizationService) ValidateSlug(ctx context.Context, slug string) error {
	slug = strings.ToLower(strings.TrimSpace(slug))

	// Reserved slugs
	reserved := []string{"api", "www", "app", "admin", "support", "help", "blog", "docs"}
	for _, r := range reserved {
		if slug == r {
			return fmt.Errorf("slug '%s' is reserved", slug)
		}
	}

	// Check if already exists in database
	_, err := s.queries.GetOrganizationBySlug(ctx, slug)
	if err == nil {
		return fmt.Errorf("slug '%s' is already taken", slug)
	}

	// If we get an error, it likely means the slug doesn't exist, which is good
	return nil
}

// ListOrganizations returns a list of all organizations (admin function)
func (s *OrganizationService) ListOrganizations(ctx context.Context, limit, offset int) ([]*OrganizationConfig, error) {
	// Convert to int32 for database
	dbLimit := int32(limit)
	dbOffset := int32(offset)

	orgs, err := s.queries.ListOrganizations(ctx, db.ListOrganizationsParams{
		Limit:  dbLimit,
		Offset: dbOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list organizations: %w", err)
	}

	// Convert to service models
	configs := make([]*OrganizationConfig, len(orgs))
	for i, org := range orgs {
		configs[i] = s.convertDBToConfig(&org)
	}

	return configs, nil
}

// GetAdminStats returns platform statistics for admin dashboard
func (s *OrganizationService) GetAdminStats(ctx context.Context) (map[string]interface{}, error) {
	// Get total organization count
	totalOrgs, err := s.queries.CountOrganizations(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to count organizations: %w", err)
	}

	// Get recent organizations
	recentOrgs, err := s.queries.ListOrganizations(ctx, db.ListOrganizationsParams{
		Limit:  5,
		Offset: 0,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get recent organizations: %w", err)
	}

	// Convert recent orgs to map format
	recentOrgsList := make([]map[string]interface{}, len(recentOrgs))
	for i, org := range recentOrgs {
		status := "active"
		if org.IsActive.Valid && !org.IsActive.Bool {
			status = "inactive"
		}

		plan := "free"
		if org.PlanType.Valid {
			plan = org.PlanType.String
		}

		recentOrgsList[i] = map[string]interface{}{
			"id":     uuid.UUID(org.ID.Bytes).String(),
			"name":   org.Name,
			"plan":   plan,
			"status": status,
		}
	}

	return map[string]interface{}{
		"totalOrganizations":  totalOrgs,
		"activeUsers":         0, // Would need to query users table
		"totalInterviews":     0, // Would need to query interview_sessions table
		"monthlyRevenue":      0, // Would need billing integration
		"activeConnections":   0, // Would need to track WebSocket connections
		"recentOrganizations": recentOrgsList,
	}, nil
}

// Helper functions for pgtype conversions
func stringToPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func uuidToPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func int32ToPgInt4(i int32) pgtype.Int4 {
	return pgtype.Int4{Int32: i, Valid: true}
}

func boolToPgBool(b bool) pgtype.Bool {
	return pgtype.Bool{Bool: b, Valid: true}
}

func pgTextToString(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}

func pgBoolToBool(b pgtype.Bool) bool {
	if b.Valid {
		return b.Bool
	}
	return false
}

func pgInt4ToInt32(i pgtype.Int4) int32 {
	if i.Valid {
		return i.Int32
	}
	return 0
}

func stringPtr(s string) *string {
	return &s
}

func stringPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func intPtr(i int32) *int32 {
	return &i
}

func boolPtr(b bool) *bool {
	return &b
}

func generateOrganizationID() string {
	return uuid.New().String()
}

// convertDBToConfig converts database model to service model
func (s *OrganizationService) convertDBToConfig(org *db.Organization) *OrganizationConfig {
	config := &OrganizationConfig{
		ID:     uuid.UUID(org.ID.Bytes).String(),
		Name:   org.Name,
		Slug:   org.Slug,
		Status: "active",
		Plan:   "free",
	}

	config.Domain = pgTextToString(org.Domain)

	if org.PlanType.Valid {
		config.Plan = org.PlanType.String
	}

	if org.IsActive.Valid && !org.IsActive.Bool {
		config.Status = "inactive"
	}

	// Set default features based on plan
	config.Features = make(map[string]interface{})
	for k, v := range DefaultFeatures {
		config.Features[k] = v
	}

	// Enable additional features based on plan
	if config.Plan == "pro" {
		config.Features["custom_branding"] = true
		config.Features["export_pdf"] = true
		config.Features["api_access"] = true
	} else if config.Plan == "enterprise" {
		for k := range config.Features {
			config.Features[k] = true
		}
	}

	// Set limits
	config.Limits = make(map[string]interface{})
	for k, v := range DefaultLimits {
		config.Limits[k] = v
	}

	if org.MaxMonthlyInterviews.Valid {
		config.Limits["interviews_per_month"] = org.MaxMonthlyInterviews.Int32
	}

	// Create branding config
	config.Branding = &BrandingConfig{
		PlatformName: org.Name,
		BrandColors: map[string]interface{}{
			"primary":   pgTextToString(org.PrimaryColor),
			"secondary": pgTextToString(org.SecondaryColor),
			"success":   "#22c55e",
			"warning":   "#f59e0b",
			"error":     "#ef4444",
		},
		ThemeConfig: map[string]interface{}{
			"darkMode": false,
			"fontSize": "medium",
		},
	}

	// Set default colors if empty
	if config.Branding.BrandColors["primary"] == "" {
		config.Branding.BrandColors["primary"] = "#3b82f6"
	}
	if config.Branding.BrandColors["secondary"] == "" {
		config.Branding.BrandColors["secondary"] = "#64748b"
	}

	if org.BrandName.Valid {
		config.Branding.PlatformName = org.BrandName.String
	}

	if org.LogoUrl.Valid {
		config.Branding.LogoLightURL = org.LogoUrl.String
		config.Branding.LogoDarkURL = org.LogoUrl.String
	}

	if org.CustomCss.Valid {
		config.Branding.CustomCSS = org.CustomCss.String
	}

	return config
}
