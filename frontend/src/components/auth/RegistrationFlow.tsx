import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { loadStripe } from '@stripe/stripe-js';
import {
  Elements,
  CardElement,
  useStripe,
  useElements
} from '@stripe/react-stripe-js';
import { useAuth } from '../../contexts/AuthContext';
import { useBranding } from '../../contexts/BrandingContext';

// Initialize Stripe
const stripePromise = loadStripe(import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY || 'pk_test_...');

interface SubscriptionPlan {
  id: string;
  name: string;
  price: number;
  interval: 'month' | 'year';
  features: string[];
  stripePriceId: string;
  popular?: boolean;
}

const SUBSCRIPTION_PLANS: SubscriptionPlan[] = [
  {
    id: 'starter',
    name: 'Starter',
    price: 75,
    interval: 'month',
    stripePriceId: 'price_starter_monthly',
    features: [
      '15 interview credits/month',
      'Basic AI analysis',
      'Email notifications',
      'Standard support'
    ]
  },
  {
    id: 'professional',
    name: 'Professional',
    price: 199,
    interval: 'month',
    stripePriceId: 'price_professional_monthly',
    popular: true,
    features: [
      '50 interview credits/month',
      'Advanced AI insights',
      'Real-time analysis',
      'Priority support',
      'Custom branding'
    ]
  },
  {
    id: 'enterprise',
    name: 'Enterprise',
    price: 499,
    interval: 'month',
    stripePriceId: 'price_enterprise_monthly',
    features: [
      '200 interview credits/month',
      'Advanced AI insights',
      'Real-time analysis',
      'White-label solution',
      'Dedicated support',
      'Custom integrations'
    ]
  }
];

interface RegistrationData {
  email: string;
  password: string;
  fullName: string;
  organizationName: string;
  organizationDomain: string;
}

// Step 1: User Details
const UserDetailsStep: React.FC<{
  data: RegistrationData;
  onChange: (data: Partial<RegistrationData>) => void;
  onNext: () => void;
  onBack: () => void;
  error: string;
}> = ({ data, onChange, onNext, error }) => {
  const [confirmPassword, setConfirmPassword] = useState('');
  const [validationError, setValidationError] = useState('');

  const handleNext = () => {
    setValidationError('');
    
    if (!data.email || !data.password || !data.fullName || !data.organizationName || !data.organizationDomain) {
      setValidationError('All fields are required');
      return;
    }
    
    if (data.password !== confirmPassword) {
      setValidationError('Passwords do not match');
      return;
    }
    
    if (data.password.length < 8) {
      setValidationError('Password must be at least 8 characters long');
      return;
    }
    
    if (!/^[a-zA-Z0-9-]+$/.test(data.organizationDomain)) {
      setValidationError('Organization domain can only contain letters, numbers, and hyphens');
      return;
    }
    
    onNext();
  };

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-gray-900">Create Your Account</h2>
        <p className="text-gray-600">Step 1 of 3: Account Details</p>
      </div>

      {(error || validationError) && (
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          {error || validationError}
        </div>
      )}

      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Full Name
          </label>
          <input
            type="text"
            value={data.fullName}
            onChange={(e) => onChange({ fullName: e.target.value })}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="John Doe"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Email Address
          </label>
          <input
            type="email"
            value={data.email}
            onChange={(e) => onChange({ email: e.target.value })}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="john@company.com"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Password
          </label>
          <input
            type="password"
            value={data.password}
            onChange={(e) => onChange({ password: e.target.value })}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="Minimum 8 characters"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Confirm Password
          </label>
          <input
            type="password"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="Confirm your password"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Organization Name
          </label>
          <input
            type="text"
            value={data.organizationName}
            onChange={(e) => onChange({ organizationName: e.target.value })}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="Company Name"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Organization Domain
          </label>
          <input
            type="text"
            value={data.organizationDomain}
            onChange={(e) => onChange({ organizationDomain: e.target.value })}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="company-name"
          />
          <p className="text-xs text-gray-500 mt-1">
            Your custom URL: {data.organizationDomain || 'company-name'}.yourvideoagent.com
          </p>
        </div>
      </div>

      <button
        onClick={handleNext}
        className="w-full bg-indigo-600 text-white py-2 px-4 rounded-md hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500"
      >
        Continue to Plan Selection
      </button>
    </div>
  );
};

