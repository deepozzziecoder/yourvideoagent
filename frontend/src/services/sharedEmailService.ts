export interface SharedEmailAccount {
  id: string;
  email_address: string;
  email_name?: string;
  email_provider: string;
  imap_host: string;
  imap_port: number;
  imap_use_ssl: boolean;
  imap_use_starttls?: boolean;
  smtp_host: string;
  smtp_port: number;
  smtp_use_ssl?: boolean;
  smtp_use_starttls?: boolean;
  is_active?: boolean;
  connection_test_passed?: boolean;
  last_connection_test_at?: string;
  last_error?: string;
  created_by: string;
  organization_id: string;
  created_at: string;
  updated_at: string;
}

export interface CreateSharedEmailAccountRequest {
  email_address: string;
  email_name: string;
  email_provider: string;
  email_password: string;
  imap_host: string;
  imap_port: number;
  imap_use_ssl: boolean;
  imap_use_starttls: boolean;
  smtp_host: string;
  smtp_port: number;
  smtp_use_ssl: boolean;
  smtp_use_starttls: boolean;
  is_active: boolean;
}

export interface UpdateSharedEmailAccountRequest {
  id: string;
  email_address?: string;
  email_name?: string;
  email_provider?: string;
  email_password?: string;
  imap_host?: string;
  imap_port?: number;
  imap_use_ssl?: boolean;
  imap_use_starttls?: boolean;
  smtp_host?: string;
  smtp_port?: number;
  smtp_use_ssl?: boolean;
  smtp_use_starttls?: boolean;
  is_active?: boolean;
}

class SharedEmailService {
  private baseUrl = '/api/shared-email-accounts';

  private getAuthHeaders(): Record<string, string> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json'
    };

    try {
      const authTokens = localStorage.getItem('auth_tokens');
      if (authTokens && authTokens !== 'null' && authTokens !== 'undefined') {
        const tokens = JSON.parse(authTokens);
        if (tokens.accessToken) {
          headers['Authorization'] = `Bearer ${tokens.accessToken}`;
        }
      }
    } catch (error) {
      console.error('Error parsing auth tokens:', error);
    }
    
    return headers;
  }

  async getSharedEmailAccounts(): Promise<SharedEmailAccount[]> {
    const response = await fetch(this.baseUrl, {
      method: 'GET',
      headers: this.getAuthHeaders(),
    });

    if (!response.ok) {
      throw new Error(`Failed to fetch shared email accounts: ${response.statusText}`);
    }

    const data = await response.json();
    console.log('Raw API response:', data);
    return data;
  }

  async getSharedEmailAccount(id: string): Promise<SharedEmailAccount> {
    const response = await fetch(`${this.baseUrl}/${id}`, {
      method: 'GET',
      headers: this.getAuthHeaders(),
    });

    if (!response.ok) {
      throw new Error(`Failed to fetch shared email account: ${response.statusText}`);
    }

    return response.json();
  }

  async createSharedEmailAccount(request: CreateSharedEmailAccountRequest): Promise<SharedEmailAccount> {
    const response = await fetch(this.baseUrl, {
      method: 'POST',
      headers: this.getAuthHeaders(),
      body: JSON.stringify(request),
    });

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      throw new Error(errorData.error || `Failed to create shared email account: ${response.statusText}`);
    }

    return response.json();
  }

  async updateSharedEmailAccount(request: UpdateSharedEmailAccountRequest): Promise<SharedEmailAccount> {
    const response = await fetch(`${this.baseUrl}/${request.id}`, {
      method: 'PUT',
      headers: this.getAuthHeaders(),
      body: JSON.stringify(request),
    });

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      throw new Error(errorData.error || `Failed to update shared email account: ${response.statusText}`);
    }

    return response.json();
  }

  async deleteSharedEmailAccount(id: string): Promise<void> {
    const response = await fetch(`${this.baseUrl}/${id}`, {
      method: 'DELETE',
      headers: this.getAuthHeaders(),
    });

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      throw new Error(errorData.error || `Failed to delete shared email account: ${response.statusText}`);
    }
  }

  async testSharedEmailConnection(id: string): Promise<{ success: boolean; error?: string }> {
    const response = await fetch(`${this.baseUrl}/${id}/test-connection`, {
      method: 'POST',
      headers: this.getAuthHeaders(),
    });

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      throw new Error(errorData.error || `Failed to test connection: ${response.statusText}`);
    }

    return response.json();
  }
}

export default new SharedEmailService();
