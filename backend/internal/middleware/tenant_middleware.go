package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/theeufj/yourvideoagent/internal/services"
)

const (
	TenantKey        contextKey = "tenant"
	UserIDContextKey contextKey = "user_id"
	OrgIDContextKey  contextKey = "organization_id"
)

type TenantInfo struct {
	OrganizationID  string
	Organization    *services.OrganizationConfig
	IsCustomDomain  bool
	IsAuthenticated bool
	UserClaims      *services.UserClaims // Add user claims to tenant info
}

// TenantMiddleware extracts tenant information from domain or authenticated user
func TenantMiddleware(orgService *services.OrganizationService, authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("🏢 TenantMiddleware: Processing %s %s", r.Method, r.URL.Path)

			// Check for Authorization header
			authHeader := r.Header.Get("Authorization")
			log.Printf("🔑 TenantMiddleware: Authorization header present: %t", authHeader != "")

			// First try to get tenant from authenticated user
			tenant, err := extractTenantFromAuth(r, orgService, authService)
			if err == nil && tenant != nil {
				log.Printf("✅ TenantMiddleware: Found tenant from authenticated user: %s (ID: %s)", tenant.Organization.Name, tenant.OrganizationID)
			} else {
				log.Printf("⚠️ TenantMiddleware: Auth extraction failed: %v", err)
				// Fallback to domain-based detection
				tenant, err = extractTenantInfo(r, orgService)
				if err != nil {
					log.Printf("❌ TenantMiddleware: Failed to extract tenant info: %v", err)
					// For invalid tenant, use cvseeyou organization as default
					defaultOrg, defaultErr := orgService.GetOrganizationBySlug(r.Context(), "cvseeyou")
					if defaultErr != nil {
						log.Printf("❌ TenantMiddleware: Failed to get cvseeyou organization: %v", defaultErr)
						http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
						return
					}
					tenant = &TenantInfo{
						OrganizationID:  defaultOrg.ID,
						Organization:    defaultOrg,
						IsCustomDomain:  false,
						IsAuthenticated: false,
					}
					log.Printf("✅ TenantMiddleware: Using cvseeyou organization: %s", defaultOrg.Name)
				} else {
					log.Printf("✅ TenantMiddleware: Found tenant organization from domain: %s", tenant.Organization.Name)
				}
			}

			// Add tenant info to request context
			ctx := context.WithValue(r.Context(), TenantKey, tenant)

			// Also set organization_id for handlers that expect it
			orgUUID, parseErr := uuid.Parse(tenant.OrganizationID)
			if parseErr != nil {
				log.Printf("❌ TenantMiddleware: Failed to parse organization ID as UUID: %v", parseErr)
				http.Error(w, "Invalid organization ID", http.StatusInternalServerError)
				return
			}
			ctx = context.WithValue(ctx, OrgIDContextKey, orgUUID)

			// If we have user claims from authentication, also set user_id
			if tenant.UserClaims != nil {
				userUUID, userParseErr := uuid.Parse(tenant.UserClaims.UserID)
				if userParseErr != nil {
					log.Printf("❌ TenantMiddleware: Failed to parse user ID as UUID: %v", userParseErr)
					http.Error(w, "Invalid user ID", http.StatusInternalServerError)
					return
				}
				ctx = context.WithValue(ctx, UserIDContextKey, userUUID)
				log.Printf("✅ TenantMiddleware: Set user ID in context: %s", userUUID)
			}

			log.Printf("🔄 TenantMiddleware: Calling next handler for %s %s", r.Method, r.URL.Path)
			next.ServeHTTP(w, r.WithContext(ctx))
			log.Printf("✅ TenantMiddleware: Completed %s %s", r.Method, r.URL.Path)
		})
	}
}

func extractTenantFromAuth(r *http.Request, orgService *services.OrganizationService, authService *services.AuthService) (*TenantInfo, error) {
	// Extract JWT token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, fmt.Errorf("no authorization header")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		return nil, fmt.Errorf("invalid authorization header format")
	}

	log.Printf("🔐 TenantMiddleware: Validating JWT token (length: %d)", len(tokenString))

	// Validate token and extract claims
	claims, err := authService.ValidateToken(tokenString)
	if err != nil {
		log.Printf("❌ TenantMiddleware: Token validation failed: %v", err)
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	log.Printf("✅ TenantMiddleware: Token valid, Organization ID: %s", claims.OrganizationID)

	// Get organization by ID from claims
	org, err := orgService.GetOrganizationConfig(r.Context(), claims.OrganizationID)
	if err != nil {
		log.Printf("❌ TenantMiddleware: Failed to get organization %s: %v", claims.OrganizationID, err)
		return nil, fmt.Errorf("organization not found: %w", err)
	}

	log.Printf("✅ TenantMiddleware: Found organization from token: %s", org.Name)

	return &TenantInfo{
		OrganizationID:  claims.OrganizationID,
		Organization:    org,
		IsCustomDomain:  false,
		IsAuthenticated: true,
		UserClaims:      claims, // Include user claims
	}, nil
}

func extractTenantInfo(r *http.Request, orgService *services.OrganizationService) (*TenantInfo, error) {
	host := r.Host

	// Remove port if present
	if idx := strings.Index(host, ":"); idx != -1 {
		host = host[:idx]
	}

	// Skip tenant detection for localhost
	if host == "localhost" || host == "127.0.0.1" {
		defaultOrg, err := orgService.GetOrganizationBySlug(r.Context(), "cvseeyou")
		if err != nil {
			return nil, err
		}
		return &TenantInfo{
			OrganizationID:  defaultOrg.ID,
			Organization:    defaultOrg,
			IsCustomDomain:  false,
			IsAuthenticated: false,
		}, nil
	}

	// Try custom domain first
	if !strings.Contains(host, "yourvideoagent.com") {
		if org, err := orgService.GetOrganizationByDomain(r.Context(), host); err == nil {
			return &TenantInfo{
				OrganizationID:  org.ID,
				Organization:    org,
				IsCustomDomain:  true,
				IsAuthenticated: false,
			}, nil
		}
	}

	// Check for subdomain pattern: {slug}.yourvideoagent.com
	if strings.HasSuffix(host, ".yourvideoagent.com") {
		slug := strings.TrimSuffix(host, ".yourvideoagent.com")
		if slug != "" && slug != "www" && slug != "api" {
			if org, err := orgService.GetOrganizationBySlug(r.Context(), slug); err == nil {
				return &TenantInfo{
					OrganizationID:  org.ID,
					Organization:    org,
					IsCustomDomain:  false,
					IsAuthenticated: false,
				}, nil
			}
		}
	}

	// For main domain, use cvseeyou organization as default
	defaultOrg, err := orgService.GetOrganizationBySlug(r.Context(), "cvseeyou")
	if err != nil {
		return nil, err
	}

	return &TenantInfo{
		OrganizationID:  defaultOrg.ID,
		Organization:    defaultOrg,
		IsCustomDomain:  false,
		IsAuthenticated: false,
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
