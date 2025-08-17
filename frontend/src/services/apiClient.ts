import type { AuthTokens } from '../contexts/AuthContext';

export class ApiClient {
  private baseURL: string;
  private getTokens: () => AuthTokens | null;
  private refreshToken: () => Promise<void>;
  private logout: () => void;

  constructor(
    baseURL: string = '/api',
    getTokens: () => AuthTokens | null,
    refreshToken: () => Promise<void>,
    logout: () => void
  ) {
    this.baseURL = baseURL;
    this.getTokens = getTokens;
    this.refreshToken = refreshToken;
    this.logout = logout;
  }

  private async makeRequest(
    endpoint: string,
    options: RequestInit = {},
    retryCount = 0
  ): Promise<Response> {
    const url = `${this.baseURL}${endpoint}`;
    const tokens = this.getTokens();

    // Add authorization header if token exists
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...((options.headers as Record<string, string>) || {}),
    };

    if (tokens?.accessToken) {
      headers.Authorization = `Bearer ${tokens.accessToken}`;
    }

    const response = await fetch(url, {
      ...options,
      headers,
    });

    // Handle token expiration
    if (response.status === 401 && tokens && retryCount === 0) {
      try {
        await this.refreshToken();
        // Retry the request with the new token
        return this.makeRequest(endpoint, options, retryCount + 1);
      } catch (error) {
        // Refresh failed, logout user
        this.logout();
        throw new Error('Authentication failed');
      }
    }

    return response;
  }

  async get<T>(endpoint: string): Promise<T> {
    const response = await this.makeRequest(endpoint, {
      method: 'GET',
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ message: 'Request failed' }));
      throw new Error(error.message || `HTTP ${response.status}`);
    }

    return response.json();
  }

  async post<T>(endpoint: string, data?: any): Promise<T> {
    const response = await this.makeRequest(endpoint, {
      method: 'POST',
      body: data ? JSON.stringify(data) : undefined,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ message: 'Request failed' }));
      throw new Error(error.message || `HTTP ${response.status}`);
    }

    return response.json();
  }

  async put<T>(endpoint: string, data?: any): Promise<T> {
    const response = await this.makeRequest(endpoint, {
      method: 'PUT',
      body: data ? JSON.stringify(data) : undefined,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ message: 'Request failed' }));
      throw new Error(error.message || `HTTP ${response.status}`);
    }

    return response.json();
  }

  async delete<T>(endpoint: string): Promise<T> {
    const response = await this.makeRequest(endpoint, {
      method: 'DELETE',
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ message: 'Request failed' }));
      throw new Error(error.message || `HTTP ${response.status}`);
    }

    return response.json();
  }

  // Special method for API key requests
  async requestWithApiKey<T>(
    endpoint: string,
    apiKey: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseURL}${endpoint}`;
    
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      'Authorization': `ApiKey ${apiKey}`,
      ...((options.headers as Record<string, string>) || {}),
    };

    const response = await fetch(url, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ message: 'Request failed' }));
      throw new Error(error.message || `HTTP ${response.status}`);
    }

    return response.json();
  }

  // Bot Configuration methods
  async createBot<T>(botData: any): Promise<T> {
    return this.post('/bot-configurations', botData);
  }

  async updateBotStatus<T>(botId: string, isActive: boolean): Promise<T> {
    return this.put(`/bot-configurations/${botId}/status`, { is_active: isActive });
  }

  async getBots<T>(): Promise<T> {
    return this.get('/bot-configurations');
  }

  async getBotTemplates<T>(): Promise<T> {
    return this.get('/bot-templates');
  }
}

// Create a singleton instance
let apiClientInstance: ApiClient | null = null;

export const createApiClient = (
  getTokens: () => AuthTokens | null,
  refreshToken: () => Promise<void>,
  logout: () => void
): ApiClient => {
  if (!apiClientInstance) {
    apiClientInstance = new ApiClient('/api', getTokens, refreshToken, logout);
  }
  return apiClientInstance;
};

// Hook for using the API client with auth context
import { useAuth } from '../contexts/AuthContext';

export const useApiClient = (): ApiClient => {
  const { tokens, refreshToken, logout } = useAuth();
  
  return createApiClient(
    () => tokens,
    refreshToken,
    logout
  );
};
