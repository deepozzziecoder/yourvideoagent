import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { useApiClient } from '../services/apiClient';
import DemoModal from './DemoModal';

interface PricingPlan {
  name: string;
  price: string;
  originalPrice?: string;
  description: string;
  features: string[];
  recommended?: boolean;
  stripeId: string;
  credits: number | string;
}

const pricingPlans: PricingPlan[] = [
  {
    name: 'Starter Pack',
    price: '$20',
    description: 'Perfect for trying out our AI meeting analysis capabilities',
    features: [
      '5 sessions included',
      'Full AI insights',
      'Real-time transcription',
      'All specialized bots',
      'Email support',
      'No monthly commitment',
      'One-time purchase',
      'Test before subscribing'
    ],
    stripeId: 'price_1Rx6sBENIiMIEcZBl6uTFAab', // Starter pack price ID from Stripe
    credits: 5
  },
  {
    name: 'Starter',
    price: '$75',
    description: 'Perfect for small teams getting started with AI meeting analysis',
    features: [
      '50 sessions/month',
      'Basic AI insights',
      'Real-time transcription',
      '2 specialized bots',
      'Email support',
      '5GB storage',
      'Standard integrations',
      'Buy additional credits as needed'
    ],
    stripeId: 'price_1Rvsq4E0n991lkICx8pZhedG',
    credits: 50
  },
  {
    name: 'Professional',
    price: '$199',
    description: 'Advanced features for growing companies',
    features: [
      '250 sessions/month',
      'Real-time AI insights',
      'Live sentiment tracking',
      'Unlimited specialized bots',
      'Custom bot configurations',
      'Priority support',
      '50GB storage',
      'Team collaboration',
      'API access',
      'Bulk credit discounts'
    ],
    recommended: true,
    stripeId: 'price_1RvsqUE0n991lkIC4Q576ys2',
    credits: 250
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
  const { tokens } = useAuth();
  const apiClient = useApiClient();
  const [email, setEmail] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [demoModal, setDemoModal] = useState<{
    isOpen: boolean;
    botType: 'interview' | 'sales' | 'support' | 'meeting';
  }>({ isOpen: false, botType: 'interview' });
  const navigate = useNavigate();

  const handleSignup = async (e: React.FormEvent) => {
    e.preventDefault();
    if (email) {
      navigate('/signup', { state: { email } });
    }
  };

  const handlePlanSelect = async (planId: string) => {
    try {
      setIsLoading(true);

      // Handle Enterprise "Contact Us" case (removed from plans but keeping logic for safety)
      if (planId === 'contact-sales') {
        // Open email client or redirect to contact form
        window.location.href = 'mailto:sales@yourvideoagent.com?subject=Enterprise%20Plan%20Inquiry&body=Hi%2C%20I%27m%20interested%20in%20learning%20more%20about%20the%20Enterprise%20plan.%20Please%20contact%20me%20to%20discuss%20pricing%20and%20features.';
        setIsLoading(false);
        return;
      }

      // Check if user is logged in
      if (!tokens) {
        // Redirect to signup with plan selection
        navigate('/signup', { state: { selectedPlan: planId } });
        return;
      }

      // Determine success URL based on plan type
      const successUrl = planId === 'price_1Rx6sBENIiMIEcZBl6uTFAab' 
        ? `${window.location.origin}/dashboard?starter=true`
        : `${window.location.origin}/dashboard?success=true`;

      // Create Stripe checkout session
      const response = await apiClient.post<{ url: string }>('/stripe/checkout-session', {
        priceId: planId,
        successUrl: successUrl,
        cancelUrl: `${window.location.origin}/pricing?cancelled=true`
      });

      // Redirect to Stripe checkout
      if (response.url) {
        window.location.href = response.url;
      }
    } catch (error) {
      console.error('Failed to create checkout session:', error);
      alert('Failed to start checkout. Please try again.');
    } finally {
      setIsLoading(false);
    }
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
              <span className="block text-blue-600">Real-Time Meeting Intelligence</span>
            </h1>
            <p className="mt-3 max-w-md mx-auto text-base text-gray-500 sm:text-lg md:mt-5 md:text-xl md:max-w-3xl">
              Transform your video meetings with live AI insights, specialized bots for every meeting type, and real-time 
              analysis that helps you make better decisions as conversations unfold. Perfect for interviews, sales calls, 
              team meetings, support calls, and more. Start with our $20 starter pack - 5 sessions to experience the full power of AI meeting intelligence.
            </p>
            <div className="mt-5 max-w-md mx-auto sm:flex sm:justify-center md:mt-8">
              <div className="rounded-md shadow">
                <Link
                  to="/signup"
                  className="w-full flex items-center justify-center px-8 py-3 border border-transparent text-base font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 md:py-4 md:text-lg md:px-10"
                >
                  Get $20 Starter Pack
                </Link>
              </div>
              <div className="mt-3 rounded-md shadow sm:mt-0 sm:ml-3">
                <button
                  onClick={() => setDemoModal({ isOpen: true, botType: 'interview' })}
                  className="w-full flex items-center justify-center px-8 py-3 border border-gray-300 text-base font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 hover:border-gray-400 transition-all duration-200 md:py-4 md:text-lg md:px-10"
                >
                  <svg className="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM9.555 7.168A1 1 0 008 8v4a1 1 0 001.555.832l3-2a1 1 0 000-1.664l-3-2z" clipRule="evenodd" />
                  </svg>
                  Watch Demo
                </button>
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
              Everything you need for intelligent video meetings
            </p>
            <p className="mt-4 max-w-2xl text-xl text-gray-500 lg:mx-auto">
              Our AI-powered platform provides real-time insights, specialized bots, and comprehensive meeting analysis 
              to help you make better decisions from every video call.
            </p>
          </div>

          <div className="mt-10">
            <div className="space-y-10 md:space-y-0 md:grid md:grid-cols-2 md:gap-x-8 md:gap-y-10">
              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">⚡</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Real-Time Insights</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Get live AI analysis as your meeting unfolds - track sentiment, engagement levels, key topics, 
                    and red flags in real-time with configurable alerts.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">�</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Specialized AI Bots</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Deploy purpose-built bots for interviews, sales calls, customer support, or team meetings. 
                    Each bot is optimized for specific use cases and analysis goals.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🎙️</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Real-time Transcription</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Get accurate, real-time transcription with speaker identification, timestamps, and live streaming 
                    that feeds directly into our AI analysis pipeline.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">🧠</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Intelligent Alerts</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Receive actionable alerts during meetings when AI detects low engagement, missed opportunities, 
                    or important conversation patterns that need attention.
                  </p>
                </div>
              </div>

              <div className="relative">
                <div className="absolute flex items-center justify-center h-12 w-12 rounded-md bg-blue-500 text-white">
                  <span className="text-xl">�</span>
                </div>
                <div className="ml-16">
                  <h3 className="text-lg leading-6 font-medium text-gray-900">Multi-Bot Management</h3>
                  <p className="mt-2 text-base text-gray-500">
                    Manage multiple specialized bots from a single dashboard. Configure each bot's analysis goals, 
                    insight frequency, and alert triggers to match your specific needs.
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
                    Customize the platform with your brand and offer AI meeting analysis services to your clients 
                    with full multi-tenant support and branded experiences.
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
                <h3 className="mt-4 text-lg font-medium text-gray-900">Configure Your Bot</h3>
                <p className="mt-2 text-base text-gray-500">
                  Choose from specialized bot templates (Interview, Sales, Support, Meeting) and configure 
                  real-time insights, analysis frequency, and alert triggers.
                </p>
              </div>

              <div className="text-center">
                <div className="flex items-center justify-center h-16 w-16 rounded-full bg-blue-100 text-blue-600 mx-auto text-2xl font-bold">
                  2
                </div>
                <h3 className="mt-4 text-lg font-medium text-gray-900">AI Bot Joins & Analyzes</h3>
                <p className="mt-2 text-base text-gray-500">
                  Your specialized AI bot automatically joins the video call and starts real-time transcription, 
                  analysis, and insight generation based on your configured goals.
                </p>
              </div>

              <div className="text-center">
                <div className="flex items-center justify-center h-16 w-16 rounded-full bg-blue-100 text-blue-600 mx-auto text-2xl font-bold">
                  3
                </div>
                <h3 className="mt-4 text-lg font-medium text-gray-900">Live Insights & Reports</h3>
                <p className="mt-2 text-base text-gray-500">
                  View real-time insights as your meeting progresses, receive actionable alerts, and get 
                  comprehensive analysis immediately after the session ends.
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Real-Time Insights Showcase */}
      <section className="py-12 bg-gradient-to-r from-blue-50 to-indigo-100">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="lg:text-center">
            <h2 className="text-base text-blue-600 font-semibold tracking-wide uppercase">Live Intelligence</h2>
            <p className="mt-2 text-3xl leading-8 font-extrabold tracking-tight text-gray-900 sm:text-4xl">
              Real-Time Insights That Make a Difference
            </p>
            <p className="mt-4 max-w-2xl text-xl text-gray-600 lg:mx-auto">
              Don't wait until after the meeting to know what matters. Our AI analyzes conversations in real-time 
              and provides actionable insights as they happen.
            </p>
          </div>

          <div className="mt-12 lg:grid lg:grid-cols-2 lg:gap-8 lg:items-center">
            <div>
              <h3 className="text-2xl font-bold text-gray-900 sm:text-3xl">
                See the conversation unfold with AI insights
              </h3>
              <p className="mt-3 text-lg text-gray-600">
                Our real-time analysis engine processes speech patterns, sentiment, engagement levels, and conversation flow 
                to give you live insights that help you navigate meetings more effectively.
              </p>

              <div className="mt-8 space-y-4">
                <div className="flex items-start">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-green-500 text-white text-sm font-bold">
                      ⚡
                    </div>
                  </div>
                  <div className="ml-3">
                    <h4 className="text-lg font-medium text-gray-900">Live Sentiment Tracking</h4>
                    <p className="mt-1 text-base text-gray-600">
                      Monitor conversation tone and emotional indicators in real-time to adjust your approach dynamically.
                    </p>
                  </div>
                </div>

                <div className="flex items-start">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-yellow-500 text-white text-sm font-bold">
                      🎯
                    </div>
                  </div>
                  <div className="ml-3">
                    <h4 className="text-lg font-medium text-gray-900">Engagement Alerts</h4>
                    <p className="mt-1 text-base text-gray-600">
                      Get notified when participation drops or when someone seems disengaged, so you can re-engage them.
                    </p>
                  </div>
                </div>

                <div className="flex items-start">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-red-500 text-white text-sm font-bold">
                      🚨
                    </div>
                  </div>
                  <div className="ml-3">
                    <h4 className="text-lg font-medium text-gray-900">Smart Opportunity Detection</h4>
                    <p className="mt-1 text-base text-gray-600">
                      AI identifies missed opportunities, follow-up moments, and key decision points as they happen.
                    </p>
                  </div>
                </div>
              </div>
            </div>

            <div className="mt-10 lg:mt-0">
              <div className="bg-white rounded-lg shadow-xl p-6">
                <div className="flex items-center justify-between mb-4">
                  <h4 className="text-lg font-semibold text-gray-900">Live Insights Panel</h4>
                  <span className="flex items-center text-sm text-green-600">
                    <span className="w-2 h-2 bg-green-500 rounded-full mr-2 animate-pulse"></span>
                    Live
                  </span>
                </div>
                
                <div className="space-y-3">
                  <div className="bg-yellow-50 border-l-4 border-yellow-400 p-3">
                    <div className="flex items-center">
                      <span className="text-yellow-600 font-medium text-sm">⚠️ Engagement Alert</span>
                      <span className="ml-auto text-xs text-gray-500">2s ago</span>
                    </div>
                    <p className="text-sm text-gray-700 mt-1">Participant seems less engaged. Consider asking a direct question.</p>
                  </div>
                  
                  <div className="bg-green-50 border-l-4 border-green-400 p-3">
                    <div className="flex items-center">
                      <span className="text-green-600 font-medium text-sm">✅ Positive Sentiment</span>
                      <span className="ml-auto text-xs text-gray-500">15s ago</span>
                    </div>
                    <p className="text-sm text-gray-700 mt-1">Great rapport building! Conversation tone is very positive.</p>
                  </div>
                  
                  <div className="bg-blue-50 border-l-4 border-blue-400 p-3">
                    <div className="flex items-center">
                      <span className="text-blue-600 font-medium text-sm">💡 Key Topic</span>
                      <span className="ml-auto text-xs text-gray-500">32s ago</span>
                    </div>
                    <p className="text-sm text-gray-700 mt-1">Important discussion about project timelines. Consider follow-up.</p>
                  </div>
                </div>
                
                <div className="mt-4 pt-4 border-t border-gray-200">
                  <div className="text-sm text-gray-600">
                    <div className="flex justify-between">
                      <span>Speaking time balance:</span>
                      <span className="font-medium">65% / 35%</span>
                    </div>
                    <div className="flex justify-between mt-1">
                      <span>Overall sentiment:</span>
                      <span className="font-medium text-green-600">Positive</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Multi-Bot Management Section */}
      <section className="py-12 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="lg:text-center">
            <h2 className="text-base text-blue-600 font-semibold tracking-wide uppercase">Specialized Bots</h2>
            <p className="mt-2 text-3xl leading-8 font-extrabold tracking-tight text-gray-900 sm:text-4xl">
              Purpose-Built AI for Every Meeting Type
            </p>
            <p className="mt-4 max-w-2xl text-xl text-gray-500 lg:mx-auto">
              Deploy specialized AI bots optimized for different meeting types. Each bot comes with pre-configured 
              analysis goals and can be customized for your specific needs.
            </p>
            <div className="mt-6">
              <span className="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800">
                👆 Click "See Demo" on any bot to watch it in action
              </span>
            </div>
          </div>

          <div className="mt-12 grid grid-cols-1 gap-8 md:grid-cols-2 lg:grid-cols-4">
            <div className="bg-gray-50 rounded-lg p-6 text-center hover:shadow-lg transition-all duration-300 border-2 border-transparent hover:border-blue-200">
              <div className="w-12 h-12 bg-blue-500 rounded-lg flex items-center justify-center mx-auto mb-4">
                <span className="text-white text-xl">💼</span>
              </div>
              <h3 className="text-lg font-medium text-gray-900 mb-2">Interview Bot</h3>
              <p className="text-sm text-gray-600 mb-4">
                Optimized for candidate evaluation, skill assessment, and cultural fit analysis.
              </p>
              <div className="space-y-2 text-xs text-gray-500 mb-4">
                <div>• Candidate evaluation metrics</div>
                <div>• Skills assessment tracking</div>
                <div>• Bias detection alerts</div>
                <div>• Interview quality scoring</div>
              </div>
              <button
                onClick={() => setDemoModal({ isOpen: true, botType: 'interview' })}
                className="w-full bg-blue-600 text-white py-2 px-4 rounded-lg hover:bg-blue-700 transition-colors font-medium text-sm"
              >
                🎬 See Demo
              </button>
            </div>

            <div className="bg-gray-50 rounded-lg p-6 text-center hover:shadow-lg transition-all duration-300 border-2 border-transparent hover:border-green-200">
              <div className="w-12 h-12 bg-green-500 rounded-lg flex items-center justify-center mx-auto mb-4">
                <span className="text-white text-xl">💰</span>
              </div>
              <h3 className="text-lg font-medium text-gray-900 mb-2">Sales Bot</h3>
              <p className="text-sm text-gray-600 mb-4">
                Focused on deal progression, objection handling, and closing opportunities.
              </p>
              <div className="space-y-2 text-xs text-gray-500 mb-4">
                <div>• Buying signal detection</div>
                <div>• Objection identification</div>
                <div>• Next steps tracking</div>
                <div>• Closing opportunity alerts</div>
              </div>
              <button
                onClick={() => setDemoModal({ isOpen: true, botType: 'sales' })}
                className="w-full bg-green-600 text-white py-2 px-4 rounded-lg hover:bg-green-700 transition-colors font-medium text-sm"
              >
                🎬 See Demo
              </button>
            </div>

            <div className="bg-gray-50 rounded-lg p-6 text-center hover:shadow-lg transition-all duration-300 border-2 border-transparent hover:border-yellow-200">
              <div className="w-12 h-12 bg-yellow-500 rounded-lg flex items-center justify-center mx-auto mb-4">
                <span className="text-white text-xl">🛠️</span>
              </div>
              <h3 className="text-lg font-medium text-gray-900 mb-2">Support Bot</h3>
              <p className="text-sm text-gray-600 mb-4">
                Designed for customer satisfaction, issue resolution, and support quality.
              </p>
              <div className="space-y-2 text-xs text-gray-500 mb-4">
                <div>• Issue categorization</div>
                <div>• Resolution effectiveness</div>
                <div>• Customer satisfaction tracking</div>
                <div>• Escalation recommendations</div>
              </div>
              <button
                onClick={() => setDemoModal({ isOpen: true, botType: 'support' })}
                className="w-full bg-yellow-600 text-white py-2 px-4 rounded-lg hover:bg-yellow-700 transition-colors font-medium text-sm"
              >
                🎬 See Demo
              </button>
            </div>

            <div className="bg-gray-50 rounded-lg p-6 text-center hover:shadow-lg transition-all duration-300 border-2 border-transparent hover:border-purple-200">
              <div className="w-12 h-12 bg-purple-500 rounded-lg flex items-center justify-center mx-auto mb-4">
                <span className="text-white text-xl">👥</span>
              </div>
              <h3 className="text-lg font-medium text-gray-900 mb-2">Meeting Bot</h3>
              <p className="text-sm text-gray-600 mb-4">
                General purpose bot for team meetings, planning sessions, and collaboration.
              </p>
              <div className="space-y-2 text-xs text-gray-500 mb-4">
                <div>• Action items extraction</div>
                <div>• Decision point tracking</div>
                <div>• Participation balance</div>
                <div>• Meeting effectiveness</div>
              </div>
              <button
                onClick={() => setDemoModal({ isOpen: true, botType: 'meeting' })}
                className="w-full bg-purple-600 text-white py-2 px-4 rounded-lg hover:bg-purple-700 transition-colors font-medium text-sm"
              >
                🎬 See Demo
              </button>
            </div>
          </div>

          <div className="mt-8 text-center">
            <p className="text-sm text-gray-600 mb-4">
              Each bot can be customized with your specific analysis goals, insight frequency, and alert triggers.
            </p>
            <Link
              to="/signup"
              className="inline-flex items-center px-6 py-3 border border-transparent text-base font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700"
            >
              Get $20 Starter Pack
              <span className="ml-2">→</span>
            </Link>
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
              Start with our $20 starter pack. Upgrade anytime.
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
                            {plan.price === 'Custom' ? (
                              <span className="px-3 text-5xl font-extrabold text-gray-900">
                                Custom
                              </span>
                            ) : (
                              <>
                                <span className="px-3 flex items-start text-6xl tracking-tight text-gray-900">
                                  <span className="mt-2 mr-2 text-4xl font-medium">$</span>
                                  <span className="font-extrabold">
                                    {plan.price.replace('$', '')}
                                  </span>
                                </span>
                                {plan.name !== 'Starter Pack' && (
                                  <span className="text-xl font-medium text-gray-500">/month</span>
                                )}
                                {plan.name === 'Starter Pack' && (
                                  <span className="text-xl font-medium text-gray-500">one-time</span>
                                )}
                              </>
                            )}
                          </div>
                          <div className="mt-2 text-center">
                            <span className="text-lg font-semibold text-blue-600">
                              {plan.credits === 'Unlimited' ? 'Unlimited sessions' : `${plan.credits} session credits included`}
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
                              disabled={isLoading}
                              className={`block w-full text-center rounded-lg border border-transparent px-6 py-3 text-base font-medium ${
                                plan.stripeId === 'contact-sales'
                                  ? 'bg-purple-600 text-white hover:bg-purple-700 disabled:bg-purple-400'
                                  : plan.name === 'Starter Pack'
                                  ? 'bg-green-600 text-white hover:bg-green-700 disabled:bg-green-400'
                                  : plan.recommended
                                  ? 'bg-blue-600 text-white hover:bg-blue-700 disabled:bg-blue-400'
                                  : 'bg-gray-800 text-white hover:bg-gray-900 disabled:bg-gray-600'
                              } disabled:cursor-not-allowed`}
                            >
                              {isLoading ? 'Processing...' : 
                               plan.stripeId === 'contact-sales' ? 'Contact Sales' : 
                               plan.name === 'Starter Pack' ? 'Buy Starter Pack' :
                               'Start Subscription'}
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
            <span className="block">Get our $20 starter pack today.</span>
          </h2>
          <p className="mt-4 text-lg leading-6 text-blue-200">
            Join thousands of companies already using YourVideoAgent to transform their meetings with real-time AI insights and specialized bots. Start with 5 sessions for just $20.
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
              className="w-full px-5 py-3 border-2 border-white placeholder-white focus:ring-2 focus:ring-offset-2 focus:ring-offset-blue-600 focus:ring-white focus:border-white sm:max-w-xs rounded-md font-black text-gray-900"
              placeholder="Enter your email"
            />
            <div className="mt-3 rounded-md shadow sm:mt-0 sm:ml-3 sm:flex-shrink-0">
              <button
                type="submit"
                disabled={isLoading}
                className="w-full flex items-center justify-center px-5 py-3 border border-transparent text-base font-medium rounded-md text-blue-600 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-blue-600 focus:ring-white disabled:opacity-50"
              >
                {isLoading ? 'Getting Started...' : 'Get Started'}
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
            <div className="flex flex-col items-center md:items-start space-y-2">
              <p className="text-center md:text-left text-base text-gray-400">
                &copy; 2025 YourVideoAgent. All rights reserved.
              </p>
              <div className="flex space-x-6">
                <a href="/privacy" className="text-sm text-gray-400 hover:text-gray-500">
                  Privacy Policy
                </a>
                <a href="/terms" className="text-sm text-gray-400 hover:text-gray-500">
                  Terms of Service
                </a>
                <a href="/sitemap" className="text-sm text-gray-400 hover:text-gray-500">
                  Sitemap
                </a>
              </div>
            </div>
          </div>
        </div>
      </footer>

      {/* Demo Modal */}
      <DemoModal
        isOpen={demoModal.isOpen}
        onClose={() => setDemoModal({ ...demoModal, isOpen: false })}
        botType={demoModal.botType}
      />
    </div>
  );
};
