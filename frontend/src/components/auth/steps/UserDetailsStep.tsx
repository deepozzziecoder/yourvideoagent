import React, { useState } from 'react';

interface RegistrationData {
  email: string;
  password: string;
  fullName: string;
  organizationName: string;
  organizationDomain: string;
}

interface UserDetailsStepProps {
  data: RegistrationData;
  onChange: (data: Partial<RegistrationData>) => void;
  onNext: () => void;
  onBack: () => void;
  error: string;
}

export const UserDetailsStep: React.FC<UserDetailsStepProps> = ({ 
  data, 
  onChange, 
  onNext, 
  onBack, 
  error 
}) => {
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
      <div className="text-center">
        <h2 className="text-3xl font-bold text-gray-900">Create Your Account</h2>
        <p className="mt-2 text-gray-600">Get started with your AI-powered interview platform</p>
      </div>

      {(error || validationError) && (
        <div className="bg-red-50 border-l-4 border-red-400 p-4 rounded-r-lg">
          <div className="flex">
            <div className="flex-shrink-0">
              <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
            </div>
            <div className="ml-3">
              <p className="text-sm text-red-700">{error || validationError}</p>
            </div>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 gap-6">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              Full Name *
            </label>
            <input
              type="text"
              value={data.fullName}
              onChange={(e) => onChange({ fullName: e.target.value })}
              className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              placeholder="John Doe"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              Email Address *
            </label>
            <input
              type="email"
              value={data.email}
              onChange={(e) => onChange({ email: e.target.value })}
              className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              placeholder="john@company.com"
            />
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              Password *
            </label>
            <input
              type="password"
              value={data.password}
              onChange={(e) => onChange({ password: e.target.value })}
              className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              placeholder="Minimum 8 characters"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              Confirm Password *
            </label>
            <input
              type="password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              placeholder="Confirm your password"
            />
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Organization Name *
          </label>
          <input
            type="text"
            value={data.organizationName}
            onChange={(e) => onChange({ organizationName: e.target.value })}
            className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
            placeholder="Your Company Name"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Organization Domain *
          </label>
          <div className="relative">
            <input
              type="text"
              value={data.organizationDomain}
              onChange={(e) => onChange({ organizationDomain: e.target.value })}
              className="w-full px-4 py-3 pr-48 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
              placeholder="company-name"
            />
            <div className="absolute inset-y-0 right-0 flex items-center pr-3 pointer-events-none">
              <span className="text-gray-500 text-sm">.yourvideoagent.com</span>
            </div>
          </div>
          <p className="text-xs text-gray-500 mt-2">
            Your team will access the platform at: <span className="font-medium">{data.organizationDomain || 'company-name'}.yourvideoagent.com</span>
          </p>
        </div>
      </div>

      <button
        onClick={handleNext}
        className="w-full bg-blue-600 text-white py-3 px-6 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 transition-all font-medium text-lg"
      >
        Continue to Plan Selection
      </button>

      <div className="text-center">
        <p className="text-sm text-gray-500">
          Already have an account?{' '}
          <button
            onClick={onBack}
            className="text-blue-600 hover:text-blue-700 font-medium"
          >
            Sign in here
          </button>
        </p>
      </div>
    </div>
  );
};
