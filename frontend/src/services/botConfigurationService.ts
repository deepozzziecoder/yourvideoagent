export interface BotPersona {
  style: string;
  tone: string;
}

export interface InsightThresholds {
  communication: number;
  content: number;
  engagement: number;
  opportunity: number;
  red_flag: number;
}

export interface AlertTrigger {
  insight_type: string;
  severity: string;
  min_confidence: number;
  notify_users: boolean;
  auto_interrupt: boolean;
  suggest_actions: boolean;
}

export interface BotConfiguration {
  id?: string;
  bot_email: string;
  bot_name: string;
  bot_display_name: string;
  bot_purpose?: string;
  bot_description?: string;
  bot_instructions?: string;
  bot_persona?: BotPersona;
  bot_alias?: string;
  shared_email_address?: string;
  shared_email_account_id?: string;
  use_shared_email?: boolean;
  email_provider: 'gmail' | 'outlook' | 'imap' | 'exchange';
  email_username: string;
  email_password: string;
  imap_host: string;
  imap_port: number;
  imap_use_ssl: boolean;
  smtp_host: string;
  smtp_port: number;
  smtp_use_ssl: boolean;
  auto_join_meetings: boolean;
  email_check_interval_minutes: number;
  meeting_url_patterns: string[];
  subject_keywords: string[];
  ai_model?: string;
  ai_temperature?: number;
  ai_max_tokens?: number;
  ai_system_prompt?: string;
  meeting_goals?: string[];
  is_active?: boolean;
  is_default?: boolean;
  max_concurrent_meetings?: number;
  status?: string;
  connection_test_passed?: boolean;
  last_email_check_at?: string;
  created_at?: string;
  updated_at?: string;
  enable_real_time_insights?: boolean;
  insight_frequency_seconds?: number;
  insight_thresholds?: InsightThresholds;
  real_time_insight_types?: string[];
  alert_triggers?: AlertTrigger[];
  auto_suggest_actions?: boolean;
}

export interface EmailStats {
  emails_processed: number;
  meetings_detected: number;
  sessions_created: number;
  last_check: string | null;
  health_status: string;
  error_count: number;
}

export interface EmailLog {
  id: string;
  message_id: string;
  subject: string;
  sender_email: string;
  meeting_detected: boolean;
  session_created: boolean;
  created_at: string;
}

export interface ConnectionTestResult {
  connection_successful: boolean;
  tested_at: string;
  error?: string;
}

export class BotConfigurationService {
  private baseUrl = '/api/organizations/bot-config';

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

  async getBotConfiguration(): Promise<BotConfiguration | null> {
    try {
      const configurations = await this.getBotConfigurations();
      
      // Return the first configuration for backward compatibility
      return configurations.length > 0 ? configurations[0] : null;
    } catch (error) {
      console.error('Error fetching bot configuration:', error);
      throw error;
    }
  }

  async getBotConfigurations(): Promise<BotConfiguration[]> {
    try {
      const response = await fetch(this.baseUrl, {
        headers: this.getAuthHeaders()
      });

      if (response.status === 404) {
        return []; // No configurations exist
      }

      if (!response.ok) {
        throw new Error(`Failed to fetch bot configurations: ${response.statusText}`);
      }

      const result = await response.json();
      
      // Handle both array and single object responses for backward compatibility
      if (Array.isArray(result)) {
        return result;
      } else if (result && typeof result === 'object') {
        return [result];
      } else {
        return [];
      }
    } catch (error) {
      console.error('Error fetching bot configurations:', error);
      throw error;
    }
  }

