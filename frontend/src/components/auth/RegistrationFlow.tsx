import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { loadStripe } from '@stripe/stripe-js';
import { Elements } from '@stripe/react-stripe-js';
import { useAuth } from '../../contexts/AuthContext';
import { useBranding } from '../../contexts/BrandingContext';
import { ProgressIndicator } from './ProgressIndicator';
import { UserDetailsStep } from './steps/UserDetailsStep';
import { PlanSelectionStep, type Plan } from './steps/PlanSelectionStep';
import { PaymentStep } from './steps/PaymentStep';

// Initialize Stripe
const stripePromise = loadStripe(import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY || 'pk_test_...');

interface RegistrationData {
  email: string;
  password: string;
  fullName: string;
  organizationName: string;
  organizationDomain: string;
}

type Step = 'details' | 'plan' | 'payment';

const stepLabels = ['Account Details', 'Choose Plan', 'Payment'];

export const RegistrationFlow: React.FC = () => {
  const { register } = useAuth();
  const { branding } = useBranding();
  const navigate = useNavigate();
  
  const [step, setStep] = useState<Step>('details');
  const [data, setData] = useState<RegistrationData>({
    email: '',
    password: '',
    fullName: '',
    organizationName: '',
    organizationDomain: '',
  });
  const [selectedPlan, setSelectedPlan] = useState<Plan | null>(null);
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const updateData = (updates: Partial<RegistrationData>) => {
    setData(prev => ({ ...prev, ...updates }));
    setError('');
  };

  const getCurrentStepNumber = (): number => {
    switch (step) {
      case 'details': return 1;
      case 'plan': return 2;
      case 'payment': return 3;
      default: return 1;
    }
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

  const renderStep = () => {
    switch (step) {
      case 'details':
        return (
          <UserDetailsStep
            data={data}
            onChange={updateData}
            onNext={() => setStep('plan')}
            onBack={() => navigate('/login')}
            error={error}
          />
        );

      case 'plan':
        return (
          <PlanSelectionStep
            selectedPlan={selectedPlan}
            onSelectPlan={setSelectedPlan}
            onNext={() => setStep('payment')}
            onBack={() => setStep('details')}
          />
        );

      case 'payment':
        if (!selectedPlan) {
          setStep('plan');
          return null;
        }
        return (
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
        );

      default:
        return null;
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 via-white to-indigo-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-4xl mx-auto">
        {/* Header */}
        <div className="text-center mb-8">
          <div className="mx-auto h-16 w-auto flex justify-center mb-6">
            {branding?.logoLightUrl ? (
              <img 
                src={branding.logoLightUrl} 
                alt={branding.platformName || 'YourVideoAgent'} 
                className="h-16"
              />
            ) : (
              <div 
                className="h-16 w-16 rounded-xl flex items-center justify-center text-white font-bold text-2xl shadow-lg"
                style={{ backgroundColor: branding?.brandColors?.primary || '#3b82f6' }}
              >
                {(branding?.platformName || 'YVA').charAt(0)}
              </div>
            )}
          </div>
          
          <h1 className="text-4xl font-bold text-gray-900 mb-2">
            Join YourVideoAgent
          </h1>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Start analyzing your interviews with AI-powered insights in minutes
          </p>
        </div>

        {/* Progress Indicator */}
        <ProgressIndicator 
          currentStep={getCurrentStepNumber()} 
          totalSteps={3} 
          stepLabels={stepLabels}
        />

        {/* Step Content */}
        <div className="bg-white shadow-xl rounded-2xl p-8 lg:p-12">
          {renderStep()}
        </div>

        {/* Footer */}
        <div className="text-center mt-8">
          <p className="text-sm text-gray-500">
            By creating an account, you agree to our{' '}
            <a href="/terms" className="text-blue-600 hover:text-blue-700 font-medium">
              Terms of Service
            </a>{' '}
            and{' '}
            <a href="/privacy" className="text-blue-600 hover:text-blue-700 font-medium">
              Privacy Policy
            </a>
          </p>
        </div>
      </div>
    </div>
  );
};