// Step 2: Plan Selection
const PlanSelectionStep: React.FC<{
  selectedPlan: SubscriptionPlan | null;
  onSelectPlan: (plan: SubscriptionPlan) => void;
  onNext: () => void;
  onBack: () => void;
}> = ({ selectedPlan, onSelectPlan, onNext, onBack }) => {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-gray-900">Choose Your Plan</h2>
        <p className="text-gray-600">Step 2 of 3: Select a subscription plan</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        {SUBSCRIPTION_PLANS.map((plan) => (
          <div
            key={plan.id}
            className={`border rounded-lg p-6 cursor-pointer transition-all ${
              selectedPlan?.id === plan.id
                ? 'border-indigo-500 bg-indigo-50'
                : 'border-gray-200 hover:border-gray-300'
            } ${plan.popular ? 'ring-2 ring-indigo-200' : ''}`}
            onClick={() => onSelectPlan(plan)}
          >
            {plan.popular && (
              <div className="text-center mb-2">
                <span className="bg-indigo-600 text-white px-3 py-1 rounded-full text-xs font-medium">
                  Most Popular
                </span>
              </div>
            )}
            
            <div className="text-center">
              <h3 className="text-lg font-semibold text-gray-900">{plan.name}</h3>
              <div className="mt-2">
                <span className="text-3xl font-bold text-gray-900">${plan.price}</span>
                <span className="text-gray-600">/{plan.interval}</span>
              </div>
            </div>

            <ul className="mt-6 space-y-2">
              {plan.features.map((feature, index) => (
                <li key={index} className="flex items-center text-sm text-gray-600">
                  <svg className="h-4 w-4 text-green-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                  </svg>
                  {feature}
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>

      <div className="flex space-x-4">
        <button
          onClick={onBack}
          className="flex-1 bg-gray-200 text-gray-800 py-2 px-4 rounded-md hover:bg-gray-300 focus:outline-none focus:ring-2 focus:ring-gray-500"
        >
          Back
        </button>
        <button
          onClick={onNext}
          disabled={!selectedPlan}
          className="flex-1 bg-indigo-600 text-white py-2 px-4 rounded-md hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          Continue to Payment
        </button>
      </div>
    </div>
  );
};

// Step 3: Payment
const PaymentStep: React.FC<{
  data: RegistrationData;
  selectedPlan: SubscriptionPlan;
  onSubmit: (paymentMethodId: string) => void;
  onBack: () => void;
  error: string;
  isLoading: boolean;
}> = ({ data, selectedPlan, onSubmit, onBack, error, isLoading }) => {
  const stripe = useStripe();
  const elements = useElements();
  const [processing, setProcessing] = useState(false);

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
      } else if (paymentMethod) {
        onSubmit(paymentMethod.id);
      }
    } catch (err) {
      console.error('Payment processing failed:', err);
    } finally {
      setProcessing(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-gray-900">Complete Registration</h2>
        <p className="text-gray-600">Step 3 of 3: Payment details</p>
      </div>

      {error && (
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          {error}
        </div>
      )}

      <div className="bg-gray-50 p-4 rounded-lg">
        <h4 className="font-medium text-gray-900 mb-2">Order Summary</h4>
        <div className="space-y-2">
          <div className="flex justify-between">
            <span>Plan:</span>
            <span className="font-medium">{selectedPlan.name}</span>
          </div>
          <div className="flex justify-between">
            <span>Organization:</span>
            <span className="font-medium">{data.organizationName}</span>
          </div>
          <div className="flex justify-between border-t pt-2">
            <span className="font-semibold">Total:</span>
            <span className="font-semibold">${selectedPlan.price}/month</span>
          </div>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Payment Details
          </label>
          <div className="border border-gray-300 rounded-md p-3 bg-white">
            <CardElement
              options={{
                style: {
                  base: {
                    fontSize: '16px',
                    color: '#424770',
                    '::placeholder': {
                      color: '#aab7c4',
                    },
                  },
                },
              }}
            />
          </div>
        </div>

        <div className="flex space-x-4">
          <button
            type="button"
            onClick={onBack}
            className="flex-1 bg-gray-200 text-gray-800 py-2 px-4 rounded-md hover:bg-gray-300 focus:outline-none focus:ring-2 focus:ring-gray-500"
          >
            Back
          </button>
          <button
            type="submit"
            disabled={!stripe || isLoading || processing}
            className="flex-1 bg-indigo-600 text-white py-2 px-4 rounded-md hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {processing || isLoading ? (
              <div className="flex items-center justify-center">
                <div className="animate-spin rounded-full h-5 w-5 border-b-2 border-white mr-2"></div>
                Processing...
              </div>
            ) : (
              `Complete Registration - $${selectedPlan.price}/month`
            )}
          </button>
        </div>
      </form>
    </div>
  );
};

// Main Registration Flow Component
export const RegistrationFlow: React.FC = () => {
  const { register } = useAuth();
  const { branding } = useBranding();
  const navigate = useNavigate();
  
  const [step, setStep] = useState<'details' | 'plan' | 'payment'>('details');
  const [data, setData] = useState<RegistrationData>({
    email: '',
    password: '',
    fullName: '',
    organizationName: '',
    organizationDomain: '',
  });
  const [selectedPlan, setSelectedPlan] = useState<SubscriptionPlan | null>(null);
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const updateData = (updates: Partial<RegistrationData>) => {
    setData(prev => ({ ...prev, ...updates }));
    setError('');
  };

  const handlePaymentSubmit = async (paymentMethodId: string) => {
    if (!selectedPlan) return;
    
    setIsLoading(true);
    setError('');

    try {
      await register(
        data.email,
        data.password,
        data.fullName,
        data.organizationName,
        data.organizationDomain,
        selectedPlan.id,
        paymentMethodId
      );
      
      // Registration successful, navigate to dashboard
      navigate('/dashboard');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Registration failed');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div className="text-center">
          <div className="mx-auto h-12 w-auto flex justify-center">
            {branding?.logoLightUrl ? (
              <img 
                src={branding.logoLightUrl} 
                alt={branding.platformName || 'YourVideoAgent'} 
                className="h-12"
              />
            ) : (
              <div 
                className="h-12 w-12 rounded-lg flex items-center justify-center text-white font-bold"
                style={{ backgroundColor: branding?.brandColors?.primary || '#3b82f6' }}
              >
                {(branding?.platformName || 'YVA').charAt(0)}
              </div>
            )}
          </div>
        </div>

        <div className="bg-white shadow rounded-lg p-8">
          {step === 'details' && (
            <UserDetailsStep
              data={data}
              onChange={updateData}
              onNext={() => setStep('plan')}
              onBack={() => navigate('/login')}
              error={error}
            />
          )}

          {step === 'plan' && (
            <PlanSelectionStep
              selectedPlan={selectedPlan}
              onSelectPlan={setSelectedPlan}
              onNext={() => setStep('payment')}
              onBack={() => setStep('details')}
            />
          )}

          {step === 'payment' && selectedPlan && (
            <Elements stripe={stripePromise}>
              <PaymentStep
                data={data}
                selectedPlan={selectedPlan}
                onSubmit={handlePaymentSubmit}
                onBack={() => setStep('plan')}
                error={error}
                isLoading={isLoading}
              />
            </Elements>
          )}
        </div>
      </div>
    </div>
  );
};
