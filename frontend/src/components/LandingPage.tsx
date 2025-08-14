import React, { useState } from 'react';
import { Link } from 'react-router-dom';

interface PricingPlan {
  name: string;
  price: string;
  originalPrice?: string;
  description: string;
  features: string[];
  recommended?: boolean;
  stripeId: string;
  credits: number;
}

const pricingPlans: PricingPlan[] = [
  {
    name: 'Starter',
    price: '$75',
    description: 'Perfect for small teams getting started with AI meeting analysis',
    features: [
      '15 sessions/month',
      'Basic AI insights',
      'Email support',
      '5GB storage',
      'Standard integrations',
      'Buy additional credits as needed'
    ],
    stripeId: 'price_starter',
    credits: 15
  },
  {
    name: 'Professional',
    price: '$199',
    description: 'Advanced features for growing companies',
    features: [
      '50 sessions/month',
      'Advanced AI insights',
      'Priority support',
      '50GB storage',
      'Custom integrations',
      'Team collaboration',
      'API access',
      'Bulk credit discounts'
    ],
    recommended: true,
    stripeId: 'price_professional',
    credits: 50
  },
  {
    name: 'Enterprise',
    price: '$499',
    description: 'Scale with premium support and custom features',
    features: [
      '200 sessions/month',
      'Custom AI models',
      'Dedicated support',
      'Unlimited storage',
      'White-label solution',
      'SSO integration',
      'Custom deployment',
      'Volume pricing for credits'
    ],
    stripeId: 'price_enterprise',
    credits: 200
  }
];

// Credit packages for additional purchases
const creditPackages = [
  {
    name: 'Small Pack',
    credits: 10,
    price: '$25',
    pricePerCredit: '$2.50',
    description: 'Perfect for occasional extra sessions'
  },
  {
    name: 'Medium Pack',
    credits: 25,
    price: '$50',
    pricePerCredit: '$2.00',
    description: 'Great value for growing teams',
    popular: true
  },
  {
    name: 'Large Pack',
    credits: 50,
    price: '$85',
    pricePerCredit: '$1.70',
    description: 'Best value for high-volume usage'
  },
  {
    name: 'Bulk Pack',
    credits: 100,
    price: '$150',
    pricePerCredit: '$1.50',
    description: 'Enterprise volume pricing'
  }
];

