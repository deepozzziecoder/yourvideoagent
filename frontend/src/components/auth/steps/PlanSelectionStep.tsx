import React from 'react';

export interface Plan {
  id: string;
  name: string;
  price: number;
  interval: 'month' | 'one-time';
  features: string[];
  stripePriceId: string;
  popular?: boolean;
  description: string;
  credits: number;
  type: 'subscription' | 'package';
}

export const PLANS: Plan[] = [
  {
    id: 'starter-pack',
    name: 'Starter Pack',
    price: 20,
    interval: 'one-time',
    type: 'package',
    stripePriceId: 'price_1Rx6sBENIiMIEcZBl6uTFAab',
    description: 'Perfect for trying out our AI interview platform',
    credits: 5,
    features: [
      '5 interview sessions',
      'Basic AI analysis',
      'Email notifications',
      'Standard support',
      'One-time purchase'
    ]
  },
  {
    id: 'starter',
    name: 'Starter',
    price: 75,
    interval: 'month',
    type: 'subscription',
    stripePriceId: 'price_1Rx56EENIiMIEcZBVnJ6QYSJ',
    description: 'Perfect for small teams getting started',
    credits: 15,
    features: [
      '15 interview credits/month',
      'Basic AI insights',
      'Email support',
      '5GB storage',
      'Standard integrations'
    ]
  },
  {
    id: 'professional',
    name: 'Professional',
    price: 199,
    interval: 'month',
    type: 'subscription',
    stripePriceId: 'price_1Rx56GENIiMIEcZBttFV5nGq',
    popular: true,
    description: 'Advanced features for growing companies',
    credits: 50,
    features: [
      '50 interview credits/month',
      'Advanced AI insights',
      'Priority support',
      '50GB storage',
      'Custom integrations',
      'Team collaboration',
      'API access'
    ]
  }
];

interface PlanSelectionStepProps {
  selectedPlan: Plan | null;
  onSelectPlan: (plan: Plan) => void;
  onNext: () => void;
  onBack: () => void;
}

export const PlanSelectionStep: React.FC<PlanSelectionStepProps> = ({ 
  selectedPlan, 
  onSelectPlan, 
  onNext, 
  onBack 
}) => {
  return (
    <div className="space-y-8">
      <div className="text-center">
        <h2 className="text-3xl font-bold text-gray-900">Choose Your Plan</h2>
        <p className="mt-2 text-gray-600">Select the perfect plan for your team's needs</p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8 max-w-6xl mx-auto">
        {PLANS.map((plan) => (
          <div
            key={plan.id}
            className={`relative border-2 rounded-2xl p-8 cursor-pointer transition-all transform hover:scale-105 ${
              selectedPlan?.id === plan.id
                ? 'border-blue-500 bg-blue-50 shadow-xl'
                : 'border-gray-200 hover:border-blue-300 hover:shadow-lg'
            }`}
            onClick={() => onSelectPlan(plan)}
          >
            {plan.popular && (
              <div className="absolute -top-4 left-1/2 transform -translate-x-1/2">
                <span className="bg-gradient-to-r from-blue-600 to-purple-600 text-white px-4 py-2 rounded-full text-xs font-semibold shadow-lg whitespace-nowrap">
                  🔥 Popular
                </span>
              </div>
            )}
            
            {plan.type === 'package' && (
              <div className="absolute -top-4 right-4">
                <span className="bg-green-500 text-white px-3 py-1 rounded-full text-xs font-semibold">
                  One-time
                </span>
              </div>
            )}
            
            <div className="text-center">
              <h3 className="text-2xl font-bold text-gray-900">{plan.name}</h3>
              <p className="text-gray-600 mt-2">{plan.description}</p>
              <div className="mt-6">
                <span className="text-5xl font-bold text-gray-900">${plan.price}</span>
                <span className="text-gray-600 text-lg">
                  {plan.interval === 'one-time' ? ' one-time' : `/${plan.interval}`}
                </span>
              </div>
              <p className="text-sm text-gray-500 mt-2">
                {plan.credits} interview {plan.credits === 1 ? 'credit' : 'credits'} 
                {plan.type === 'subscription' ? '/month' : ' included'}
              </p>
            </div>

            <ul className="mt-8 space-y-4">
              {plan.features.map((feature, index) => (
                <li key={index} className="flex items-start">
                  <div className="flex-shrink-0">
                    <svg className="h-5 w-5 text-green-500 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                    </svg>
                  </div>
                  <span className="ml-3 text-gray-700">{feature}</span>
                </li>
              ))}
            </ul>

            {selectedPlan?.id === plan.id && (
              <div className="mt-6 flex items-center justify-center">
                <div className="bg-blue-600 text-white px-4 py-2 rounded-full text-sm font-medium flex items-center">
                  <svg className="h-4 w-4 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                  </svg>
                  Selected
                </div>
              </div>
            )}
          </div>
        ))}
      </div>

      <div className="flex space-x-4 max-w-md mx-auto">
        <button
          onClick={onBack}
          className="flex-1 bg-gray-100 text-gray-700 py-3 px-6 rounded-lg hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-gray-500 transition-all font-medium"
        >
          ← Back
        </button>
        <button
          onClick={onNext}
          disabled={!selectedPlan}
          className="flex-1 bg-blue-600 text-white py-3 px-6 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-all font-medium"
        >
          Continue to Payment →
        </button>
      </div>
    </div>
  );
};
