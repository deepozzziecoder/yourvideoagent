import React, { useState } from 'react';
import { 
  Building, 
  Globe, 
  Palette, 
  Settings as SettingsIcon,
  Users,
  CreditCard,
  Upload,
  Eye,
  Save
} from 'lucide-react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiService } from '../../services/api';
import LoadingSpinner from '../common/LoadingSpinner';
import ErrorMessage from '../common/ErrorMessage';

interface OrganizationConfig {
  id: string;
  name: string;
  slug: string;
  domain?: string;
  status: string;
  plan: string;
  features: Record<string, boolean>;
  limits: Record<string, number>;
  branding: BrandingConfig;
}

interface BrandingConfig {
  platformName: string;
  platformTagline?: string;
  logoLightUrl?: string;
  logoDarkUrl?: string;
  faviconUrl?: string;
  brandColors: {
    primary: string;
    secondary: string;
    success: string;
    warning: string;
    error: string;
  };
  customCSS?: string;
  supportEmail?: string;
}

interface OrganizationSettingsProps {
  organizationId: string;
}

const OrganizationSettings: React.FC<OrganizationSettingsProps> = ({ organizationId }) => {
  const [activeTab, setActiveTab] = useState('general');
  const [unsavedChanges, setUnsavedChanges] = useState(false);
  const queryClient = useQueryClient();

  // Fetch organization data
  const { 
    data: organization = {
      id: '',
      name: 'Loading...',
      slug: '',
      status: 'active',
      plan: 'free',
      features: {},
      limits: {},
      branding: {
        platformName: '',
        brandColors: {
          primary: '#3b82f6',
          secondary: '#64748b',
          success: '#22c55e',
          warning: '#f59e0b',
          error: '#ef4444'
        },
        themeConfig: {}
      }
    } as OrganizationConfig, 
    isLoading, 
    error 
  } = useQuery({
    queryKey: ['organization', organizationId],
    queryFn: () => apiService.get<OrganizationConfig>(`/organizations/${organizationId}`),
  });

  // Update organization mutation
  const updateMutation = useMutation({
    mutationFn: (data: Partial<OrganizationConfig>) => 
      apiService.put(`/organizations/${organizationId}`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['organization', organizationId] });
      setUnsavedChanges(false);
    },
  });

  const tabs = [
    { id: 'general', name: 'General', icon: SettingsIcon },
    { id: 'branding', name: 'Branding', icon: Palette },
    { id: 'domain', name: 'Domain', icon: Globe },
    { id: 'features', name: 'Features', icon: Eye },
    { id: 'users', name: 'Users', icon: Users },
    { id: 'billing', name: 'Billing', icon: CreditCard },
  ];

  if (isLoading) {
    return (
      <div className="flex justify-center items-center h-64">
        <LoadingSpinner size="lg" />
      </div>
    );
  }

  if (error || !organization) {
    return (
      <ErrorMessage
        title="Organization not found"
        message="The organization you're looking for doesn't exist or you don't have permission to access it."
      />
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-center">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">{organization.name}</h1>
          <p className="text-gray-600">Manage organization settings and configuration</p>
        </div>
        
        <div className="flex items-center space-x-3">
          {unsavedChanges && (
            <span className="text-sm text-yellow-600 font-medium">Unsaved changes</span>
          )}
          <button
            onClick={() => updateMutation.mutate(organization)}
            disabled={!unsavedChanges || updateMutation.isPending}
            className="btn-primary"
          >
            <Save className="w-4 h-4 mr-2" />
            {updateMutation.isPending ? 'Saving...' : 'Save Changes'}
          </button>
        </div>
      </div>

      {/* Organization Status */}
      <div className="card">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <Building className="w-6 h-6 text-gray-400" />
            <div>
              <h3 className="text-lg font-medium text-gray-900">{organization.name}</h3>
              <p className="text-sm text-gray-500">
                Plan: {organization.plan} • Status: {organization.status}
              </p>
            </div>
          </div>
          <span className={`badge ${
            organization.status === 'active' ? 'badge-success' : 
            organization.status === 'trial' ? 'badge-warning' : 'badge-error'
          }`}>
            {organization.status}
          </span>
        </div>
      </div>

      {/* Tabs */}
      <div className="border-b border-gray-200">
        <nav className="-mb-px flex space-x-8">
          {tabs.map((tab) => {
            const Icon = tab.icon;
            return (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`py-2 px-1 border-b-2 font-medium text-sm flex items-center space-x-2 ${
                  activeTab === tab.id
                    ? 'border-primary-500 text-primary-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                <Icon className="w-4 h-4" />
                <span>{tab.name}</span>
              </button>
            );
          })}
        </nav>
      </div>

      {/* Tab Content */}
      <div className="mt-6">
        {activeTab === 'general' && (
          <GeneralTab 
            organization={organization} 
            onChange={(data) => {
              Object.assign(organization, data);
              setUnsavedChanges(true);
            }}
          />
        )}
        {activeTab === 'branding' && (
          <BrandingTab 
            branding={organization.branding} 
            onChange={(data) => {
              organization.branding = { ...organization.branding, ...data };
              setUnsavedChanges(true);
            }}
          />
        )}
        {activeTab === 'domain' && (
          <DomainTab 
            organization={organization} 
            onChange={(data) => {
              Object.assign(organization, data);
              setUnsavedChanges(true);
            }}
          />
        )}
        {activeTab === 'features' && (
          <FeaturesTab 
            features={organization.features} 
            limits={organization.limits}
            onChange={(features, limits) => {
              organization.features = features;
              organization.limits = limits;
              setUnsavedChanges(true);
            }}
          />
        )}
        {activeTab === 'users' && <UsersTab organizationId={organizationId} />}
        {activeTab === 'billing' && <BillingTab organization={organization} />}
      </div>
    </div>
  );
};

// General Tab Component
const GeneralTab: React.FC<{
  organization: OrganizationConfig;
  onChange: (data: Partial<OrganizationConfig>) => void;
}> = ({ organization, onChange }) => {
  return (
    <div className="space-y-6">
      <div className="card">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Basic Information</h3>
        
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Organization Name
            </label>
            <input
              type="text"
              value={organization.name}
              onChange={(e) => onChange({ name: e.target.value })}
              className="input"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Slug
            </label>
            <input
              type="text"
              value={organization.slug}
              onChange={(e) => onChange({ slug: e.target.value })}
              className="input"
              placeholder="company-name"
            />
            <p className="text-xs text-gray-500 mt-1">
              Used in URLs: {organization.slug}.yourvideoagent.com
            </p>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Plan
            </label>
            <select
              value={organization.plan}
              onChange={(e) => onChange({ plan: e.target.value })}
              className="input"
            >
              <option value="free">Free</option>
              <option value="pro">Pro</option>
              <option value="enterprise">Enterprise</option>
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Status
            </label>
            <select
              value={organization.status}
              onChange={(e) => onChange({ status: e.target.value })}
              className="input"
            >
              <option value="active">Active</option>
              <option value="trial">Trial</option>
              <option value="suspended">Suspended</option>
            </select>
          </div>
        </div>
      </div>
    </div>
  );
};

// Branding Tab Component
const BrandingTab: React.FC<{
  branding: BrandingConfig;
  onChange: (data: Partial<BrandingConfig>) => void;
}> = ({ branding, onChange }) => {
  const [logoPreview, setLogoPreview] = useState<string | null>(null);

  const handleFileUpload = async (file: File, type: 'logo' | 'favicon') => {
    // In a real app, you'd upload to your storage service
    const formData = new FormData();
    formData.append('file', file);
    formData.append('type', type);
    
    try {
      // const response = await apiService.post('/upload', formData);
      // For now, create a preview URL
      const previewUrl = URL.createObjectURL(file);
      setLogoPreview(previewUrl);
      
      if (type === 'logo') {
        onChange({ logoLightUrl: previewUrl });
      } else {
        onChange({ faviconUrl: previewUrl });
      }
    } catch (error) {
      console.error('Upload failed:', error);
    }
  };

  return (
    <div className="space-y-6">
      {/* Logo Upload */}
      <div className="card">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Logo & Branding</h3>
        
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Platform Name
            </label>
            <input
              type="text"
              value={branding.platformName}
              onChange={(e) => onChange({ platformName: e.target.value })}
              className="input"
              placeholder="Your Company Name"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Platform Tagline
            </label>
            <input
              type="text"
              value={branding.platformTagline || ''}
              onChange={(e) => onChange({ platformTagline: e.target.value })}
              className="input"
              placeholder="Your company tagline"
            />
          </div>
        </div>

        <div className="mt-6">
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Logo Upload
          </label>
          <div className="flex items-center space-x-6">
            <div className="flex-shrink-0">
              {(logoPreview || branding.logoLightUrl) ? (
                <img
                  src={logoPreview || branding.logoLightUrl}
                  alt="Logo preview"
                  className="h-12 w-auto"
                />
              ) : (
                <div className="h-12 w-20 bg-gray-200 rounded flex items-center justify-center">
                  <span className="text-gray-400 text-xs">No logo</span>
                </div>
              )}
            </div>
            <div>
              <input
                type="file"
                accept="image/*"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  if (file) handleFileUpload(file, 'logo');
                }}
                className="hidden"
                id="logo-upload"
              />
              <label
                htmlFor="logo-upload"
                className="btn-secondary cursor-pointer"
              >
                <Upload className="w-4 h-4 mr-2" />
                Upload Logo
              </label>
              <p className="text-xs text-gray-500 mt-1">
                PNG, JPG up to 2MB. Recommended: 200x50px
              </p>
            </div>
          </div>
        </div>
      </div>

      {/* Color Scheme */}
      <div className="card">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Color Scheme</h3>
        
        <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
          {Object.entries(branding.brandColors).map(([key, value]) => (
            <div key={key}>
              <label className="block text-sm font-medium text-gray-700 mb-2 capitalize">
                {key}
              </label>
              <div className="flex items-center space-x-2">
                <input
                  type="color"
                  value={value}
                  onChange={(e) => onChange({
                    brandColors: {
                      ...branding.brandColors,
                      [key]: e.target.value
                    }
                  })}
                  className="w-8 h-8 rounded border border-gray-300"
                />
                <input
                  type="text"
                  value={value}
                  onChange={(e) => onChange({
                    brandColors: {
                      ...branding.brandColors,
                      [key]: e.target.value
                    }
                  })}
                  className="input text-xs"
                  placeholder="#000000"
                />
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Custom CSS */}
      <div className="card">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Custom CSS</h3>
        <textarea
          value={branding.customCSS || ''}
          onChange={(e) => onChange({ customCSS: e.target.value })}
          className="input h-32 font-mono text-sm"
          placeholder="/* Add your custom CSS here */"
        />
        <p className="text-xs text-gray-500 mt-1">
          Use CSS custom properties like --color-primary for theming
        </p>
      </div>
    </div>
  );
};

// Domain Tab Component
const DomainTab: React.FC<{
  organization: OrganizationConfig;
  onChange: (data: Partial<OrganizationConfig>) => void;
}> = ({ organization, onChange }) => {
  return (
    <div className="card">
      <h3 className="text-lg font-medium text-gray-900 mb-4">Domain Configuration</h3>
      
      <div className="space-y-6">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Default Subdomain
          </label>
          <div className="flex items-center">
            <input
              type="text"
              value={organization.slug}
              onChange={(e) => onChange({ slug: e.target.value })}
              className="input rounded-r-none"
            />
            <span className="bg-gray-50 border border-l-0 border-gray-300 rounded-r px-3 py-2 text-gray-500">
              .yourvideoagent.com
            </span>
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Custom Domain (optional)
          </label>
          <input
            type="text"
            value={organization.domain || ''}
            onChange={(e) => onChange({ domain: e.target.value })}
            className="input"
            placeholder="interviews.yourcompany.com"
          />
          <p className="text-xs text-gray-500 mt-1">
            Point your domain's CNAME to yourvideoagent.com
          </p>
        </div>
      </div>
    </div>
  );
};

// Features Tab Component
const FeaturesTab: React.FC<{
  features: Record<string, boolean>;
  limits: Record<string, number>;
  onChange: (features: Record<string, boolean>, limits: Record<string, number>) => void;
}> = ({ features, limits, onChange }) => {
  const availableFeatures = [
    { key: 'ai_insights', name: 'AI Insights', description: 'Real-time AI analysis during interviews' },
    { key: 'real_time_transcript', name: 'Real-time Transcription', description: 'Live transcript streaming' },
    { key: 'bot_recording', name: 'Bot Recording', description: 'Automated meeting bot recording' },
    { key: 'export_pdf', name: 'PDF Export', description: 'Export interview reports as PDF' },
    { key: 'custom_branding', name: 'Custom Branding', description: 'White-label customization' },
    { key: 'api_access', name: 'API Access', description: 'Programmatic access to platform' },
    { key: 'sso', name: 'Single Sign-On', description: 'SSO integration support' },
    { key: 'advanced_analytics', name: 'Advanced Analytics', description: 'Detailed analytics and reporting' },
  ];

  const availableLimits = [
    { key: 'interviews_per_month', name: 'Interviews per Month', unit: 'interviews' },
    { key: 'max_users', name: 'Maximum Users', unit: 'users' },
    { key: 'storage_gb', name: 'Storage Limit', unit: 'GB' },
    { key: 'api_calls_per_day', name: 'API Calls per Day', unit: 'calls' },
  ];

  return (
    <div className="space-y-6">
      {/* Features */}
      <div className="card">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Enabled Features</h3>
        <div className="space-y-4">
          {availableFeatures.map((feature) => (
            <div key={feature.key} className="flex items-center justify-between">
              <div>
                <h4 className="text-sm font-medium text-gray-900">{feature.name}</h4>
                <p className="text-sm text-gray-500">{feature.description}</p>
              </div>
              <button
                onClick={() => onChange(
                  { ...features, [feature.key]: !features[feature.key] },
                  limits
                )}
                className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
                  features[feature.key] ? 'bg-primary-600' : 'bg-gray-200'
                }`}
              >
                <span
                  className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                    features[feature.key] ? 'translate-x-6' : 'translate-x-1'
                  }`}
                />
              </button>
            </div>
          ))}
        </div>
      </div>

      {/* Limits */}
      <div className="card">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Usage Limits</h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          {availableLimits.map((limit) => (
            <div key={limit.key}>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                {limit.name}
              </label>
              <div className="flex items-center">
                <input
                  type="number"
                  value={limits[limit.key] || 0}
                  onChange={(e) => onChange(
                    features,
                    { ...limits, [limit.key]: parseInt(e.target.value) || 0 }
                  )}
                  className="input rounded-r-none"
                  min="0"
                />
                <span className="bg-gray-50 border border-l-0 border-gray-300 rounded-r px-3 py-2 text-gray-500">
                  {limit.unit}
                </span>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

// Users Tab Component
const UsersTab: React.FC<{ organizationId: string }> = () => {
  return (
    <div className="card">
      <h3 className="text-lg font-medium text-gray-900 mb-4">Organization Users</h3>
      <p className="text-gray-600">User management interface coming soon...</p>
    </div>
  );
};

// Billing Tab Component
const BillingTab: React.FC<{ organization: OrganizationConfig }> = () => {
  return (
    <div className="card">
      <h3 className="text-lg font-medium text-gray-900 mb-4">Billing & Subscription</h3>
      <p className="text-gray-600">Billing management interface coming soon...</p>
    </div>
  );
};

export default OrganizationSettings;
