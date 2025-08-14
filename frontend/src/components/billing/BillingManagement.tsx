import React, { useState, useEffect } from 'react';
import { useStripe, type SubscriptionPlan, type Subscription } from '../../services/stripeService';

export const BillingManagement: React.FC = () => {
  const [currentSubscription, setCurrentSubscription] = useState<Subscription | null>(null);
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [billingHistory, setBillingHistory] = useState<any[]>([]);
  const [paymentMethods, setPaymentMethods] = useState<any[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isUpdating, setIsUpdating] = useState(false);
  
  const stripeService = useStripe();

  useEffect(() => {
    loadBillingData();
  }, []);

  const loadBillingData = async () => {
    try {
      setIsLoading(true);
      const [subscription, plansData, history, methods] = await Promise.all([
        stripeService.getCurrentSubscription(),
        stripeService.getPlans(),
        stripeService.getBillingHistory(),
        stripeService.getPaymentMethods()
      ]);

      setCurrentSubscription(subscription);
      setPlans(plansData);
      setBillingHistory(history);
      setPaymentMethods(methods);
    } catch (error) {
      console.error('Failed to load billing data:', error);
    } finally {
      setIsLoading(false);
    }
  };

  const handlePlanChange = async (newPriceId: string) => {
    if (!currentSubscription) return;

    try {
      setIsUpdating(true);
      const updatedSubscription = await stripeService.updateSubscription(
        currentSubscription.id,
        newPriceId
      );
      setCurrentSubscription(updatedSubscription);
    } catch (error) {
      console.error('Failed to update subscription:', error);
      alert('Failed to update subscription. Please try again.');
    } finally {
      setIsUpdating(false);
    }
  };

  const handleCancelSubscription = async () => {
    if (!currentSubscription) return;

    const confirmed = window.confirm(
      'Are you sure you want to cancel your subscription? You will lose access to premium features at the end of your billing period.'
    );

    if (confirmed) {
      try {
        setIsUpdating(true);
        await stripeService.cancelSubscription(currentSubscription.id);
        await loadBillingData(); // Refresh data
      } catch (error) {
        console.error('Failed to cancel subscription:', error);
        alert('Failed to cancel subscription. Please try again.');
      } finally {
        setIsUpdating(false);
      }
    }
  };

  const handleManageBilling = async () => {
    try {
      const portalUrl = await stripeService.getCustomerPortalUrl();
      window.location.href = portalUrl;
    } catch (error) {
      console.error('Failed to open customer portal:', error);
      alert('Failed to open billing portal. Please try again.');
    }
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric'
    });
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active': return 'bg-green-100 text-green-800';
      case 'canceled': return 'bg-red-100 text-red-800';
      case 'past_due': return 'bg-yellow-100 text-yellow-800';
      case 'incomplete': return 'bg-gray-100 text-gray-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center p-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        <span className="ml-2">Loading billing information...</span>
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-8">
      {/* Current Subscription */}
      <div className="bg-white shadow rounded-lg">
        <div className="px-6 py-4 border-b border-gray-200">
          <h2 className="text-lg font-medium text-gray-900">Current Subscription</h2>
        </div>
        <div className="p-6">
          {currentSubscription ? (
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="text-lg font-medium text-gray-900">
                    {plans.find(p => p.stripePriceId === currentSubscription.priceId)?.name || 'Unknown Plan'}
                  </h3>
                  <p className="text-sm text-gray-500">
                    {stripeService.formatCurrency(
                      plans.find(p => p.stripePriceId === currentSubscription.priceId)?.price || 0
                    )} / {plans.find(p => p.stripePriceId === currentSubscription.priceId)?.interval || 'month'}
                  </p>
                </div>
                <span className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${getStatusColor(currentSubscription.status)}`}>
                  {currentSubscription.status}
                </span>
              </div>
              
              <div className="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span className="text-gray-500">Current Period:</span>
                  <div className="font-medium">
                    {formatDate(currentSubscription.currentPeriodStart)} - {formatDate(currentSubscription.currentPeriodEnd)}
                  </div>
                </div>
                <div>
                  <span className="text-gray-500">Next Billing Date:</span>
                  <div className="font-medium">{formatDate(currentSubscription.currentPeriodEnd)}</div>
                </div>
              </div>

              <div className="flex space-x-3 pt-4">
                <button
                  onClick={handleManageBilling}
                  className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md text-sm font-medium"
                >
                  Manage Billing
                </button>
                {currentSubscription.status === 'active' && (
                  <button
                    onClick={handleCancelSubscription}
                    disabled={isUpdating}
                    className="bg-red-600 hover:bg-red-700 text-white px-4 py-2 rounded-md text-sm font-medium disabled:opacity-50"
                  >
                    {isUpdating ? 'Canceling...' : 'Cancel Subscription'}
                  </button>
                )}
              </div>
            </div>
          ) : (
            <div className="text-center py-6">
              <p className="text-gray-500 mb-4">No active subscription</p>
              <a
                href="/pricing"
                className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md text-sm font-medium"
              >
                Choose a Plan
              </a>
            </div>
          )}
        </div>
      </div>

      {/* Available Plans */}
      {currentSubscription && (
        <div className="bg-white shadow rounded-lg">
          <div className="px-6 py-4 border-b border-gray-200">
            <h2 className="text-lg font-medium text-gray-900">Change Plan</h2>
          </div>
          <div className="p-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              {plans.map((plan) => (
                <div
                  key={plan.id}
                  className={`border rounded-lg p-4 ${
                    currentSubscription.priceId === plan.stripePriceId
                      ? 'border-blue-500 bg-blue-50'
                      : 'border-gray-200'
                  }`}
                >
                  <div className="text-center">
                    <h3 className="font-medium text-gray-900">{plan.name}</h3>
                    <div className="mt-2">
                      <span className="text-2xl font-bold text-gray-900">
                        {stripeService.formatCurrency(plan.price)}
                      </span>
                      <span className="text-gray-500">/{plan.interval}</span>
                    </div>
                    <ul className="mt-4 space-y-1 text-sm text-gray-600">
                      {plan.features.slice(0, 3).map((feature: string) => (
                        <li key={feature}>✓ {feature}</li>
                      ))}
                      {plan.features.length > 3 && (
                        <li className="text-gray-400">+{plan.features.length - 3} more features</li>
                      )}
                    </ul>
                    {currentSubscription.priceId !== plan.stripePriceId && (
                      <button
                        onClick={() => handlePlanChange(plan.stripePriceId)}
                        disabled={isUpdating}
                        className="mt-4 w-full bg-blue-600 hover:bg-blue-700 text-white px-3 py-2 rounded-md text-sm font-medium disabled:opacity-50"
                      >
                        {isUpdating ? 'Updating...' : 'Switch to this plan'}
                      </button>
                    )}
                    {currentSubscription.priceId === plan.stripePriceId && (
                      <div className="mt-4 w-full bg-gray-100 text-gray-500 px-3 py-2 rounded-md text-sm font-medium text-center">
                        Current Plan
                      </div>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* Payment Methods */}
      <div className="bg-white shadow rounded-lg">
        <div className="px-6 py-4 border-b border-gray-200">
          <h2 className="text-lg font-medium text-gray-900">Payment Methods</h2>
        </div>
        <div className="p-6">
          {paymentMethods.length > 0 ? (
            <div className="space-y-3">
              {paymentMethods.map((method) => (
                <div key={method.id} className="flex items-center justify-between p-3 border border-gray-200 rounded-md">
                  <div className="flex items-center">
                    <div className="text-sm">
                      <div className="font-medium">
                        **** **** **** {method.card?.last4}
                      </div>
                      <div className="text-gray-500">
                        {method.card?.brand?.toUpperCase()} • Expires {method.card?.exp_month}/{method.card?.exp_year}
                      </div>
                    </div>
                    {method.is_default && (
                      <span className="ml-2 inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">
                        Default
                      </span>
                    )}
                  </div>
                  <button
                    onClick={() => stripeService.removePaymentMethod(method.id)}
                    className="text-red-600 hover:text-red-900 text-sm"
                  >
                    Remove
                  </button>
                </div>
              ))}
            </div>
          ) : (
            <p className="text-gray-500 text-center py-4">No payment methods added</p>
          )}
          <button
            onClick={handleManageBilling}
            className="mt-4 bg-gray-600 hover:bg-gray-700 text-white px-4 py-2 rounded-md text-sm font-medium"
          >
            Manage Payment Methods
          </button>
        </div>
      </div>

      {/* Billing History */}
      <div className="bg-white shadow rounded-lg">
        <div className="px-6 py-4 border-b border-gray-200">
          <h2 className="text-lg font-medium text-gray-900">Billing History</h2>
        </div>
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Date
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Description
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Amount
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Status
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Invoice
                </th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {billingHistory.length > 0 ? (
                billingHistory.map((invoice) => (
                  <tr key={invoice.id}>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {formatDate(invoice.created)}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {invoice.description || 'Subscription'}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {stripeService.formatCurrency(invoice.amount_paid, invoice.currency)}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <span className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${
                        invoice.status === 'paid' ? 'bg-green-100 text-green-800' :
                        invoice.status === 'open' ? 'bg-yellow-100 text-yellow-800' :
                        'bg-red-100 text-red-800'
                      }`}>
                        {invoice.status}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium">
                      {invoice.invoice_pdf && (
                        <a
                          href={invoice.invoice_pdf}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="text-blue-600 hover:text-blue-900"
                        >
                          Download
                        </a>
                      )}
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={5} className="px-6 py-4 text-center text-gray-500">
                    No billing history found
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
