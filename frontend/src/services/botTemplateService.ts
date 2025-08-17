interface BotTemplate {
  id: string;
  template_name: string;
  template_description: string;
  bot_purpose: string;
  default_bot_name: string;
  default_display_name: string;
  default_description: string;
  default_instructions: string;
  default_persona: Record<string, any>;
  default_system_prompt: string;
  default_meeting_goals: string[];
  recommended_ai_model: string;
  recommended_temperature: number;
  recommended_max_tokens: number;
}

interface CreateBotFromTemplateRequest {
  template_id: string;
  bot_email: string;
  email_username: string;
  email_password: string;
  email_provider?: string;
  custom_name?: string;
  custom_display_name?: string;
  custom_description?: string;
  shared_email_account_id?: string;
  use_shared_email?: boolean;
}

interface CreateBotFromTemplateResponse {
  id: string;
  bot_name: string;
  bot_email: string;
  bot_display_name: string;
  is_active: boolean;
  status: string;
  connection_test_passed: boolean;
  created_at: string;
  updated_at: string;
}

class BotTemplateService {
  private baseUrl = '/api/bot-templates';
  private botConfigUrl = '/api/organizations/bot-config';

  private getAuthHeaders() {
    // Get tokens from localStorage in the correct format used by AuthContext
    const storedTokens = localStorage.getItem('auth_tokens');
    let token = null;
    
    if (storedTokens && storedTokens !== 'undefined' && storedTokens !== 'null') {
      try {
        const parsedTokens = JSON.parse(storedTokens);
        token = parsedTokens.accessToken;
      } catch (error) {
        console.error('Error parsing auth tokens:', error);
      }
    }

    return {
      'Content-Type': 'application/json',
      'Authorization': token ? `Bearer ${token}` : ''
    };
  }

  async getBotTemplates(): Promise<BotTemplate[]> {
    try {
      const response = await fetch(this.baseUrl, {
        method: 'GET',
        headers: this.getAuthHeaders()
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch bot templates: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error fetching bot templates:', error);
      throw error;
    }
  }

  async getBotTemplate(templateId: string): Promise<BotTemplate> {
    try {
      const response = await fetch(`${this.baseUrl}/${templateId}`, {
        method: 'GET',
        headers: this.getAuthHeaders()
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch bot template: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error fetching bot template:', error);
      throw error;
    }
  }

  async createBotFromTemplate(request: CreateBotFromTemplateRequest): Promise<CreateBotFromTemplateResponse> {
    try {
      const response = await fetch(`${this.botConfigUrl}/from-template`, {
        method: 'POST',
        headers: this.getAuthHeaders(),
        body: JSON.stringify(request)
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || `Failed to create bot from template: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Error creating bot from template:', error);
      throw error;
    }
  }

  // Helper method to get template purpose colors for UI
  getTemplatePurposeColor(purpose: string): string {
    switch (purpose) {
      case 'interview': return 'bg-blue-100 text-blue-800';
      case 'sales': return 'bg-green-100 text-green-800';
      case 'support': return 'bg-purple-100 text-purple-800';
      case 'team_meeting': return 'bg-orange-100 text-orange-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  }

  // Helper method to get template purpose icons
  getTemplatePurposeIcon(purpose: string): string {
    switch (purpose) {
      case 'interview': return '👤';
      case 'sales': return '💼';
      case 'support': return '🎧';
      case 'team_meeting': return '👥';
      default: return '🤖';
    }
  }
}

export default new BotTemplateService();
export type { BotTemplate, CreateBotFromTemplateRequest, CreateBotFromTemplateResponse };
