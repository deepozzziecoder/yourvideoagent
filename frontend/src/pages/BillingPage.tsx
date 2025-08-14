import React, { useState, useEffect } from 'react';
import { CreditCard, Clock, TrendingUp, Package } from 'lucide-react';

interface SubscriptionPlan {
  id: string;
  name: string;
  slug: string;
  description: string;
  monthly_price_cents: number;
  monthly_interview_credits: number;
  features: string[];
  is_featured: boolean;
}

interface CreditPackage {
  id: string;
  name: string;
  slug: string;
  description: string;
  credits_amount: number;
  price_cents: number;
  popular: boolean;
}

interface OrganizationCredits {
  organization_id: string;
  interview_credits: number;
  bonus_credits: number;
  credits_reset_date: string | null;
  subscription_status: string;
  plan_type: string;
}

interface CreditTransaction {
  id: string;
  transaction_type: string;
  amount: number;
  description: string;
  credits_balance_after: number;
  created_at: string;
}

const BillingPage: React.FC = () => {
  const [credits, setCredits] = useState<OrganizationCredits | null>(null);
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [creditPackages, setCreditPackages] = useState<CreditPackage[]>([]);
  const [transactions, setTransactions] = useState<CreditTransaction[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState<'overview' | 'plans' | 'credits' | 'history'>('overview');

  useEffect(() => {
    fetchBillingData();
  }, []);

  const fetchBillingData = async () => {
    try {
      const [creditsRes, plansRes, packagesRes, transactionsRes] = await Promise.all([
        fetch('/api/billing/credits'),
        fetch('/api/billing/plans'),
        fetch('/api/billing/credit-packages'),
        fetch('/api/billing/transactions?limit=10')
      ]);

      const [creditsData, plansData, packagesData, transactionsData] = await Promise.all([
        creditsRes.json(),
        plansRes.json(),
        packagesRes.json(),
        transactionsRes.json()
      ]);

      setCredits(creditsData);
      setPlans(plansData.plans);
      setCreditPackages(packagesData.packages);
      setTransactions(transactionsData.transactions);
    } catch (error) {
      console.error('Failed to fetch billing data:', error);
    } finally {
      setLoading(false);
    }
  };

  const formatPrice = (cents: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
    }).format(cents / 100);
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    });
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div className="md:flex md:items-center md:justify-between">
        <div className="flex-1 min-w-0">
          <h1 className="text-2xl font-bold leading-7 text-gray-900 sm:text-3xl sm:truncate">
            Billing & Credits
          </h1>
        </div>
      </div>

      {/* Navigation Tabs */}
      <div className="mt-6">
        <div className="border-b border-gray-200">
          <nav className="-mb-px flex space-x-8">
            {[
              { id: 'overview', name: 'Overview', icon: TrendingUp },
              { id: 'plans', name: 'Plans', icon: Package },
              { id: 'credits', name: 'Buy Credits', icon: CreditCard },
              { id: 'history', name: 'History', icon: Clock },
            ].map((tab) => {
              const Icon = tab.icon;
              return (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id as any)}
                  className={`${
                    activeTab === tab.id
                      ? 'border-blue-500 text-blue-600'
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                  } whitespace-nowrap py-2 px-1 border-b-2 font-medium text-sm flex items-center`}
                >
                  <Icon className="w-4 h-4 mr-2" />
                  {tab.name}
                </button>
              );
            })}
          </nav>
        </div>
      </div>

      {/* Tab Content */}
      <div className="mt-6">
        {activeTab === 'overview' && (
          <div className="space-y-6">
            {/* Current Credits */}
            {credits && (
              <div className="bg-white overflow-hidden shadow rounded-lg">
                <div className="p-6">
                  <div className="flex items-center">
                    <div className="flex-shrink-0">
                      <CreditCard className="h-8 w-8 text-blue-500" />
                    </div>
                    <div className="ml-5 w-0 flex-1">
                      <dl>
                        <dt className="text-sm font-medium text-gray-500 truncate">
                          Current Credits
                        </dt>
                        <dd className="flex items-baseline">
                          <div className="text-2xl font-semibold text-gray-900">
                            {credits.interview_credits}
                          </div>
                          {credits.bonus_credits > 0 && (
                            <div className="ml-2 text-sm font-medium text-green-600">
                              + {credits.bonus_credits} bonus
                            </div>
                          )}
                        </dd>
                      </dl>
                    </div>
                  </div>
                  <div className="mt-4">
                    <div className="text-sm text-gray-500">
                      Plan: <span className="font-medium capitalize">{credits.plan_type}</span>
                    </div>
                    {credits.credits_reset_date && (
                      <div className="text-sm text-gray-500">
                        Credits reset: {formatDate(credits.credits_reset_date)}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            )}

            {/* Recent Transactions */}
            <div className="bg-white shadow rounded-lg">
              <div className="px-6 py-4 border-b border-gray-200">
                <h3 className="text-lg leading-6 font-medium text-gray-900">
                  Recent Transactions
                </h3>
              </div>
              <div className="divide-y divide-gray-200">
                {transactions.slice(0, 5).map((transaction) => (
                  <div key={transaction.id} className="px-6 py-4">
                    <div className="flex items-center justify-between">
                      <div className="flex-1">
                        <p className="text-sm font-medium text-gray-900">
                          {transaction.description}
                        </p>
                        <p className="text-sm text-gray-500">
                          {formatDate(transaction.created_at)}
                        </p>
                      </div>
                      <div className="flex items-center">
                        <span
                          className={`text-sm font-medium ${
                            transaction.amount > 0 ? 'text-green-600' : 'text-red-600'
                          }`}
                        >
                          {transaction.amount > 0 ? '+' : ''}{transaction.amount} credits
                        </span>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {activeTab === 'plans' && (
          <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
            {plans.map((plan) => (
              <div
                key={plan.id}
                className={`rounded-lg shadow-lg overflow-hidden ${
                  plan.is_featured ? 'border-2 border-blue-500' : 'border border-gray-200'
                }`}
              >
                {plan.is_featured && (
                  <div className="bg-blue-500 text-white text-center py-2 text-sm font-semibold">
                    Most Popular
                  </div>
                )}
                <div className="p-6">
                  <h3 className="text-2xl font-semibold text-gray-900">{plan.name}</h3>
                  <div className="mt-4">
                    <span className="text-4xl font-bold text-gray-900">
                      {formatPrice(plan.monthly_price_cents)}
                    </span>
                    <span className="text-lg text-gray-500">/month</span>
                  </div>
                  <p className="mt-2 text-lg text-blue-600 font-semibold">
                    {plan.monthly_interview_credits} credits included
                  </p>
                  <p className="mt-4 text-gray-500">{plan.description}</p>
                  <ul className="mt-6 space-y-3">
                    {plan.features.map((feature) => (
                      <li key={feature} className="flex items-start">
                        <span className="text-green-500 mr-3">✓</span>
                        <span className="text-sm text-gray-600">{feature}</span>
                      </li>
                    ))}
                  </ul>
                  <button
                    className={`mt-8 w-full py-3 px-4 rounded-md font-medium text-white ${
                      plan.is_featured
                        ? 'bg-blue-600 hover:bg-blue-700'
                        : 'bg-gray-800 hover:bg-gray-900'
                    }`}
                  >
                    {credits?.plan_type === plan.slug ? 'Current Plan' : 'Select Plan'}
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}

        {activeTab === 'credits' && (
          <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
            {creditPackages.map((pkg) => (
              <div
                key={pkg.id}
                className={`rounded-lg shadow overflow-hidden ${
                  pkg.popular ? 'border-2 border-blue-500' : 'border border-gray-200'
                }`}
              >
                {pkg.popular && (
                  <div className="bg-blue-500 text-white text-center py-2 text-sm font-semibold">
                    Best Value
                  </div>
                )}
                <div className="p-6">
                  <h3 className="text-lg font-semibold text-gray-900">{pkg.name}</h3>
                  <div className="mt-2">
                    <span className="text-2xl font-bold text-gray-900">
                      {formatPrice(pkg.price_cents)}
                    </span>
                  </div>
                  <p className="text-sm text-gray-500 mt-1">
                    {pkg.credits_amount} credits
                  </p>
                  <p className="text-sm text-gray-600 mt-3">{pkg.description}</p>
                  <button
                    className={`mt-6 w-full py-2 px-4 rounded-md font-medium text-white ${
                      pkg.popular
                        ? 'bg-blue-600 hover:bg-blue-700'
                        : 'bg-gray-800 hover:bg-gray-900'
                    }`}
                  >
                    Purchase Credits
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}

        {activeTab === 'history' && (
          <div className="bg-white shadow rounded-lg overflow-hidden">
            <div className="px-6 py-4 border-b border-gray-200">
              <h3 className="text-lg leading-6 font-medium text-gray-900">
                Credit Transaction History
              </h3>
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
                      Credits
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Balance After
                    </th>
                  </tr>
                </thead>
                <tbody className="bg-white divide-y divide-gray-200">
                  {transactions.map((transaction) => (
                    <tr key={transaction.id}>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                        {formatDate(transaction.created_at)}
                      </td>
                      <td className="px-6 py-4 text-sm text-gray-900">
                        {transaction.description}
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm">
                        <span
                          className={`font-medium ${
                            transaction.amount > 0 ? 'text-green-600' : 'text-red-600'
                          }`}
                        >
                          {transaction.amount > 0 ? '+' : ''}{transaction.amount}
                        </span>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                        {transaction.credits_balance_after}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default BillingPage;
