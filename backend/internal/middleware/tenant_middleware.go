package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/theeufj/yourvideoagent/internal/services"
)

type TenantContextKey string

const TenantKey TenantContextKey = "tenant"

type TenantInfo struct {
	OrganizationID string
	Organization   *services.OrganizationConfig
	IsCustomDomain bool
}

// TenantMiddleware extracts tenant information from domain or subdomain
func TenantMiddleware(orgService *services.OrganizationService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant, err := extractTenantInfo(r, orgService)
			if err != nil {
				// For invalid tenant, use default organization
				defaultOrg, defaultErr := orgService.GetOrganizationBySlug(r.Context(), "yourvideoagent")
				if defaultErr != nil {
					http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
					return
				}
				tenant = &TenantInfo{
					OrganizationID: defaultOrg.ID,
					Organization:   defaultOrg,
					IsCustomDomain: false,
				}
			}

			// Add tenant info to request context
			ctx := context.WithValue(r.Context(), TenantKey, tenant)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractTenantInfo(r *http.Request, orgService *services.OrganizationService) (*TenantInfo, error) {
	host := r.Host

	// Remove port if present
	if idx := strings.Index(host, ":"); idx != -1 {
		host = host[:idx]
	}

	// Skip tenant detection for localhost
	if host == "localhost" || host == "127.0.0.1" {
		defaultOrg, err := orgService.GetOrganizationBySlug(r.Context(), "yourvideoagent")
		if err != nil {
			return nil, err
		}
		return &TenantInfo{
			OrganizationID: defaultOrg.ID,
			Organization:   defaultOrg,
			IsCustomDomain: false,
		}, nil
	}

	// Try custom domain first
	if !strings.Contains(host, "yourvideoagent.com") {
		if org, err := orgService.GetOrganizationByDomain(r.Context(), host); err == nil {
			return &TenantInfo{
				OrganizationID: org.ID,
				Organization:   org,
				IsCustomDomain: true,
			}, nil
		}
	}

	// Check for subdomain pattern: {slug}.yourvideoagent.com
	if strings.HasSuffix(host, ".yourvideoagent.com") {
		slug := strings.TrimSuffix(host, ".yourvideoagent.com")
		if slug != "" && slug != "www" && slug != "api" {
			if org, err := orgService.GetOrganizationBySlug(r.Context(), slug); err == nil {
				return &TenantInfo{
					OrganizationID: org.ID,
					Organization:   org,
					IsCustomDomain: false,
				}, nil
			}
		}
	}

	// For main domain, use default organization
	defaultOrg, err := orgService.GetOrganizationBySlug(r.Context(), "yourvideoagent")
	if err != nil {
		return nil, err
	}

	return &TenantInfo{
		OrganizationID: defaultOrg.ID,
		Organization:   defaultOrg,
		IsCustomDomain: false,
	}, nil
}

// GetTenantFromContext retrieves tenant info from request context
func GetTenantFromContext(ctx context.Context) (*TenantInfo, bool) {
	tenant, ok := ctx.Value(TenantKey).(*TenantInfo)
	return tenant, ok
}

// RequireTenant middleware ensures tenant context exists
func RequireTenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := GetTenantFromContext(r.Context()); !ok {
			http.Error(w, "Tenant context required", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r)
	})
}
