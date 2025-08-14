package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type BillingHandler struct {
	billingService *services.BillingService
}

func NewBillingHandler(billingService *services.BillingService) *BillingHandler {
	return &BillingHandler{
		billingService: billingService,
	}
}

// GetSubscriptionPlans returns all available subscription plans
func (bh *BillingHandler) GetSubscriptionPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := bh.billingService.GetSubscriptionPlans(r.Context())
	if err != nil {
		http.Error(w, "Failed to get subscription plans", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"plans": plans,
	})
}

// GetCreditPackages returns all available credit packages
func (bh *BillingHandler) GetCreditPackages(w http.ResponseWriter, r *http.Request) {
	packages, err := bh.billingService.GetCreditPackages(r.Context())
	if err != nil {
		http.Error(w, "Failed to get credit packages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"packages": packages,
	})
}

// GetOrganizationCredits returns the current credit status for the organization
func (bh *BillingHandler) GetOrganizationCredits(w http.ResponseWriter, r *http.Request) {
	// Get organization ID from context (set by middleware)
	orgID, ok := r.Context().Value("organization_id").(uuid.UUID)
	if !ok {
		http.Error(w, "Organization ID not found", http.StatusBadRequest)
		return
	}

	credits, err := bh.billingService.GetOrganizationCredits(r.Context(), orgID)
	if err != nil {
		http.Error(w, "Failed to get organization credits", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(credits)
}

// GetCreditTransactions returns credit transaction history
func (bh *BillingHandler) GetCreditTransactions(w http.ResponseWriter, r *http.Request) {
	// Get organization ID from context
	orgID, ok := r.Context().Value("organization_id").(uuid.UUID)
	if !ok {
		http.Error(w, "Organization ID not found", http.StatusBadRequest)
		return
	}

	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	offset := 0 // default
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := bh.billingService.GetCreditTransactions(r.Context(), orgID, limit, offset)
	if err != nil {
		http.Error(w, "Failed to get credit transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"transactions": transactions,
		"limit":        limit,
		"offset":       offset,
	})
}

// RegisterRoutes registers billing-related routes
func (bh *BillingHandler) RegisterRoutes(router *mux.Router) {
	// Public routes (no auth required)
	router.HandleFunc("/api/billing/plans", bh.GetSubscriptionPlans).Methods("GET")
	router.HandleFunc("/api/billing/credit-packages", bh.GetCreditPackages).Methods("GET")

	// Protected routes (require authentication)
	router.HandleFunc("/api/billing/credits", bh.GetOrganizationCredits).Methods("GET")
	router.HandleFunc("/api/billing/transactions", bh.GetCreditTransactions).Methods("GET")
}
