import React, { createContext, useContext, useState, useEffect, type ReactNode } from 'react';

interface User {
  id: string;
  email: string;
  fullName: string;
  organizationId: string;
  role: string;
  isSuperAdmin?: boolean;
  superAdminPermissions?: string[];
}

export interface AuthTokens {
  accessToken: string;
  refreshToken: string;
  expiresAt: string;
}

interface AuthContextType {
  user: User | null;
  tokens: AuthTokens | null;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string, fullName: string, organizationName: string, organizationDomain: string, planSlug: string, paymentMethodId: string) => Promise<void>;
  logout: () => void;
  refreshToken: () => Promise<void>;
  isAuthenticated: boolean;
  isLoading: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

interface AuthProviderProps {
  children: ReactNode;
}

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [tokens, setTokens] = useState<AuthTokens | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  // Load tokens from localStorage on mount
  useEffect(() => {
    try {
      const storedTokens = localStorage.getItem('auth_tokens');
      const storedUser = localStorage.getItem('auth_user');
      
      // Check if values exist and are not the string "undefined"
      if (storedTokens && storedUser && 
          storedTokens !== 'undefined' && storedUser !== 'undefined' &&
          storedTokens !== 'null' && storedUser !== 'null') {
        
        const parsedTokens = JSON.parse(storedTokens);
        const parsedUser = JSON.parse(storedUser);
        
        // Check if token is expired
        if (parsedTokens.expiresAt && new Date(parsedTokens.expiresAt) > new Date()) {
          setTokens(parsedTokens);
          setUser(parsedUser);
        } else {
          // Token expired, clear storage
          localStorage.removeItem('auth_tokens');
          localStorage.removeItem('auth_user');
        }
      } else {
        // Clean up any invalid stored data
        localStorage.removeItem('auth_tokens');
        localStorage.removeItem('auth_user');
      }
    } catch (error) {
      // Clear corrupted data
      localStorage.removeItem('auth_tokens');
      localStorage.removeItem('auth_user');
    }
    
    setIsLoading(false);
  }, []);

  const login = async (email: string, password: string) => {
    try {
      const response = await fetch('/api/auth/login', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ email, password }),
      });

      if (!response.ok) {
        let errorMessage = 'Login failed';
        
        try {
          // Try to parse as JSON first
          const contentType = response.headers.get('content-type');
          if (contentType && contentType.includes('application/json')) {
            const error = await response.json();
            errorMessage = error.message || errorMessage;
          } else {
            // If not JSON, get the text response
            const errorText = await response.text();
            errorMessage = errorText || errorMessage;
          }
        } catch (parseError) {
          // If parsing fails, use the response status text or a default message
          errorMessage = response.statusText || 'Login failed';
        }
        
        throw new Error(errorMessage);
      }

      const data = await response.json();
      
      // Transform the backend response to match our frontend interface
      const user = {
        ...data.user,
        fullName: data.user.name, // Map 'name' to 'fullName'
        organizationId: data.user.organization_id, // Map snake_case to camelCase
        isSuperAdmin: data.user.is_super_admin,
        superAdminPermissions: data.user.super_admin_permissions
      };

      const tokens = {
        accessToken: data.token,
        refreshToken: data.refresh_token,
        expiresAt: data.expires_at
      };
      
      setUser(user);
      setTokens(tokens);
      
      // Store in localStorage
      localStorage.setItem('auth_tokens', JSON.stringify(tokens));
      localStorage.setItem('auth_user', JSON.stringify(user));
    } catch (error) {
      console.error('Login error:', error);
      throw error;
    }
  };

  const register = async (email: string, password: string, fullName: string, organizationName: string, organizationDomain: string, planSlug: string, paymentMethodId: string) => {
    try {
      const response = await fetch('/api/auth/register', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ 
          email, 
          password, 
          name: fullName,
          organization_name: organizationName,
          organization_domain: organizationDomain,
          plan_slug: planSlug,
          billing_cycle: "monthly",
          payment_method_id: paymentMethodId,
          billing_address: {
            line1: "123 Default St",
            city: "Development",
            state: "Dev",
            postal_code: "00000",
            country: "US"
          }
        }),
      });

      if (!response.ok) {
        let errorMessage = 'Registration failed';
        
        try {
          // Try to parse as JSON first
          const contentType = response.headers.get('content-type');
          if (contentType && contentType.includes('application/json')) {
            const error = await response.json();
            errorMessage = error.message || errorMessage;
          } else {
            // If not JSON, get the text response
            const errorText = await response.text();
            errorMessage = errorText || errorMessage;
          }
        } catch (parseError) {
          // If parsing fails, use the response status text or a default message
          errorMessage = response.statusText || 'Registration failed';
        }
        
        throw new Error(errorMessage);
      }

      const data = await response.json();
      
      // Transform the backend response to match our frontend interface
      const user = {
        ...data.user,
        fullName: data.user.name, // Map 'name' to 'fullName'
        organizationId: data.user.organization_id, // Map snake_case to camelCase
        isSuperAdmin: data.user.is_super_admin,
        superAdminPermissions: data.user.super_admin_permissions
      };

      const tokens = {
        accessToken: data.token,
        refreshToken: data.refresh_token,
        expiresAt: data.expires_at
      };
      
      setUser(user);
      setTokens(tokens);
      
      // Store in localStorage
      localStorage.setItem('auth_tokens', JSON.stringify(tokens));
      localStorage.setItem('auth_user', JSON.stringify(user));
    } catch (error) {
      console.error('Registration error:', error);
      throw error;
    }
  };

  const logout = async () => {
    try {
      if (tokens?.accessToken) {
        await fetch('/api/auth/logout', {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${tokens.accessToken}`,
          },
        });
      }
    } catch (error) {
      console.error('Logout error:', error);
    } finally {
      // Clear state and storage regardless of API call success
      setUser(null);
      setTokens(null);
      localStorage.removeItem('auth_tokens');
      localStorage.removeItem('auth_user');
    }
  };

  const refreshToken = async () => {
    if (!tokens?.refreshToken) {
      throw new Error('No refresh token available');
    }

    try {
      const response = await fetch('/api/auth/refresh', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ refresh_token: tokens.refreshToken }),
      });

      if (!response.ok) {
        throw new Error('Token refresh failed');
      }

      const data = await response.json();
      
      // Transform the backend response to match our frontend interface
      const newTokens = {
        accessToken: data.token,
        refreshToken: data.refresh_token,
        expiresAt: data.expires_at
      };
      
      setTokens(newTokens);
      localStorage.setItem('auth_tokens', JSON.stringify(newTokens));
    } catch (error) {
      // If refresh fails, logout user
      logout();
      throw error;
    }
  };

  const value: AuthContextType = {
    user,
    tokens,
    login,
    register,
    logout,
    refreshToken,
    isAuthenticated: !!user && !!tokens,
    isLoading,
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};

// Higher-order component for protecting routes
export const withAuth = <P extends object>(Component: React.ComponentType<P>) => {
  return function AuthenticatedComponent(props: P) {
    const { isAuthenticated, isLoading } = useAuth();

    if (isLoading) {
      return (
        <div className="flex items-center justify-center min-h-screen">
          <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
        </div>
      );
    }

    if (!isAuthenticated) {
      return (
        <div className="flex items-center justify-center min-h-screen">
          <div className="text-center">
            <h2 className="text-xl font-semibold mb-4">Authentication Required</h2>
            <p className="text-gray-600">Please log in to access this page.</p>
          </div>
        </div>
      );
    }

    return <Component {...props} />;
  };
};
