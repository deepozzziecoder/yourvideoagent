const API_BASE_URL = import.meta.env.VITE_API_URL || '/api';

class ApiError extends Error {
  status: number;
  response?: any;

  constructor(
    message: string,
    status: number,
    response?: any
  ) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.response = response;
  }
}

class ApiService {
  private baseUrl: string;
  private token: string | null = null;

  constructor(baseUrl: string = API_BASE_URL) {
    this.baseUrl = baseUrl;
  }

  setToken(token: string): void {
    this.token = token;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseUrl}${endpoint}`;
    
    const config: RequestInit = {
      headers: {
        'Content-Type': 'application/json',
        ...(this.token && { Authorization: `Bearer ${this.token}` }),
        ...options.headers,
      },
      ...options,
    };

    try {
      const response = await fetch(url, config);
      
      if (!response.ok) {
        const errorData = await response.text();
        throw new ApiError(
          `API Error: ${response.status}`,
          response.status,
          errorData
        );
      }

      const contentType = response.headers.get('content-type');
      if (contentType?.includes('application/json')) {
        return await response.json();
      }
      
      return await response.text() as any;
    } catch (error) {
      if (error instanceof ApiError) {
        throw error;
      }
      throw new ApiError(`Network Error: ${error}`, 0);
    }
  }

  // Interview Sessions
  async createInterviewSession(data: {
    candidate_name: string;
    candidate_email: string;
    position: string;
    meeting_url: string;
    scheduled_at: string;
  }) {
    return this.request('/interviews', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async getInterviewSession(sessionId: string) {
    return this.request(`/interviews/${sessionId}`);
  }

  async updateInterviewSession(sessionId: string, data: any) {
    return this.request(`/interviews/${sessionId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async getInterviewSessions(limit = 20, offset = 0) {
    return this.request(`/interviews?limit=${limit}&offset=${offset}`);
  }

  // AI Insights
  async getSessionInsights(sessionId: string) {
    return this.request(`/ai/insights/${sessionId}`);
  }

  async getInsightsByType(sessionId: string, type: string) {
    return this.request(`/ai/insights/${sessionId}/type/${type}`);
  }

  async generateInterviewSummary(sessionId: string) {
    return this.request(`/ai/summary/${sessionId}`, {
      method: 'POST',
    });
  }

  // Transcripts
  async getSessionTranscripts(sessionId: string) {
    return this.request(`/interviews/${sessionId}/transcripts`);
  }

  // Bot Management
  async startRecallBot(sessionId: string, meetingUrl: string) {
    return this.request(`/bot/start`, {
      method: 'POST',
      body: JSON.stringify({
        session_id: sessionId,
        meeting_url: meetingUrl,
      }),
    });
  }

  async stopRecallBot(sessionId: string) {
    return this.request(`/bot/stop`, {
      method: 'POST',
      body: JSON.stringify({
        session_id: sessionId,
      }),
    });
  }

  async getBotStatus(sessionId: string) {
    return this.request(`/bot/status/${sessionId}`);
  }

  // Bot Configurations
  async getBotConfigurations() {
    return this.request(`/bot-configurations`);
  }

  async getBotConfiguration(id: string) {
    return this.request(`/bot-configurations/${id}`);
  }

  async createBotConfiguration(data: any) {
    return this.request(`/bot-configurations`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateBotConfiguration(id: string, data: any) {
    return this.request(`/bot-configurations/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteBotConfiguration(id: string) {
    return this.request(`/bot-configurations/${id}`, {
      method: 'DELETE',
    });
  }

  // WebSocket Stats
  async getWebSocketStats(sessionId: string) {
    return this.request(`/ws/stats/${sessionId}`);
  }

  // Generic HTTP methods
  async get<T>(endpoint: string): Promise<T> {
    return this.request(endpoint);
  }

  async post<T>(endpoint: string, data?: any): Promise<T> {
    return this.request(endpoint, {
      method: 'POST',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async put<T>(endpoint: string, data?: any): Promise<T> {
    return this.request(endpoint, {
      method: 'PUT',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async delete<T>(endpoint: string): Promise<T> {
    return this.request(endpoint, {
      method: 'DELETE',
    });
  }
}

export const apiService = new ApiService();
export { ApiError };
