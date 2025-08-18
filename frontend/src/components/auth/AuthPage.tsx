import React, { useState, useEffect } from 'react';
import { useNavigate, useLocation, Link } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { useBranding } from '../../contexts/BrandingContext';

export const AuthPage: React.FC = () => {
  const { login, isLoading, user } = useAuth();
  const { branding } = useBranding();
  const navigate = useNavigate();
  const location = useLocation();
  
  // Check if this is signup page based on URL
  const isSignupPage = location.pathname === '/signup';
  const [isRegisterMode, setIsRegisterMode] = useState(isSignupPage);
  
  // Get email from navigation state
  const prefilledEmail = location.state?.email;
  
  const [formData, setFormData] = useState({
    email: prefilledEmail || '',
    password: '',
    fullName: '',
    confirmPassword: '',
    organizationName: '',
    organizationDomain: '',
  });
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  // Redirect if already authenticated
  useEffect(() => {
    if (user) {
      const from = location.state?.from?.pathname || '/dashboard';
      navigate(from, { replace: true });
    }
  }, [user, navigate, location]);

  // Update register mode when URL changes
  useEffect(() => {
    setIsRegisterMode(location.pathname === '/signup');
  }, [location.pathname]);

  // Update form data when prefilledEmail changes
  useEffect(() => {
    if (prefilledEmail) {
      setFormData(prev => ({ ...prev, email: prefilledEmail }));
    }
  }, [prefilledEmail]);

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    setError(''); // Clear error when user types
  };

  const validateForm = () => {
    if (!formData.email || !formData.password) {
      setError('Email and password are required');
      return false;
    }

    if (isRegisterMode) {
      if (!formData.fullName) {
        setError('Full name is required');
        return false;
      }
      if (!formData.organizationName) {
        setError('Organization name is required');
        return false;
      }
      if (!formData.organizationDomain) {
        setError('Organization domain is required');
        return false;
      }
      // Validate domain format (simple check)
      if (!/^[a-zA-Z0-9-]+$/.test(formData.organizationDomain)) {
        setError('Organization domain can only contain letters, numbers, and hyphens');
        return false;
      }
      if (formData.password !== formData.confirmPassword) {
        setError('Passwords do not match');
        return false;
      }
      if (formData.password.length < 8) {
        setError('Password must be at least 8 characters long');
        return false;
      }
    }

    return true;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) return;

    setIsSubmitting(true);
    setError('');

    try {
      if (isRegisterMode) {
        // For now, redirect to the full registration flow
        // This simple form doesn't collect enough information for the new registration API
        navigate('/signup');
        return;
      } else {
        await login(formData.email, formData.password);
      }
      
      // Navigation will be handled by useEffect when user state changes
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred');
    } finally {
      setIsSubmitting(false);
    }
  };

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div>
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
          <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
            {isRegisterMode ? 'Create your account' : 'Sign in to your account'}
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            {isRegisterMode ? 'Join' : 'Access'} {branding?.platformName || 'YourVideoAgent'}
          </p>
          <p className="mt-2 text-center text-sm text-gray-600">
            Or{' '}
            <Link 
              to="/" 
              className="font-medium text-indigo-600 hover:text-indigo-500"
              style={{ color: branding?.brandColors?.primary || '#3b82f6' }}
            >
              return to homepage
            </Link>
          </p>
        </div>
        
        <form className="mt-8 space-y-6" onSubmit={handleSubmit}>
          <div className="rounded-md shadow-sm -space-y-px">
            {isRegisterMode && (
              <>
                <div>
                  <label htmlFor="fullName" className="sr-only">
                    Full Name
                  </label>
                  <input
                    id="fullName"
                    name="fullName"
                    type="text"
                    required={isRegisterMode}
                    className="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-t-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
                    placeholder="Full Name"
                    value={formData.fullName}
                    onChange={handleInputChange}
                  />
                </div>
                
                <div>
                  <label htmlFor="organizationName" className="sr-only">
                    Organization Name
                  </label>
                  <input
                    id="organizationName"
                    name="organizationName"
                    type="text"
                    required={isRegisterMode}
                    className="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
                    placeholder="Organization Name"
                    value={formData.organizationName}
                    onChange={handleInputChange}
                  />
                </div>
                
                <div>
                  <label htmlFor="organizationDomain" className="sr-only">
                    Organization Domain
                  </label>
                  <input
                    id="organizationDomain"
                    name="organizationDomain"
                    type="text"
                    required={isRegisterMode}
                    className="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
                    placeholder="Organization Domain (e.g., company-name)"
                    value={formData.organizationDomain}
                    onChange={handleInputChange}
                  />
                  <p className="text-xs text-gray-500 mt-1 px-3">
                    This will be used for your custom URL: {formData.organizationDomain || 'company-name'}.yourvideoagent.com
                  </p>
                </div>
              </>
            )}
            
            <div>
              <label htmlFor="email" className="sr-only">
                Email address
              </label>
              <input
                id="email"
                name="email"
                type="email"
                autoComplete="email"
                required
                className={`appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 ${!isRegisterMode ? 'rounded-t-md' : ''} focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm`}
                placeholder="Email address"
                value={formData.email}
                onChange={handleInputChange}
              />
            </div>
            
            <div>
              <label htmlFor="password" className="sr-only">
                Password
              </label>
              <input
                id="password"
                name="password"
                type="password"
                autoComplete="current-password"
                required
                className={`appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 ${!isRegisterMode ? 'rounded-b-md' : ''} focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm`}
                placeholder="Password"
                value={formData.password}
                onChange={handleInputChange}
              />
            </div>

            {isRegisterMode && (
              <div>
                <label htmlFor="confirmPassword" className="sr-only">
                  Confirm Password
                </label>
                <input
                  id="confirmPassword"
                  name="confirmPassword"
                  type="password"
                  required={isRegisterMode}
                  className="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-b-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
                  placeholder="Confirm Password"
                  value={formData.confirmPassword}
                  onChange={handleInputChange}
                />
              </div>
            )}
          </div>

          {error && (
            <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded relative">
              {error}
            </div>
          )}

          <div>
            <button
              type="submit"
              disabled={isSubmitting}
              className="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
              style={{ 
                backgroundColor: branding?.brandColors?.primary || '#3b82f6'
              }}
            >
              {isSubmitting ? (
                <div className="animate-spin rounded-full h-5 w-5 border-b-2 border-white"></div>
              ) : (
                isRegisterMode ? 'Create Account' : 'Sign In'
              )}
            </button>
          </div>

          {!isRegisterMode && (
            <div className="text-center">
              <Link
                to="/forgot-password"
                className="text-indigo-600 hover:text-indigo-500 text-sm"
                style={{ color: branding?.brandColors?.primary || '#3b82f6' }}
              >
                Forgot your password?
              </Link>
            </div>
          )}

          <div className="text-center">
            <Link
              to={isRegisterMode ? '/login' : '/signup'}
              className="text-indigo-600 hover:text-indigo-500 text-sm"
              style={{ color: branding?.brandColors?.primary || '#3b82f6' }}
            >
              {isRegisterMode 
                ? 'Already have an account? Sign in' 
                : "Don't have an account? Sign up"
              }
            </Link>
          </div>
        </form>
      </div>
    </div>
  );
};
