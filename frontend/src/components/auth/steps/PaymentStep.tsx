import React, { useState } from 'react';
import { CardElement, useStripe, useElements } from '@stripe/react-stripe-js';
import type { Plan } from './PlanSelectionStep';

interface RegistrationData {
  email: string;
  password: string;
  fullName: string;
  organizationName: string;
  organizationDomain: string;
}

interface PaymentStepProps {
  data: RegistrationData;
  selectedPlan: Plan;
  onSubmit: (paymentMethodId: string) => void;
  onBack: () => void;
  error: string;
  isLoading: boolean;
}

export const PaymentStep: React.FC<PaymentStepProps> = ({ 
  data, 
  selectedPlan, 
  onSubmit, 
  onBack, 
  error, 
  isLoading 
}) => {
  const stripe = useStripe();
  const elements = useElements();
  const [processing, setProcessing] = useState(false);
  const [stripeError, setStripeError] = useState<string>('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!stripe || !elements) {
      return;
    }

    const cardElement = elements.getElement(CardElement);
    if (!cardElement) {
      return;
    }

    setProcessing(true);
    setStripeError(''); // Clear any previous errors

    try {
      const { error, paymentMethod } = await stripe.createPaymentMethod({
        type: 'card',
        card: cardElement,
        billing_details: {
          name: data.fullName,
          email: data.email,
        },
      });

      if (error) {
        console.error('Payment method creation failed:', error);
        // Display user-friendly error message
        setStripeError(error.message || 'Payment processing failed. Please try again.');
      } else if (paymentMethod) {
        onSubmit(paymentMethod.id);
      }
    } catch (err) {
      console.error('Payment processing failed:', err);
      setStripeError('An unexpected error occurred. Please try again.');
    } finally {
      setProcessing(false);
    }
  };

  return (
    <div className="space-y-8">
      <div className="text-center">
        <h2 className="text-3xl font-bold text-gray-900">Complete Your Registration</h2>
        <p className="mt-2 text-gray-600">
          {selectedPlan.type === 'package' 
            ? 'One-time payment to get started with your AI interview platform'
            : 'Secure payment to get started with your AI interview platform'
          }
        </p>
      </div>

      {(error || stripeError) && (
        <div className="bg-red-50 border-l-4 border-red-400 p-4 rounded-r-lg">
          <div className="flex">
            <div className="flex-shrink-0">
              <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
            </div>
            <div className="ml-3">
              <p className="text-sm text-red-700">{stripeError || error}</p>
            </div>
          </div>
        </div>
      )}

      <div className="max-w-2xl mx-auto grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Order Summary */}
        <div className="bg-gradient-to-br from-blue-50 to-indigo-100 p-6 rounded-2xl">
          <h3 className="text-xl font-semibold text-gray-900 mb-6">Order Summary</h3>
          
          <div className="space-y-4">
            <div className="flex justify-between items-start">
              <div>
                <h4 className="font-medium text-gray-900">{selectedPlan.name}</h4>
                <p className="text-sm text-gray-600">{selectedPlan.description}</p>
              </div>
              <span className="text-xl font-bold text-gray-900">${selectedPlan.price}</span>
            </div>
            
            <div className="border-t border-blue-200 pt-4 space-y-2">
              <div className="flex justify-between text-sm">
                <span className="text-gray-600">Organization:</span>
                <span className="font-medium text-gray-900">{data.organizationName}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-gray-600">Domain:</span>
                <span className="font-medium text-gray-900">{data.organizationDomain}.yourvideoagent.com</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-gray-600">Credits:</span>
                <span className="font-medium text-gray-900">
                  {selectedPlan.credits} interviews
                  {selectedPlan.type === 'subscription' ? '/month' : ' total'}
                </span>
              </div>
            </div>
            
            <div className="border-t border-blue-200 pt-4">
              <div className="flex justify-between items-center">
                <span className="text-lg font-semibold text-gray-900">
                  {selectedPlan.type === 'package' ? 'Total:' : 'Total per month:'}
                </span>
                <span className="text-2xl font-bold text-blue-600">${selectedPlan.price}</span>
              </div>
              <p className="text-xs text-gray-500 mt-1">
                {selectedPlan.type === 'package' 
                  ? 'One-time payment • No recurring charges'
                  : 'Billed monthly • Cancel anytime'
                }
              </p>
            </div>
          </div>
        </div>

        {/* Payment Form */}
        <div className="space-y-6">
          <form onSubmit={handleSubmit} className="space-y-6">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-3">
                Payment Details
              </label>
              <div className="border-2 border-gray-200 rounded-lg p-4 bg-white focus-within:border-blue-500 transition-colors">
                <CardElement
                  options={{
                    hidePostalCode: true,
                    style: {
                      base: {
                        fontSize: '16px',
                        color: '#374151',
                        fontFamily: 'ui-sans-serif, system-ui, sans-serif',
                        '::placeholder': {
                          color: '#9CA3AF',
                        },
                      },
                    },
                  }}
                />
              </div>
            </div>

            <div className="bg-gray-50 p-4 rounded-lg">
              <div className="flex items-center">
                <svg className="h-5 w-5 text-green-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clipRule="evenodd" />
                </svg>
                <span className="text-sm text-gray-600">Your payment information is secure and encrypted</span>
              </div>
            </div>

            <div className="flex space-x-4">
              <button
                type="button"
                onClick={onBack}
                className="flex-1 bg-gray-100 text-gray-700 py-3 px-6 rounded-lg hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-gray-500 transition-all font-medium"
              >
                ← Back
              </button>
              <button
                type="submit"
                disabled={!stripe || isLoading || processing}
                className="flex-1 bg-blue-600 text-white py-3 px-6 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-all font-medium"
              >
                {processing || isLoading ? (
                  <div className="flex items-center justify-center">
                    <div className="animate-spin rounded-full h-5 w-5 border-b-2 border-white mr-2"></div>
                    Processing...
                  </div>
                ) : (
                  `Complete Registration - $${selectedPlan.price}${selectedPlan.type === 'subscription' ? '/month' : ''}`
                )}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
};
