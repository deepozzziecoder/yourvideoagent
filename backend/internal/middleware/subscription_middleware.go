package middleware

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionMiddleware struct {
	db *pgxpool.Pool
}

func NewSubscriptionMiddleware(db *pgxpool.Pool) *SubscriptionMiddleware {
	return &SubscriptionMiddleware{
		db: db,
	}
}

type OrganizationSubscription struct {
	ID                   uuid.UUID `json:"id"`
	PlanType             string    `json:"plan_type"`
	SubscriptionStatus   string    `json:"subscription_status"`
	MaxBotConfigurations int       `json:"max_bot_configurations"`
	StripeCustomerID     *string   `json:"stripe_customer_id"`
	StripeSubscriptionID *string   `json:"stripe_subscription_id"`
	IsActive             bool      `json:"is_active"`
}

// RequireActiveSubscription middleware ensures user has an active subscription
func (sm *SubscriptionMiddleware) RequireActiveSubscription(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("🔒 SubscriptionMiddleware: Checking subscription for %s %s", r.Method, r.URL.Path)

		userID := r.Context().Value("user_id")
		if userID == nil {
			log.Printf("❌ SubscriptionMiddleware: No user_id in context")
			http.Error(w, "User not authenticated", http.StatusUnauthorized)
			return
		}

		log.Printf("✅ SubscriptionMiddleware: Found user_id: %v", userID)

		// Get organization subscription status
		var org OrganizationSubscription
		err := sm.db.QueryRow(r.Context(), `
			SELECT o.id, o.plan_type, o.subscription_status, o.max_bot_configurations,
			       o.stripe_customer_id, o.stripe_subscription_id, o.is_active
			FROM organizations o
			JOIN users u ON u.organization_id = o.id
			WHERE u.id = $1
		`, userID).Scan(
			&org.ID,
			&org.PlanType,
			&org.SubscriptionStatus,
			&org.MaxBotConfigurations,
			&org.StripeCustomerID,
			&org.StripeSubscriptionID,
			&org.IsActive,
		)

		if err != nil {
			http.Error(w, "Failed to check subscription status", http.StatusInternalServerError)
			return
		}

		// Check if organization is active and has valid subscription
		if !org.IsActive {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusPaymentRequired)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": "Organization is not active",
				"code":  "ORGANIZATION_INACTIVE",
			})
			return
		}

		// Check subscription status
		if org.SubscriptionStatus != "active" && org.PlanType != "super_admin" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusPaymentRequired)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":       "Active subscription required",
				"code":        "SUBSCRIPTION_REQUIRED",
				"plan_type":   org.PlanType,
				"status":      org.SubscriptionStatus,
				"redirect_to": "/pricing",
			})
			return
		}

		// Add organization info to context for downstream handlers
		ctx := context.WithValue(r.Context(), "organization", org)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequirePlan middleware ensures user has a specific plan or higher
func (sm *SubscriptionMiddleware) RequirePlan(requiredPlan string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			org := r.Context().Value("organization")
			if org == nil {
				http.Error(w, "Organization context not found", http.StatusInternalServerError)
				return
			}

			orgSub := org.(OrganizationSubscription)

			// Plan hierarchy: starter < professional < enterprise
			planHierarchy := map[string]int{
				"starter":      1,
				"professional": 2,
				"enterprise":   3,
				"super_admin":  999, // Super admin has access to everything
			}

			currentPlanLevel := planHierarchy[orgSub.PlanType]
			requiredPlanLevel := planHierarchy[requiredPlan]

			if currentPlanLevel < requiredPlanLevel {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusPaymentRequired)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error":         "Higher plan required",
					"code":          "PLAN_UPGRADE_REQUIRED",
					"current_plan":  orgSub.PlanType,
					"required_plan": requiredPlan,
					"redirect_to":   "/pricing",
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// CheckBotLimit middleware ensures bot creation doesn't exceed plan limits
func (sm *SubscriptionMiddleware) CheckBotLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		org := r.Context().Value("organization")
		if org == nil {
			http.Error(w, "Organization context not found", http.StatusInternalServerError)
			return
		}

		orgSub := org.(OrganizationSubscription)

		// Skip limit check for unlimited plans
		if orgSub.MaxBotConfigurations == -1 || orgSub.PlanType == "super_admin" {
			next.ServeHTTP(w, r)
			return
		}

		// Count current bot configurations
		var currentBotCount int
		err := sm.db.QueryRow(r.Context(), `
			SELECT COUNT(*) FROM bot_configurations 
			WHERE organization_id = $1
		`, orgSub.ID).Scan(&currentBotCount)

		if err != nil {
			http.Error(w, "Failed to check bot count", http.StatusInternalServerError)
			return
		}

		// Check if adding another bot would exceed limit (for POST requests)
		if r.Method == "POST" && currentBotCount >= orgSub.MaxBotConfigurations {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusPaymentRequired)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":        "Bot limit exceeded",
				"code":         "BOT_LIMIT_EXCEEDED",
				"current_bots": currentBotCount,
				"max_bots":     orgSub.MaxBotConfigurations,
				"plan_type":    orgSub.PlanType,
				"redirect_to":  "/pricing",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