export const LandingPage: React.FC = () => {
  const [email, setEmail] = useState('');
  const [isSigningUp, setIsSigningUp] = useState(false);

  const handleSignup = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSigningUp(true);
    
    // TODO: Implement signup logic
    setTimeout(() => {
      setIsSigningUp(false);
      alert('Thank you for signing up! Check your email for next steps.');
    }, 2000);
  };

  const handlePlanSelect = async (planId: string) => {
    // TODO: Integrate with Stripe checkout
    console.log('Selected plan:', planId);
  };

  return (
    <div className="min-h-screen bg-white">
      {/* Navigation */}
      <nav className="bg-white border-b border-gray-200 sticky top-0 z-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <div className="flex items-center">
              <div className="flex-shrink-0 flex items-center">
                <div className="h-8 w-8 bg-blue-600 rounded-lg flex items-center justify-center">
                  <span className="text-white font-bold text-sm">YVA</span>
                </div>
                <span className="ml-2 text-xl font-bold text-gray-900">YourVideoAgent</span>
              </div>
            </div>
            <div className="hidden md:block">
              <div className="ml-10 flex items-baseline space-x-4">
                <a href="#features" className="text-gray-500 hover:text-gray-900 px-3 py-2 text-sm font-medium">
                  Features
                </a>
                <a href="#pricing" className="text-gray-500 hover:text-gray-900 px-3 py-2 text-sm font-medium">
                  Pricing
                </a>
                <a href="/docs/api-reference.html" target="_blank" rel="noopener noreferrer" className="text-gray-500 hover:text-gray-900 px-3 py-2 text-sm font-medium">
                  API Docs
                </a>
                <Link to="/login" className="text-gray-500 hover:text-gray-900 px-3 py-2 text-sm font-medium">
                  Sign In
                </Link>
                <Link to="/signup" className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md text-sm font-medium">
                  Get Started
                </Link>
              </div>
            </div>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className="pt-12 pb-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          <div className="text-center">
            <h1 className="text-4xl tracking-tight font-extrabold text-gray-900 sm:text-5xl md:text-6xl">
              <span className="block">AI-Powered</span>
              <span className="block text-blue-600">Video Analysis</span>
            </h1>
            <p className="mt-3 max-w-md mx-auto text-base text-gray-500 sm:text-lg md:mt-5 md:text-xl md:max-w-3xl">
              Transform your video meetings with real-time AI insights, automated transcription, and intelligent analysis. 
              Perfect for interviews, sales calls, team meetings, support calls, and more.
            </p>
            <div className="mt-5 max-w-md mx-auto sm:flex sm:justify-center md:mt-8">
              <div className="rounded-md shadow">
                <Link
                  to="/signup"
                  className="w-full flex items-center justify-center px-8 py-3 border border-transparent text-base font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 md:py-4 md:text-lg md:px-10"
                >
                  Start Free Trial
                </Link>
              </div>
              <div className="mt-3 rounded-md shadow sm:mt-0 sm:ml-3">
                <a
                  href="#demo"
                  className="w-full flex items-center justify-center px-8 py-3 border border-transparent text-base font-medium rounded-md text-blue-600 bg-white hover:bg-gray-50 md:py-4 md:text-lg md:px-10"
                >
                  Watch Demo
                </a>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section id="features" className="py-12 bg-gray-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="lg:text-center">
            <h2 className="text-base text-blue-600 font-semibold tracking-wide uppercase">Features</h2>
            <p className="mt-2 text-3xl leading-8 font-extrabold tracking-tight text-gray-900 sm:text-4xl">
              Everything you need for smarter video meetings
            </p>
            <p className="mt-4 max-w-2xl text-xl text-gray-500 lg:mx-auto">
              Our AI-powered platform provides comprehensive meeting analysis and insights to help you make better decisions from every video call.
            </p>
          </div>

          <div className="mt-10">
            <div className="space-y-10 md:space-y-0 md:grid md:grid-cols-2 md:gap-x-8 md:gap-y-10">
              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🎙️</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Real-time Transcription</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Get accurate, real-time transcription with speaker identification and timestamps for every meeting.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🧠</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">AI Insights</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Advanced AI analysis provides insights into communication patterns, engagement levels, and key discussion points.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🤖</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Automated Recording</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Our AI bot automatically joins your video calls and handles recording without any manual intervention.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">📊</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Analytics Dashboard</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Comprehensive analytics and reporting to track your meeting performance and identify key insights.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🔗</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Easy Integration</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Seamlessly integrate with your existing HR tools and video conferencing platforms.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🏢</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">White-label Ready</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Customize the platform with your brand and offer AI meeting analysis services to your clients.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* How it Works */}
      <section className="py-12 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="lg:text-center">
            <h2 className="text-base text-blue-600 font-semibold tracking-wide uppercase">How it Works</h2>
            <p className="mt-2 text-3xl leading-8 font-extrabold tracking-tight text-gray-900 sm:text-4xl">
              Simple setup, powerful results
            </p>
          </div>

          <div className="mt-10">
            <div className="relative">
              <div className="absolute inset-0 flex items-center" aria-hidden="true">
                <div className="w-full border-t border-gray-300" />
              </div>
            </div>

            <div className="mt-8 grid grid-cols-1 gap-8 md:grid-cols-3">
              <div className="text-center">
                <div className="flex items-center justify-center h-16 w-16 rounded-full bg-blue-100 text-blue-600 mx-auto text-2xl font-bold">
                  1
                </div>
                <h3 className="mt-4 text-lg font-medium text-gray-900">Schedule Session</h3>
                <p className="mt-2 text-base text-gray-500">
                  Create a session in our platform and configure the AI analysis goals for your meeting type.
                </p>
              </div>

              <div className="text-center">
                <div className="flex items-center justify-center h-16 w-16 rounded-full bg-blue-100 text-blue-600 mx-auto text-2xl font-bold">
                  2
                </div>
                <h3 className="mt-4 text-lg font-medium text-gray-900">AI Bot Joins</h3>
                <p className="mt-2 text-base text-gray-500">
                  Our AI assistant automatically joins your video call and starts recording and transcribing.
                </p>
              </div>

              <div className="text-center">
                <div className="flex items-center justify-center h-16 w-16 rounded-full bg-blue-100 text-blue-600 mx-auto text-2xl font-bold">
                  3
                </div>
                <h3 className="mt-4 text-lg font-medium text-gray-900">Get Insights</h3>
                <p className="mt-2 text-base text-gray-500">
                  Receive comprehensive AI-powered insights and analysis immediately after your meeting session.
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Developer Resources Section */}
      <section id="docs" className="py-12 bg-gray-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="lg:text-center">
            <h2 className="text-base text-blue-600 font-semibold tracking-wide uppercase">Developer Resources</h2>
            <p className="mt-2 text-3xl leading-8 font-extrabold tracking-tight text-gray-900 sm:text-4xl">
              Everything you need to integrate
            </p>
            <p className="mt-4 max-w-2xl text-xl text-gray-500 lg:mx-auto">
              Comprehensive documentation, API references, and integration guides to get you started quickly.
            </p>
          </div>

          <div className="mt-10 grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-3">
            <div className="bg-white rounded-lg shadow-md p-6 hover:shadow-lg transition-shadow">
              <div className="flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white mx-auto">
                <span className="text-xl">⚡</span>
              </div>
              <h3 className="mt-4 text-lg font-medium text-gray-900 text-center">Quick Start Guide</h3>
              <p className="mt-2 text-base text-gray-500 text-center">
                Get up and running with our API in 5 minutes. Create sessions and get AI insights instantly.
              </p>
              <div className="mt-4 text-center">
                <a
                  href="/docs/quick-start.html"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-blue-600 bg-blue-100 hover:bg-blue-200"
                >
                  Quick Start
                  <span className="ml-1">→</span>
                </a>
              </div>
            </div>

            <div className="bg-white rounded-lg shadow-md p-6 hover:shadow-lg transition-shadow">
              <div className="flex items-center justify-center h-12 w-12 rounded-md bg-green-500 text-white mx-auto">
                <span className="text-xl">📖</span>
              </div>
              <h3 className="mt-4 text-lg font-medium text-gray-900 text-center">API Reference</h3>
              <p className="mt-2 text-base text-gray-500 text-center">
                Complete API documentation with endpoints, parameters, and response examples.
              </p>
              <div className="mt-4 text-center">
                <a
                  href="/docs/api-reference.html"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-green-600 bg-green-100 hover:bg-green-200"
                >
                  API Reference
                  <span className="ml-1">→</span>
                </a>
              </div>
            </div>

            <div className="bg-white rounded-lg shadow-md p-6 hover:shadow-lg transition-shadow">
              <div className="flex items-center justify-center h-12 w-12 rounded-md bg-purple-500 text-white mx-auto">
                <span className="text-xl">�</span>
              </div>
              <h3 className="mt-4 text-lg font-medium text-gray-900 text-center">Webhooks & SDKs</h3>
              <p className="mt-2 text-base text-gray-500 text-center">
                Real-time webhooks and SDKs for Python, Node.js, and PHP to speed up integration.
              </p>
              <div className="mt-4 text-center">
                <a
                  href="/docs/api-reference.html#webhooks"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-purple-600 bg-purple-100 hover:bg-purple-200"
                >
                  View Webhooks
                  <span className="ml-1">→</span>
                </a>
              </div>
            </div>
          </div>

          <div className="mt-8 text-center">
            <p className="text-base text-gray-500">
              Need help? Our API is RESTful, well-documented, and includes comprehensive examples for popular integration patterns.
            </p>
            <div className="mt-4">
              <a 
                href="mailto:api-support@yourvideoagent.com"
                className="text-blue-600 hover:text-blue-800 font-medium"
              >
                Contact API Support →
              </a>
            </div>
          </div>
        </div>
      </section>

      {/* Pricing Section */}
      <section id="pricing" className="bg-gray-900">
        <div className="pt-12 px-4 sm:px-6 lg:px-8 lg:pt-20">
          <div className="text-center">
            <h2 className="text-3xl font-extrabold text-white sm:text-4xl lg:text-5xl">
              Choose your plan
            </h2>
            <p className="mt-3 max-w-4xl mx-auto text-xl text-gray-300 sm:mt-5 sm:text-2xl">
              Start with our free trial. Upgrade anytime.
            </p>
          </div>
        </div>

        <div className="mt-10 pb-12 bg-gray-900 sm:mt-16 sm:pb-16 lg:mt-20 lg:pb-20">
          <div className="relative">
            <div className="absolute inset-0 h-3/4 bg-gray-900" />
            <div className="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
              <div className="max-w-md mx-auto space-y-4 lg:max-w-5xl lg:grid lg:grid-cols-3 lg:gap-5 lg:space-y-0">
                {pricingPlans.map((plan) => (
                  <div
                    key={plan.name}
                    className={`flex flex-col rounded-lg shadow-lg overflow-hidden ${
                      plan.recommended
                        ? 'bg-white border-2 border-blue-500'
                        : 'bg-white'
                    }`}
                  >
                    {plan.recommended && (
                      <div className="bg-blue-500 text-white text-center py-2 text-sm font-semibold">
                        Most Popular
                      </div>
                    )}
                    <div className="flex-1 flex flex-col">
                      <div className="bg-white px-6 py-8">
                        <div>
                          <h3 className="text-center text-2xl font-medium text-gray-900">
                            {plan.name}
                          </h3>
                          <div className="mt-4 flex items-center justify-center">
                            <span className="px-3 flex items-start text-6xl tracking-tight text-gray-900">
                              <span className="mt-2 mr-2 text-4xl font-medium">$</span>
                              <span className="font-extrabold">
                                {plan.price.replace('$', '')}
                              </span>
                            </span>
                            <span className="text-xl font-medium text-gray-500">/month</span>
                          </div>
                          <div className="mt-2 text-center">
                            <span className="text-lg font-semibold text-blue-600">
                              {plan.credits} session credits included
                            </span>
                          </div>
                          <p className="mt-3 text-lg text-gray-500 text-center">
                            {plan.description}
                          </p>
                        </div>
                      </div>
                      <div className="flex-1 flex flex-col justify-between bg-gray-50 px-6 pt-6 pb-8">
                        <ul className="space-y-4">
                          {plan.features.map((feature) => (
                            <li key={feature} className="flex items-start">
                              <div className="flex-shrink-0">
                                <span className="h-6 w-6 text-green-500">✓</span>
                              </div>
                              <p className="ml-3 text-base text-gray-700">{feature}</p>
                            </li>
                          ))}
                        </ul>
                        <div className="mt-8">
                          <div className="rounded-lg shadow-md">
                            <button
                              onClick={() => handlePlanSelect(plan.stripeId)}
                              className={`block w-full text-center rounded-lg border border-transparent px-6 py-3 text-base font-medium ${
                                plan.recommended
                                  ? 'bg-blue-600 text-white hover:bg-blue-700'
                                  : 'bg-gray-800 text-white hover:bg-gray-900'
                              }`}
                            >
                              {plan.price === 'Custom' ? 'Contact Sales' : 'Start Free Trial'}
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Credit Packages Section */}
      <section className="py-12 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <h2 className="text-3xl font-extrabold text-gray-900 sm:text-4xl">
              Need Additional Credits?
            </h2>
            <p className="mt-4 max-w-2xl mx-auto text-xl text-gray-500">
              Purchase additional session credits anytime to supplement your monthly allowance.
            </p>
          </div>

          <div className="mt-10 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
            {creditPackages.map((pkg) => (
              <div
                key={pkg.name}
                className={`relative rounded-lg border-2 p-6 shadow-sm ${
                  pkg.popular 
                    ? 'border-blue-500 bg-blue-50' 
                    : 'border-gray-200 bg-white hover:border-gray-300'
                }`}
              >
                {pkg.popular && (
                  <div className="absolute -top-3 left-1/2 transform -translate-x-1/2">
                    <span className="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-blue-500 text-white">
                      Best Value
                    </span>
                  </div>
                )}
                
                <div className="text-center">
                  <h3 className="text-lg font-medium text-gray-900">{pkg.name}</h3>
                  <div className="mt-2">
                    <span className="text-2xl font-bold text-gray-900">{pkg.price}</span>
                    <span className="text-sm text-gray-500 ml-1">for {pkg.credits} credits</span>
                  </div>
                  <p className="text-sm text-gray-500 mt-1">{pkg.pricePerCredit} per credit</p>
                  <p className="text-sm text-gray-600 mt-3">{pkg.description}</p>
                </div>
                
                <div className="mt-6">
                  <button
                    onClick={() => handlePlanSelect(pkg.name)}
                    className={`w-full rounded-md px-4 py-2 text-sm font-medium focus:outline-none focus:ring-2 focus:ring-offset-2 ${
                      pkg.popular
                        ? 'bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500'
                        : 'bg-gray-800 text-white hover:bg-gray-900 focus:ring-gray-500'
                    }`}
                  >
                    Purchase Credits
                  </button>
                </div>
              </div>
            ))}
          </div>
          
          <div className="mt-8 text-center">
            <p className="text-sm text-gray-500">
              Credits never expire and can be used across all plans. Volume discounts available for 500+ credits.
            </p>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className="bg-blue-600">
        <div className="max-w-2xl mx-auto text-center py-16 px-4 sm:py-20 sm:px-6 lg:px-8">
          <h2 className="text-3xl font-extrabold text-white sm:text-4xl">
            <span className="block">Ready to get started?</span>
            <span className="block">Start your free trial today.</span>
          </h2>
          <p className="mt-4 text-lg leading-6 text-blue-200">
            Join thousands of companies already using YourVideoAgent to improve their hiring process.
          </p>
          <form onSubmit={handleSignup} className="mt-8 sm:flex justify-center">
            <label htmlFor="email-address" className="sr-only">
              Email address
            </label>
            <input
              id="email-address"
              name="email"
              type="email"
              autoComplete="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full px-5 py-3 border border-transparent placeholder-gray-500 focus:ring-2 focus:ring-offset-2 focus:ring-offset-blue-600 focus:ring-white focus:border-white sm:max-w-xs rounded-md"
              placeholder="Enter your email"
            />
            <div className="mt-3 rounded-md shadow sm:mt-0 sm:ml-3 sm:flex-shrink-0">
              <button
                type="submit"
                disabled={isSigningUp}
                className="w-full flex items-center justify-center px-5 py-3 border border-transparent text-base font-medium rounded-md text-blue-600 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-blue-600 focus:ring-white disabled:opacity-50"
              >
                {isSigningUp ? 'Signing up...' : 'Get Started'}
              </button>
            </div>
          </form>
        </div>
      </section>

      {/* Footer */}
      <footer className="bg-white">
        <div className="max-w-7xl mx-auto py-12 px-4 sm:px-6 md:flex md:items-center md:justify-between lg:px-8">
          <div className="flex justify-center space-x-6 md:order-2">
            <a href="#" className="text-gray-400 hover:text-gray-500">
              <span className="sr-only">Twitter</span>
              <svg className="h-6 w-6" fill="currentColor" viewBox="0 0 24 24">
                <path d="M8.29 20.251c7.547 0 11.675-6.253 11.675-11.675 0-.178 0-.355-.012-.53A8.348 8.348 0 0022 5.92a8.19 8.19 0 01-2.357.646 4.118 4.118 0 001.804-2.27 8.224 8.224 0 01-2.605.996 4.107 4.107 0 00-6.993 3.743 11.65 11.65 0 01-8.457-4.287 4.106 4.106 0 001.27 5.477A4.072 4.072 0 012.8 9.713v.052a4.105 4.105 0 003.292 4.022 4.095 4.095 0 01-1.853.07 4.108 4.108 0 003.834 2.85A8.233 8.233 0 012 18.407a11.616 11.616 0 006.29 1.84" />
              </svg>
            </a>
            <a href="#" className="text-gray-400 hover:text-gray-500">
              <span className="sr-only">GitHub</span>
              <svg className="h-6 w-6" fill="currentColor" viewBox="0 0 24 24">
                <path fillRule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" clipRule="evenodd" />
              </svg>
            </a>
          </div>
          <div className="mt-8 md:mt-0 md:order-1">
            <p className="text-center text-base text-gray-400">
              &copy; 2025 YourVideoAgent. All rights reserved.
            </p>
          </div>
        </div>
      </footer>
    </div>
  );
};
