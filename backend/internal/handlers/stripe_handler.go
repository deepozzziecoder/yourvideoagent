package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/customer"
	"github.com/stripe/stripe-go/v76/invoice"
	"github.com/stripe/stripe-go/v76/paymentmethod"
	sub "github.com/stripe/stripe-go/v76/subscription"
	"github.com/stripe/stripe-go/v76/webhook"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type StripeHandler struct {
	stripeWebhookSecret string
	emailService        *services.EmailService
	billingService      *services.BillingService
}

func NewStripeHandler(webhookSecret string, emailService *services.EmailService, billingService *services.BillingService) *StripeHandler {
	return &StripeHandler{
		stripeWebhookSecret: webhookSecret,
		emailService:        emailService,
		billingService:      billingService,
	}
}

// Subscription plans
type SubscriptionPlan struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Price         int64    `json:"price"`
	Interval      string   `json:"interval"`
	Features      []string `json:"features"`
	StripePriceID string   `json:"stripePriceId"`
}

// GetPlans returns available subscription plans
func (sh *StripeHandler) GetPlans(w http.ResponseWriter, r *http.Request) {
	plans := []SubscriptionPlan{
		{
			ID:            "starter",
			Name:          "Starter",
			Price:         2900, // $29.00
			Interval:      "month",
			StripePriceID: "price_starter_monthly", // Replace with actual Stripe price ID
			Features: []string{
				"Up to 50 sessions per month",
				"Basic AI analysis",
				"Email support",
				"Standard integrations",
			},
		},
		{
			ID:            "professional",
			Name:          "Professional",
			Price:         9900, // $99.00
			Interval:      "month",
			StripePriceID: "price_professional_monthly", // Replace with actual Stripe price ID
			Features: []string{
				"Up to 500 sessions per month",
				"Advanced AI analysis",
				"Priority support",
				"Custom integrations",
				"Team management",
				"Advanced reporting",
			},
		},
		{
			ID:            "enterprise",
			Name:          "Enterprise",
			Price:         29900, // $299.00
			Interval:      "month",
			StripePriceID: "price_enterprise_monthly", // Replace with actual Stripe price ID
			Features: []string{
				"Unlimited sessions",
				"Enterprise AI features",
				"24/7 phone support",
				"Custom integrations",
				"White-label solution",
				"Advanced analytics",
				"SLA guarantee",
				"Dedicated success manager",
			},
		},
		// Annual plans with 20% discount
		{
			ID:            "starter-annual",
			Name:          "Starter",
			Price:         27840, // $278.40 (20% off annual)
			Interval:      "year",
			StripePriceID: "price_starter_annual", // Replace with actual Stripe price ID
			Features: []string{
				"Up to 50 sessions per month",
				"Basic AI analysis",
				"Email support",
				"Standard integrations",
			},
		},
		{
			ID:            "professional-annual",
			Name:          "Professional",
			Price:         95040, // $950.40 (20% off annual)
			Interval:      "year",
			StripePriceID: "price_professional_annual", // Replace with actual Stripe price ID
			Features: []string{
				"Up to 500 sessions per month",
				"Advanced AI analysis",
				"Priority support",
				"Custom integrations",
				"Team management",
				"Advanced reporting",
			},
		},
		{
			ID:            "enterprise-annual",
			Name:          "Enterprise",
			Price:         287040, // $2,870.40 (20% off annual)
			Interval:      "year",
			StripePriceID: "price_enterprise_annual", // Replace with actual Stripe price ID
			Features: []string{
				"Unlimited sessions",
				"Enterprise AI features",
				"24/7 phone support",
				"Custom integrations",
				"White-label solution",
				"Advanced analytics",
				"SLA guarantee",
				"Dedicated success manager",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plans)
}

// CreateCheckoutSessionRequest represents the request to create a checkout session
type CreateCheckoutSessionRequest struct {
	PriceID    string `json:"priceId"`
	SuccessURL string `json:"successUrl"`
	CancelURL  string `json:"cancelUrl"`
}

// CreateCheckoutSession creates a Stripe checkout session
func (sh *StripeHandler) CreateCheckoutSession(w http.ResponseWriter, r *http.Request) {
	var req CreateCheckoutSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user info from context (assuming middleware sets this)
	userID := r.Context().Value("user_id").(string)
	userEmail := r.Context().Value("user_email").(string)

	// Create or retrieve customer
	customerParams := &stripe.CustomerParams{
		Email: stripe.String(userEmail),
		Metadata: map[string]string{
			"user_id": userID,
		},
	}

	cust, err := customer.New(customerParams)
	if err != nil {
		log.Printf("Failed to create customer: %v", err)
		http.Error(w, "Failed to create customer", http.StatusInternalServerError)
		return
	}

	// Create checkout session
	params := &stripe.CheckoutSessionParams{
		Customer: stripe.String(cust.ID),
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
		}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(req.PriceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(req.SuccessURL + "?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String(req.CancelURL),
		Metadata: map[string]string{
			"user_id": userID,
		},
	}

	s, err := session.New(params)
	if err != nil {
		log.Printf("Failed to create checkout session: %v", err)
		http.Error(w, "Failed to create checkout session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"url": s.URL,
	})
}

// GetCurrentSubscription returns the user's current subscription
func (sh *StripeHandler) GetCurrentSubscription(w http.ResponseWriter, r *http.Request) {
	// Find customer by user ID
	customerParams := &stripe.CustomerListParams{
		Email: stripe.String(r.Context().Value("user_email").(string)),
	}

	customers := customer.List(customerParams)
	if !customers.Next() {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nil)
		return
	}

	cust := customers.Customer()

	// Get active subscriptions
	subscriptionParams := &stripe.SubscriptionListParams{
		Customer: stripe.String(cust.ID),
		Status:   stripe.String("active"),
	}

	subscriptions := sub.List(subscriptionParams)
	if !subscriptions.Next() {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nil)
		return
	}

	subscription := subscriptions.Subscription()

	response := map[string]interface{}{
		"id":                 subscription.ID,
		"status":             subscription.Status,
		"priceId":            subscription.Items.Data[0].Plan.ID,
		"currentPeriodStart": subscription.CurrentPeriodStart,
		"currentPeriodEnd":   subscription.CurrentPeriodEnd,
		"cancelAtPeriodEnd":  subscription.CancelAtPeriodEnd,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdateSubscriptionRequest represents the request to update a subscription
type UpdateSubscriptionRequest struct {
	PriceID string `json:"priceId"`
}

// UpdateSubscription updates the user's subscription
func (sh *StripeHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	subscriptionID := vars["subscriptionId"]

	var req UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get current subscription
	subscription, err := sub.Get(subscriptionID, nil)
	if err != nil {
		log.Printf("Failed to get subscription: %v", err)
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}

	// Update subscription
	params := &stripe.SubscriptionParams{
		Items: []*stripe.SubscriptionItemsParams{
			{
				ID:    stripe.String(subscription.Items.Data[0].ID),
				Price: stripe.String(req.PriceID),
			},
		},
		ProrationBehavior: stripe.String("always_invoice"),
	}

	updatedSub, err := sub.Update(subscriptionID, params)
	if err != nil {
		log.Printf("Failed to update subscription: %v", err)
		http.Error(w, "Failed to update subscription", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"id":                 updatedSub.ID,
		"status":             updatedSub.Status,
		"priceId":            updatedSub.Items.Data[0].Price.ID,
		"currentPeriodStart": updatedSub.CurrentPeriodStart,
		"currentPeriodEnd":   updatedSub.CurrentPeriodEnd,
		"cancelAtPeriodEnd":  updatedSub.CancelAtPeriodEnd,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CancelSubscription cancels the user's subscription
func (sh *StripeHandler) CancelSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	subscriptionID := vars["subscriptionId"]

	params := &stripe.SubscriptionParams{
		CancelAtPeriodEnd: stripe.Bool(true),
	}

	updatedSub, err := sub.Update(subscriptionID, params)
	if err != nil {
		log.Printf("Failed to cancel subscription: %v", err)
		http.Error(w, "Failed to cancel subscription", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"id":                updatedSub.ID,
		"status":            updatedSub.Status,
		"cancelAtPeriodEnd": updatedSub.CancelAtPeriodEnd,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetBillingHistory returns the user's billing history
func (sh *StripeHandler) GetBillingHistory(w http.ResponseWriter, r *http.Request) {
	userEmail := r.Context().Value("user_email").(string)

	// Find customer
	customerParams := &stripe.CustomerListParams{
		Email: stripe.String(userEmail),
	}

	customers := customer.List(customerParams)
	if !customers.Next() {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]interface{}{})
		return
	}

	cust := customers.Customer()

	// Get invoices
	invoiceParams := &stripe.InvoiceListParams{
		Customer: stripe.String(cust.ID),
	}
	invoiceParams.Limit = stripe.Int64(20) // Limit to last 20 invoices

	invoices := invoice.List(invoiceParams)

	var billingHistory []map[string]interface{}
	for invoices.Next() {
		inv := invoices.Invoice()
		billingHistory = append(billingHistory, map[string]interface{}{
			"id":          inv.ID,
			"amount_paid": inv.AmountPaid,
			"currency":    inv.Currency,
			"status":      inv.Status,
			"created":     inv.Created,
			"invoice_pdf": inv.InvoicePDF,
			"description": inv.Description,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(billingHistory)
}

// GetPaymentMethods returns the user's payment methods
func (sh *StripeHandler) GetPaymentMethods(w http.ResponseWriter, r *http.Request) {
	userEmail := r.Context().Value("user_email").(string)

	// Find customer
	customerParams := &stripe.CustomerListParams{
		Email: stripe.String(userEmail),
	}

	customers := customer.List(customerParams)
	if !customers.Next() {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]interface{}{})
		return
	}

	cust := customers.Customer()

	// Get payment methods
	paymentMethodParams := &stripe.PaymentMethodListParams{
		Customer: stripe.String(cust.ID),
		Type:     stripe.String("card"),
	}

	paymentMethods := paymentmethod.List(paymentMethodParams)

	var methods []map[string]interface{}
	for paymentMethods.Next() {
		pm := paymentMethods.PaymentMethod()
		methods = append(methods, map[string]interface{}{
			"id":         pm.ID,
			"is_default": cust.InvoiceSettings.DefaultPaymentMethod != nil && cust.InvoiceSettings.DefaultPaymentMethod.ID == pm.ID,
			"card": map[string]interface{}{
				"brand":     pm.Card.Brand,
				"last4":     pm.Card.Last4,
				"exp_month": pm.Card.ExpMonth,
				"exp_year":  pm.Card.ExpYear,
			},
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(methods)
}

// GetCustomerPortalURL returns a URL to the Stripe customer portal
func (sh *StripeHandler) GetCustomerPortalURL(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement customer portal - requires additional Stripe package
	http.Error(w, "Customer portal not implemented yet", http.StatusNotImplemented)
} // HandleWebhook handles Stripe webhooks
func (sh *StripeHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	const MaxBodyBytes = int64(65536)
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading request body: %v", err)
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	event, err := webhook.ConstructEvent(payload, r.Header.Get("Stripe-Signature"), sh.stripeWebhookSecret)
	if err != nil {
		log.Printf("Error verifying webhook signature: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Handle the event
	switch event.Type {
	case "customer.subscription.created":
		log.Println("Subscription created")
		sh.handleSubscriptionCreated(event)

	case "customer.subscription.updated":
		log.Println("Subscription updated")
		sh.handleSubscriptionUpdated(event)

	case "customer.subscription.deleted":
		log.Println("Subscription deleted")
		sh.handleSubscriptionDeleted(event)

	case "invoice.payment_succeeded":
		log.Println("Payment succeeded")
		sh.handlePaymentSucceeded(event)

	case "invoice.payment_failed":
		log.Println("Payment failed")
		sh.handlePaymentFailed(event)

	default:
		log.Printf("Unhandled event type: %s", event.Type)
	}

	w.WriteHeader(http.StatusOK)
}

func (sh *StripeHandler) handleSubscriptionCreated(event stripe.Event) {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		log.Printf("Error parsing subscription created event: %v", err)
		return
	}

	// Get customer info
	customer, err := customer.Get(subscription.Customer.ID, nil)
	if err != nil {
		log.Printf("Error getting customer: %v", err)
		return
	}

	// Extract plan info
	planName := "Unknown Plan"
	amount := "$0.00"
	if len(subscription.Items.Data) > 0 {
		item := subscription.Items.Data[0]
		if item.Price != nil {
			planName = item.Price.Nickname
			if planName == "" {
				planName = item.Price.ID
			}
			amount = formatAmount(item.Price.UnitAmount, string(item.Price.Currency))
		}
	}

	// Send admin notification
	if sh.emailService != nil {
		ctx := context.Background()
		adminEmail := "admin@yourvideoagent.com" // TODO: Make configurable
		err = sh.emailService.SendAdminNewSubscription(
			ctx,
			adminEmail,
			customer.Name,
			customer.Email,
			planName,
			amount,
		)
		if err != nil {
			log.Printf("Failed to send admin subscription notification: %v", err)
		}
	}
}

func (sh *StripeHandler) handlePaymentSucceeded(event stripe.Event) {
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		log.Printf("Error parsing payment succeeded event: %v", err)
		return
	}

	// Get customer info
	customer, err := customer.Get(invoice.Customer.ID, nil)
	if err != nil {
		log.Printf("Error getting customer: %v", err)
		return
	}

	// Extract payment info
	planName := "Subscription"
	credits := "N/A"

	if invoice.Subscription != nil {
		subscription, err := sub.Get(invoice.Subscription.ID, nil)
		if err == nil && len(subscription.Items.Data) > 0 {
			item := subscription.Items.Data[0]
			if item.Price != nil {
				planName = item.Price.Nickname
				if planName == "" {
					planName = item.Price.ID
				}

				// Calculate credits based on plan (this should match your billing logic)
				switch planName {
				case "starter", "Starter":
					credits = "50"
				case "professional", "Professional":
					credits = "500"
				case "enterprise", "Enterprise":
					credits = "Unlimited"
				}
			}
		}
	}

	amount := formatAmount(invoice.AmountPaid, string(invoice.Currency))

	// Send payment receipt
	if sh.emailService != nil {
		ctx := context.Background()
		// Extract user ID from customer metadata if available
		userID := "00000000-0000-0000-0000-000000000000" // Default
		if customer.Metadata != nil && customer.Metadata["user_id"] != "" {
			userID = customer.Metadata["user_id"]
		}

		err = sh.emailService.SendPaymentReceipt(
			ctx,
			uuid.MustParse(userID),
			uuid.MustParse("00000000-0000-0000-0000-000000000001"), // Default org
			customer.Email,
			customer.Name,
			planName,
			amount,
			credits,
			invoice.Number,
		)
		if err != nil {
			log.Printf("Failed to send payment receipt: %v", err)
		}
	}
}

func (sh *StripeHandler) handleSubscriptionUpdated(event stripe.Event) {
	log.Println("Subscription updated - no email action needed")
}

func (sh *StripeHandler) handleSubscriptionDeleted(event stripe.Event) {
	log.Println("Subscription deleted - no email action needed")
}

func (sh *StripeHandler) handlePaymentFailed(event stripe.Event) {
	log.Println("Payment failed - TODO: implement failure notification email")
}

func formatAmount(amount int64, currency string) string {
	// Convert cents to dollars and format
	dollars := float64(amount) / 100
	return fmt.Sprintf("$%.2f", dollars)
}
