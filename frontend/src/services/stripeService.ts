// Stripe service for handling subscription management

export interface SubscriptionPlan {
  id: string;
  name: string;
  price: number;
  currency?: string;
  interval: 'month' | 'year';
  features: string[];
  stripePriceId: string;
}

export interface Subscription {
  id: string;
  status: string;
  priceId: string;
  currentPeriodStart: string;
  currentPeriodEnd: string;
  cancelAtPeriodEnd: boolean;
}

export interface PaymentMethod {
  id: string;
  type: string;
  card?: {
    brand: string;
    last4: string;
    exp_month: number;
    exp_year: number;
  };
  is_default: boolean;
}

export interface Invoice {
  id: string;
  amount_paid: number;
  currency: string;
  status: string;
  created: string;
  invoice_pdf?: string;
  description?: string;
}

class StripeService {
  constructor() {
    // Stripe initialization handled by stripePromise
  }

  private getAuthHeaders(): Record<string, string> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json'
    };

    try {
      const authTokens = localStorage.getItem('auth_tokens');
      if (authTokens && authTokens !== 'null' && authTokens !== 'undefined') {
        const tokens = JSON.parse(authTokens);
        if (tokens.accessToken) {
          headers['Authorization'] = `Bearer ${tokens.accessToken}`;
        }
      }
    } catch (error) {
      console.error('Error parsing auth tokens:', error);
    }
    
    return headers;
  }

  /**
   * Get subscription plans
   */
  async getPlans(): Promise<SubscriptionPlan[]> {
    try {
      const response = await fetch('/api/stripe/plans');
      const plans = await response.json();
      return plans;
    } catch (error) {
      console.error('Failed to get plans:', error);
      throw error;
    }
  }

  /**
   * Create a checkout session for subscription
   */
  async createCheckoutSession(priceId: string, successUrl: string, cancelUrl: string): Promise<string> {
    try {
      const response = await fetch('/api/stripe/checkout-session', {
        method: 'POST',
        headers: this.getAuthHeaders(),
        body: JSON.stringify({
          priceId: priceId,
          successUrl: successUrl,
          cancelUrl: cancelUrl,
        }),
      });
      
      const data = await response.json();
      return data.url;
    } catch (error) {
      console.error('Failed to create checkout session:', error);
      throw error;
    }
  }

  /**
   * Get current subscription
   */
  async getCurrentSubscription(): Promise<Subscription | null> {
    try {
      const response = await fetch('/api/stripe/subscription', {
        method: 'GET',
        headers: this.getAuthHeaders(),
      });
      
      if (response.status === 404) {
        return null;
      }
      
      const subscription = await response.json();
      return subscription;
    } catch (error) {
      console.error('Failed to get current subscription:', error);
      throw error;
    }
  }

  /**
   * Update subscription
   */
  async updateSubscription(subscriptionId: string, newPriceId: string): Promise<Subscription> {
    try {
      const response = await fetch(`/api/stripe/subscription/${subscriptionId}`, {
        method: 'PUT',
        headers: this.getAuthHeaders(),
        body: JSON.stringify({
          priceId: newPriceId,
        }),
      });
      
      const subscription = await response.json();
      return subscription;
    } catch (error) {
      console.error('Failed to update subscription:', error);
      throw error;
    }
  }

  /**
   * Cancel subscription
   */
  async cancelSubscription(subscriptionId: string): Promise<Subscription> {
    try {
      const response = await fetch(`/api/stripe/subscription/${subscriptionId}/cancel`, {
        method: 'POST',
        headers: this.getAuthHeaders(),
      });
      
      const subscription = await response.json();
      return subscription;
    } catch (error) {
      console.error('Failed to cancel subscription:', error);
      throw error;
    }
  }

  /**
   * Get billing history
   */
  async getBillingHistory(): Promise<Invoice[]> {
    try {
      const response = await fetch('/api/stripe/billing-history', {
        headers: this.getAuthHeaders(),
      });
      
      const invoices = await response.json();
      return invoices;
    } catch (error) {
      console.error('Failed to get billing history:', error);
      throw error;
    }
  }

  /**
   * Get payment methods
   */
  async getPaymentMethods(): Promise<PaymentMethod[]> {
    try {
      const response = await fetch('/api/stripe/payment-methods', {
        headers: this.getAuthHeaders(),
      });
      
      const methods = await response.json();
      return methods;
    } catch (error) {
      console.error('Failed to get payment methods:', error);
      throw error;
    }
  }

  /**
   * Remove payment method
   */
  async removePaymentMethod(paymentMethodId: string): Promise<void> {
    try {
      await fetch(`/api/stripe/payment-methods/${paymentMethodId}`, {
        method: 'DELETE',
        headers: this.getAuthHeaders(),
      });
    } catch (error) {
      console.error('Failed to remove payment method:', error);
      throw error;
    }
  }

  /**
   * Get customer portal URL
   */
  async getCustomerPortalUrl(): Promise<string> {
    try {
      const response = await fetch('/api/stripe/customer-portal', {
        method: 'POST',
        headers: this.getAuthHeaders(),
      });
      
      const data = await response.json();
      return data.url;
    } catch (error) {
      console.error('Failed to get customer portal URL:', error);
      throw error;
    }
  }

  /**
   * Format currency
   */
  formatCurrency(amount: number, currency: string = 'USD'): string {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: currency,
    }).format(amount / 100); // Stripe amounts are in cents
  }
}

const stripeService = new StripeService();

// React hook for using Stripe service
export function useStripe() {
  return stripeService;
}

export default stripeService;
