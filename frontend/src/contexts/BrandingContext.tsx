import React, { createContext, useContext, useEffect, useState } from 'react';

export interface BrandingConfig {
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
  themeConfig: {
    darkMode: boolean;
    fontSize: string;
  };
  supportEmail?: string;
}

export interface OrganizationConfig {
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

interface BrandingContextType {
  organization: OrganizationConfig | null;
  branding: BrandingConfig | null;
  isLoading: boolean;
  updateBranding: (branding: Partial<BrandingConfig>) => Promise<void>;
  hasFeature: (feature: string) => boolean;
  checkLimit: (limit: string, currentUsage: number) => boolean;
}

const BrandingContext = createContext<BrandingContextType | undefined>(undefined);

export const useBranding = () => {
  const context = useContext(BrandingContext);
  if (context === undefined) {
    throw new Error('useBranding must be used within a BrandingProvider');
  }
  return context;
};

interface BrandingProviderProps {
  children: React.ReactNode;
}

export const BrandingProvider: React.FC<BrandingProviderProps> = ({ children }) => {
  const [organization, setOrganization] = useState<OrganizationConfig | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    loadOrganizationConfig();
  }, []);

  useEffect(() => {
    if (organization?.branding) {
      applyBranding(organization.branding);
    }
  }, [organization]);

  const loadOrganizationConfig = async () => {
    try {
      setIsLoading(true);
      
      // Detect organization from domain/subdomain
      const host = window.location.hostname;
      let orgConfig: OrganizationConfig;

      if (host.includes('.yourvideoagent.com') && host !== 'yourvideoagent.com') {
        // Subdomain pattern
        const subdomain = host.split('.')[0];
        const response = await fetch(`/api/organizations/by-slug/${subdomain}`);
        orgConfig = await response.json();
      } else if (host !== 'localhost' && host !== 'yourvideoagent.com') {
        // Custom domain
        const response = await fetch(`/api/organizations/by-domain/${host}`);
        orgConfig = await response.json();
      } else {
        // Main domain or localhost - use default
        orgConfig = getDefaultConfig();
      }

      setOrganization(orgConfig);
    } catch (error) {
      console.error('Failed to load organization config:', error);
      setOrganization(getDefaultConfig());
    } finally {
      setIsLoading(false);
    }
  };

  const applyBranding = (branding: BrandingConfig) => {
    // Apply CSS custom properties for theming
    const root = document.documentElement;
    
    if (branding.brandColors) {
      root.style.setProperty('--color-primary', branding.brandColors.primary);
      root.style.setProperty('--color-secondary', branding.brandColors.secondary);
      root.style.setProperty('--color-success', branding.brandColors.success);
      root.style.setProperty('--color-warning', branding.brandColors.warning);
      root.style.setProperty('--color-error', branding.brandColors.error);
    }

    // Update page title
    document.title = branding.platformName || 'YourVideoAgent';

    // Update favicon
    if (branding.faviconUrl) {
      updateFavicon(branding.faviconUrl);
    }

    // Apply custom CSS
    if (branding.customCSS) {
      applyCustomCSS(branding.customCSS);
    }
  };

  const updateFavicon = (faviconUrl: string) => {
    const link = document.querySelector("link[rel~='icon']") as HTMLLinkElement;
    if (link) {
      link.href = faviconUrl;
    } else {
      const newLink = document.createElement('link');
      newLink.rel = 'icon';
      newLink.href = faviconUrl;
      document.head.appendChild(newLink);
    }
  };

  const applyCustomCSS = (customCSS: string) => {
    // Remove existing custom styles
    const existingStyle = document.getElementById('custom-branding-css');
    if (existingStyle) {
      existingStyle.remove();
    }

    // Add new custom styles
    const style = document.createElement('style');
    style.id = 'custom-branding-css';
    style.textContent = customCSS;
    document.head.appendChild(style);
  };

  const updateBranding = async (brandingUpdates: Partial<BrandingConfig>) => {
    if (!organization) return;

    try {
      const response = await fetch(`/api/organizations/${organization.id}/branding`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`,
        },
        body: JSON.stringify(brandingUpdates),
      });

      if (response.ok) {
        const updatedBranding = { ...organization.branding, ...brandingUpdates };
        setOrganization({
          ...organization,
          branding: updatedBranding,
        });
        applyBranding(updatedBranding);
      }
    } catch (error) {
      console.error('Failed to update branding:', error);
    }
  };

  const hasFeature = (feature: string): boolean => {
    return organization?.features[feature] || false;
  };

  const checkLimit = (limit: string, currentUsage: number): boolean => {
    const limitValue = organization?.limits[limit];
    if (limitValue === undefined || limitValue === -1) return true; // Unlimited
    return currentUsage < limitValue;
  };

  const getDefaultConfig = (): OrganizationConfig => ({
    id: 'default',
    name: 'YourVideoAgent',
    slug: 'yourvideoagent',
    status: 'active',
    plan: 'free',
    features: {
      ai_insights: true,
      real_time_transcript: true,
      bot_recording: true,
      export_pdf: false,
      custom_branding: false,
    },
    limits: {
      interviews_per_month: 50,
      max_users: 10,
      storage_gb: 5,
      api_calls_per_day: 1000,
    },
    branding: {
      platformName: 'YourVideoAgent',
      platformTagline: 'AI-Powered Interview Assistant',
      brandColors: {
        primary: '#3b82f6',
        secondary: '#64748b',
        success: '#22c55e',
        warning: '#f59e0b',
        error: '#ef4444',
      },
      themeConfig: {
        darkMode: false,
        fontSize: 'medium',
      },
      supportEmail: 'support@yourvideoagent.com',
    },
  });

  const value = {
    organization,
    branding: organization?.branding || null,
    isLoading,
    updateBranding,
    hasFeature,
    checkLimit,
  };

  return (
    <BrandingContext.Provider value={value}>
      {children}
    </BrandingContext.Provider>
  );
};
