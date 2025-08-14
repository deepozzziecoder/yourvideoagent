import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useStripe, type SubscriptionPlan } from '../services/stripeService';
import { useAuth } from '../contexts/AuthContext';

const PricingPage: React.FC = () => {
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [selectedPlan, setSelectedPlan] = useState<string | null>(null);
  const [isProcessing, setIsProcessing] = useState(false);
  
  const stripeService = useStripe();
  const { user } = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    loadPlans();
  }, []);

  const loadPlans = async () => {
    try {
      const plansData = await stripeService.getPlans();
      setPlans(plansData);
    } catch (error) {
      console.error('Failed to load plans:', error);
    } finally {
      setIsLoading(false);
    }
  };

  const handleSelectPlan = async (plan: SubscriptionPlan) => {
    if (!user) {
      navigate('/auth/login?redirect=/pricing');
      return;
    }

    setSelectedPlan(plan.id);
    setIsProcessing(true);

    try {
      const checkoutUrl = await stripeService.createCheckoutSession(
        plan.stripePriceId,
        window.location.origin + '/dashboard',
        window.location.href
      );
      
      window.location.href = checkoutUrl;
    } catch (error) {
      console.error('Failed to create checkout session:', error);
      alert('Failed to start subscription process. Please try again.');
    } finally {
      setIsProcessing(false);
      setSelectedPlan(null);
    }
  };

  const getDisplayedPlans = () => {
    return plans.filter(plan => plan.interval === 'month'); // Only show monthly plans for simplicity
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        <span className="ml-2">Loading pricing plans...</span>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50 py-12">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center">
          <h1 className="text-4xl font-extrabold text-gray-900 sm:text-5xl sm:tracking-tight lg:text-6xl">
            Choose Your Plan
          </h1>
          <p className="max-w-xl mt-5 mx-auto text-xl text-gray-500">
            Select the perfect plan for your AI meeting analysis needs.
          </p>
        </div>

        <div className="mt-16 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:gap-8">
          {getDisplayedPlans().map((plan) => (
            <div key={plan.id} className="relative bg-white border rounded-2xl shadow-sm border-gray-200">
              <div className="p-8">
                <div className="text-center">
                  <h3 className="text-lg font-medium text-gray-900">{plan.name}</h3>
                  <div className="mt-4 flex items-baseline justify-center">
                    <span className="text-4xl font-extrabold text-gray-900">
                      {stripeService.formatCurrency(plan.price)}
                    </span>
                    <span className="ml-1 text-xl font-semibold text-gray-500">
                      /{plan.interval}
                    </span>
                  </div>
                </div>

                <ul className="mt-8 space-y-3">
                  {plan.features.map((feature: string) => (
                    <li key={feature} className="flex items-start">
                      <svg className="flex-shrink-0 w-5 h-5 text-green-500" fill="currentColor" viewBox="0 0 20 20">
                        <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                      </svg>
                      <span className="ml-3 text-base text-gray-700">{feature}</span>
                    </li>
                  ))}
                </ul>

                <div className="mt-8">
                  <button
                    onClick={() => handleSelectPlan(plan)}
                    disabled={isProcessing && selectedPlan === plan.id}
                    className="w-full bg-blue-600 hover:bg-blue-700 text-white px-4 py-3 text-base font-medium rounded-lg transition-colors disabled:opacity-50"
                  >
                    {isProcessing && selectedPlan === plan.id ? 'Processing...' : 'Get Started'}
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

export default PricingPage;
