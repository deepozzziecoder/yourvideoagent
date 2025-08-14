import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';

// Import pages
import DashboardPage from './pages/DashboardPage';
import InterviewPage from './pages/InterviewPage';
import SettingsPage from './pages/SettingsPage';
import AdminDashboardPage from './pages/AdminDashboardPage';
import BotConfigurationPage from './pages/BotConfigurationPage';
import { SuperAdminDashboard } from './components/admin/SuperAdminDashboard';
import { LandingPage } from './components/LandingPage';
import { PublicLandingPage } from './components/PublicLandingPage';
import { AuthPage } from './components/auth/AuthPage';
import { ProtectedRoute } from './components/ProtectedRoute';
import PricingPage from './pages/PricingPage';
import BillingPage from './pages/BillingPage';
import Layout from './components/Layout';

// Import contexts
import { BrandingProvider } from './contexts/BrandingContext';
import { AuthProvider } from './contexts/AuthContext';
import { StripeProvider } from './contexts/StripeContext';

// Create query client
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
      staleTime: 5 * 60 * 1000, // 5 minutes
    },
  },
});

function App() {
  // You should get this from your environment variables
  const stripePublishableKey = import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY || 'pk_test_...';

  return (
    <QueryClientProvider client={queryClient}>
      <StripeProvider publishableKey={stripePublishableKey}>
        <AuthProvider>
          <BrandingProvider>
            <Router>
              <div className="min-h-screen bg-gray-50">
                <Routes>
                  {/* Public routes */}
                  <Route path="/" element={<PublicLandingPage />} />
                  <Route path="/landing" element={<LandingPage />} />
                  <Route path="/login" element={<AuthPage />} />
                  <Route path="/signup" element={<AuthPage />} />
                  <Route path="/pricing" element={<PricingPage />} />
                  
                  {/* Protected routes with layout */}
                  <Route path="/dashboard" element={
                    <ProtectedRoute>
                      <Layout />
                    </ProtectedRoute>
                  }>
                    <Route index element={<DashboardPage />} />
                    <Route path="interviews" element={<DashboardPage />} />
                    <Route path="reports" element={<DashboardPage />} />
                    <Route path="settings" element={<SettingsPage />} />
                    <Route path="bot-config" element={<BotConfigurationPage />} />
                    <Route path="billing" element={<BillingPage />} />
                    <Route path="admin" element={<AdminDashboardPage />} />
                    <Route path="super-admin" element={<SuperAdminDashboard />} />
                  </Route>
                  <Route path="/interview/new" element={
                    <ProtectedRoute>
                      <InterviewPage />
                    </ProtectedRoute>
                  } />
                  <Route path="/interview/:sessionId" element={
                    <ProtectedRoute>
                      <InterviewPage />
                    </ProtectedRoute>
                  } />
                </Routes>
              </div>
            </Router>
          </BrandingProvider>
        </AuthProvider>
      </StripeProvider>
      <ReactQueryDevtools initialIsOpen={false} />
    </QueryClientProvider>
  );
}

export default App;
