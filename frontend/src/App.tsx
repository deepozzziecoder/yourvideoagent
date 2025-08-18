import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';

// Import pages
import DashboardPage from './pages/DashboardPage';
import ReportsPage from './pages/ReportsPage';
import InterviewPage from './pages/InterviewPage';
import SettingsPage from './pages/SettingsPage';
import AdminDashboardPage from './pages/AdminDashboardPage';
import BotsPage from './pages/BotsPage';
import APIKeysPage from './pages/APIKeysPage';
import { SuperAdminDashboard } from './components/admin/SuperAdminDashboard';
import { LandingPage } from './components/LandingPage';
import { PublicLandingPage } from './components/PublicLandingPage';
import { AuthPage } from './components/auth/AuthPage';
import { RegistrationFlow } from './components/auth/RegistrationFlow';
import { ForgotPasswordPage } from './pages/ForgotPasswordPage';
import { ResetPasswordPage } from './pages/ResetPasswordPage';
import PrivacyPolicyPage from './pages/PrivacyPolicyPage';
import TermsOfServicePage from './pages/TermsOfServicePage';
import SitemapPage from './pages/SitemapPage';
import EmailSetupHelpPage from './pages/EmailSetupHelpPage';
import { ProtectedRoute } from './components/ProtectedRoute';
import { SuperAdminRoute } from './components/SuperAdminRoute';
import SessionDetails from './components/SessionDetails';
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
                  <Route path="/signup" element={<RegistrationFlow />} />
                  <Route path="/forgot-password" element={<ForgotPasswordPage />} />
                  <Route path="/reset-password/:token" element={<ResetPasswordPage />} />
                  <Route path="/pricing" element={<PricingPage />} />
                  <Route path="/privacy" element={<PrivacyPolicyPage />} />
                  <Route path="/terms" element={<TermsOfServicePage />} />
                  <Route path="/sitemap" element={<SitemapPage />} />
                  <Route path="/email-setup-help" element={<EmailSetupHelpPage />} />
                  
                  {/* Protected routes with layout */}
                  <Route path="/dashboard" element={
                    <ProtectedRoute>
                      <Layout />
                    </ProtectedRoute>
                  }>
                    <Route index element={<DashboardPage />} />
                    <Route path="interviews" element={<DashboardPage />} />
                    <Route path="session/:sessionId" element={<SessionDetails />} />
                    <Route path="reports" element={<ReportsPage />} />
                    <Route path="settings" element={<SettingsPage />} />
                    <Route path="bots" element={<BotsPage />} />
                    <Route path="bot-config" element={<BotsPage />} />
                    <Route path="bot-management" element={<BotsPage />} />
                    <Route path="api-keys" element={<APIKeysPage />} />
                    <Route path="billing" element={<BillingPage />} />
                    <Route path="admin" element={<AdminDashboardPage />} />
                    <Route path="super-admin" element={
                      <SuperAdminRoute>
                        <SuperAdminDashboard />
                      </SuperAdminRoute>
                    } />
                  </Route>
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