  async createBotConfiguration(config: BotConfiguration): Promise<BotConfiguration> {
    try {
      const response = await fetch(this.baseUrl, {
        method: 'POST',
        headers: this.getAuthHeaders(),
        body: JSON.stringify(config)
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || `Failed to create bot configuration: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error creating bot configuration:', error);
      throw error;
    }
  }

  async updateBotConfiguration(config: BotConfiguration): Promise<BotConfiguration> {
    try {
      const response = await fetch(this.baseUrl, {
        method: 'PUT',
        headers: this.getAuthHeaders(),
        body: JSON.stringify(config)
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || `Failed to update bot configuration: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error updating bot configuration:', error);
      throw error;
    }
  }

  async deleteBotConfiguration(botId: string): Promise<void> {
    
    try {
      const response = await fetch(`${this.baseUrl}/${botId}`, {
        method: 'DELETE',
        headers: this.getAuthHeaders()
      });


      if (!response.ok) {
        let errorMessage = `Failed to delete bot configuration: ${response.statusText}`;
        
        try {
          const errorText = await response.text();
          console.log('🗑️ Delete error response:', errorText);
          if (errorText && errorText.trim()) {
            errorMessage = errorText;
          }
        } catch (e) {
          // If we can't read the response body, use the status text
        }
        
        throw new Error(errorMessage);
      }
    } catch (error) {
      console.error('Error deleting bot configuration:', error);
      throw error;
    }
  }

  async testConnection(): Promise<ConnectionTestResult> {
    try {
      const response = await fetch(`${this.baseUrl}/test`, {
        method: 'POST',
        headers: this.getAuthHeaders()
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || `Failed to test connection: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error testing connection:', error);
      throw error;
    }
  }

  async getEmailStats(days: number = 7): Promise<EmailStats> {
    try {
      const response = await fetch(`${this.baseUrl}/stats?days=${days}`, {
        headers: this.getAuthHeaders()
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch email stats: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error fetching email stats:', error);
      throw error;
    }
  }

  async getEmailLogs(limit: number = 50, offset: number = 0): Promise<{ logs: EmailLog[]; total: number; limit: number; offset: number }> {
    try {
      const response = await fetch(`${this.baseUrl}/logs?limit=${limit}&offset=${offset}`, {
        headers: this.getAuthHeaders()
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch email logs: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error fetching email logs:', error);
      throw error;
    }
  }

  // Predefined provider configurations
  static getProviderConfigs() {
    return {
      gmail: {
        name: 'Gmail',
        imap_host: 'imap.gmail.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp.gmail.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Use an App Password instead of your regular password for security.',
        setup_instructions: [
          'Enable 2-factor authentication on your Google account',
          'Generate an App Password in your Google Account settings',
          'Use the App Password instead of your regular password'
        ]
      },
      outlook: {
        name: 'Outlook/Hotmail',
        imap_host: 'outlook.office365.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp-mail.outlook.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Make sure IMAP is enabled in your Outlook settings.',
        setup_instructions: [
          'Sign in to your Outlook account',
          'Go to Settings > View all Outlook settings > Mail > Sync email',
          'Enable IMAP access',
          'Use your regular account password'
        ]
      },
      imap: {
        name: 'Custom IMAP',
        imap_host: '',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: '',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Enter your email provider\'s IMAP and SMTP settings.',
        setup_instructions: [
          'Contact your email provider for IMAP settings',
          'Ensure IMAP is enabled on your email account',
          'Use the correct server addresses and ports'
        ]
      },
      exchange: {
        name: 'Exchange Server',
        imap_host: '',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: '',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Contact your IT administrator for Exchange server settings.',
        setup_instructions: [
          'Get Exchange server details from your IT administrator',
          'Ensure you have the correct server addresses',
          'Use your domain credentials'
        ]
      }
    };
  }

  // Default meeting URL patterns
  static getDefaultMeetingPatterns(): string[] {
    return [
      'https://.*\\.zoom\\.us/j/[0-9]+',
      'https://meet\\.google\\.com/[a-z-]+',
      'https://.*\\.webex\\.com/.*',
      'https://teams\\.microsoft\\.com/.*',
      'https://.*\\.gotomeeting\\.com/.*',
      'https://.*\\.bluejeans\\.com/.*'
    ];
  }

  // Default subject keywords
  static getDefaultSubjectKeywords(): string[] {
    return [
      'meeting',
      'call',
      'interview',
      'demo',
      'sync',
      'standup',
      'conference',
      'webinar',
      'session',
      'discussion'
    ];
  }
}

export default new BotConfigurationService();
