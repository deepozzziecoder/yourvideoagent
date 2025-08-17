import React, { useState, useEffect } from 'react';
import { useApiClient } from '../services/apiClient';

interface Bot {
  id: string;
  bot_name: string;
  bot_display_name: string;
  bot_purpose: string;
  bot_description: string;
  bot_email: string;
  is_active: boolean;
  is_default: boolean;
  ai_model: string;
  meeting_goals: string[];
  created_at: string;
  connection_test_passed: boolean;
  status: string;
  // Real-time insights configuration
  enable_real_time_insights?: boolean;
  insight_frequency_seconds?: number;
  insight_thresholds?: Record<string, number>;
  real_time_insight_types?: string[];
  alert_triggers?: AlertTrigger[];
  auto_suggest_actions?: boolean;
}

interface AlertTrigger {
  insight_type: string;
  severity: string;
  min_confidence: number;
  notify_users: boolean;
  auto_interrupt: boolean;
  suggest_actions: boolean;
}

interface BotTemplate {
  id: string;
  template_name: string;
  template_description: string;
  bot_purpose: string;
  default_bot_name: string;
  default_display_name: string;
  default_description: string;
  default_meeting_goals: string[];
}

const BotManagementPage: React.FC = () => {
  const [bots, setBots] = useState<Bot[]>([]);
  const [templates, setTemplates] = useState<BotTemplate[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showTemplateModal, setShowTemplateModal] = useState(false);
  const [selectedTemplate, setSelectedTemplate] = useState<BotTemplate | null>(null);
  const [newBot, setNewBot] = useState({
    bot_name: '',
    bot_display_name: '',
    bot_purpose: 'general',
    bot_description: '',
    bot_email: '',
    email_username: '',
    email_password: '',
    email_provider: 'gmail',
    bot_instructions: '',
    meeting_goals: [] as string[],
    // AI model is fixed to Gemini - users cannot change this
    ai_temperature: 0.7,
    max_concurrent_meetings: 1,
    // Real-time insights configuration
    enable_real_time_insights: true,
    insight_frequency_seconds: 30,
    insight_thresholds: {
      communication: 0.7,
      engagement: 0.6,
      content: 0.8,
      red_flag: 0.8,
      opportunity: 0.7
    },
    real_time_insight_types: ['communication', 'engagement', 'content'],
    alert_triggers: [
      {
        insight_type: 'red_flag',
        severity: 'high',
        min_confidence: 0.8,
        notify_users: true,
        auto_interrupt: false,
        suggest_actions: true
      }
    ] as AlertTrigger[],
    auto_suggest_actions: true
  });

  const apiClient = useApiClient();

  useEffect(() => {
    loadBots();
    loadTemplates();
  }, []);

  const loadBots = async () => {
    try {
      setIsLoading(true);
      // For now, return mock data since the backend endpoint doesn't exist yet
      const mockBots: Bot[] = [
        {
          id: '1',
          bot_name: 'Interview Assistant',
          bot_display_name: 'AI Interview Bot',
          bot_purpose: 'interview',
          bot_description: 'Conducts professional interviews and provides candidate assessments',
          bot_email: 'interview@company.com',
          is_active: true,
          is_default: true,
          ai_model: 'gemini-pro',
          meeting_goals: ['communication_assessment', 'technical_competency', 'cultural_fit'],
          created_at: '2024-01-15T10:00:00Z',
          connection_test_passed: true,
          status: 'active'
        },
        {
          id: '2',
          bot_name: 'Sales Assistant',
          bot_display_name: 'AI Sales Bot',
          bot_purpose: 'sales',
          bot_description: 'Helps with sales calls and client demonstrations',
          bot_email: 'sales@company.com',
          is_active: true,
          is_default: false,
          ai_model: 'gemini-pro',
          meeting_goals: ['rapport_building', 'needs_identification', 'objection_handling'],
          created_at: '2024-01-20T14:30:00Z',
          connection_test_passed: true,
          status: 'active'
        },
        {
          id: '3',
          bot_name: 'Support Helper',
          bot_display_name: 'AI Support Bot',
          bot_purpose: 'support',
          bot_description: 'Analyzes customer support interactions',
          bot_email: 'support@company.com',
          is_active: false,
          is_default: false,
          ai_model: 'gemini-pro',
          meeting_goals: ['problem_resolution', 'customer_satisfaction'],
          created_at: '2024-02-01T09:15:00Z',
          connection_test_passed: false,
          status: 'error'
        }
      ];
      setBots(mockBots);
    } catch (error) {
      console.error('Failed to load bots:', error);
    } finally {
      setIsLoading(false);
    }
  };

  const loadTemplates = async () => {
    try {
      // Mock templates for now
      const mockTemplates: BotTemplate[] = [
        {
          id: '1',
          template_name: 'Interview Assistant',
          template_description: 'Specialized bot for conducting and analyzing job interviews',
          bot_purpose: 'interview',
          default_bot_name: 'Interview Bot',
          default_display_name: 'AI Interview Assistant',
          default_description: 'Conducts professional interviews and provides detailed candidate assessments',
          default_meeting_goals: ['communication_assessment', 'technical_competency', 'cultural_fit']
        },
        {
          id: '2',
          template_name: 'Sales Call Assistant',
          template_description: 'Optimized for sales calls, demos, and client interactions',
          bot_purpose: 'sales',
          default_bot_name: 'Sales Bot',
          default_display_name: 'AI Sales Assistant',
          default_description: 'Helps with sales calls, product demonstrations, and client relationship building',
          default_meeting_goals: ['rapport_building', 'needs_identification', 'objection_handling']
        },
        {
          id: '3',
          template_name: 'Customer Support Assistant',
          template_description: 'Designed for customer support calls and issue resolution',
          bot_purpose: 'support',
          default_bot_name: 'Support Bot',
          default_display_name: 'AI Support Assistant',
          default_description: 'Analyzes customer support interactions and helps improve service quality',
          default_meeting_goals: ['problem_resolution', 'customer_satisfaction', 'empathy_demonstration']
        }
      ];
      setTemplates(mockTemplates);
    } catch (error) {
      console.error('Failed to load templates:', error);
    }
  };

  const getBotPurposeColor = (purpose: string) => {
    switch (purpose) {
      case 'interview': return 'bg-blue-100 text-blue-800';
      case 'sales': return 'bg-green-100 text-green-800';
      case 'support': return 'bg-purple-100 text-purple-800';
      case 'training': return 'bg-yellow-100 text-yellow-800';
      case 'team_meeting': return 'bg-indigo-100 text-indigo-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  const getBotPurposeIcon = (purpose: string) => {
    switch (purpose) {
      case 'interview': return '👥';
      case 'sales': return '💼';
      case 'support': return '🛟';
      case 'training': return '📚';
      case 'team_meeting': return '🤝';
      default: return '🤖';
    }
  };

  const createBotFromTemplate = (template: BotTemplate) => {
    setSelectedTemplate(template);
    setNewBot({
      ...newBot,
      bot_name: template.default_bot_name,
      bot_display_name: template.default_display_name,
      bot_purpose: template.bot_purpose,
      bot_description: template.default_description,
      meeting_goals: template.default_meeting_goals
    });
    setShowTemplateModal(true);
  };

  const handleCreateBot = async () => {
    try {
      const createdBot = await apiClient.createBot(newBot);
      console.log('Bot created successfully:', createdBot);
      
      setShowCreateModal(false);
      setShowTemplateModal(false);
      
      // Reset form
      setNewBot({
        bot_name: '',
        bot_display_name: '',
        bot_purpose: 'general',
        bot_description: '',
        bot_email: '',
        email_username: '',
        email_password: '',
        email_provider: 'gmail',
        bot_instructions: '',
        meeting_goals: [] as string[],
        ai_temperature: 0.7,
        max_concurrent_meetings: 1,
        // Real-time insights configuration
        enable_real_time_insights: true,
        insight_frequency_seconds: 30,
        insight_thresholds: {
          communication: 0.7,
          engagement: 0.6,
          content: 0.8,
          red_flag: 0.8,
          opportunity: 0.7
        },
        real_time_insight_types: ['communication', 'engagement', 'content'],
        alert_triggers: [
          {
            insight_type: 'red_flag',
            severity: 'high',
            min_confidence: 0.8,
            notify_users: true,
            auto_interrupt: false,
            suggest_actions: true
          }
        ] as AlertTrigger[],
        auto_suggest_actions: true
      });
      
      // Refresh the list
      await loadBots();
    } catch (error) {
      console.error('Failed to create bot:', error);
      alert('Failed to create bot. Please try again.');
    }
  };

  const toggleBotStatus = async (botId: string, activate: boolean) => {
    try {
      // Update UI immediately for responsiveness
      setBots(bots.map(bot => 
        bot.id === botId ? { ...bot, is_active: activate, status: activate ? 'active' : 'disabled' } : bot
      ));

      // Make the API call
      await apiClient.updateBotStatus(botId, activate);
      
      // Refresh to ensure consistency
      await loadBots();
    } catch (error) {
      console.error('Failed to update bot status:', error);
      // Revert the UI change if API call failed
      setBots(bots.map(bot => 
        bot.id === botId ? { ...bot, is_active: !activate, status: !activate ? 'active' : 'disabled' } : bot
      ));
      alert('Failed to update bot status. Please try again.');
    }
  };

  const setDefaultBot = async (botId: string) => {
    try {
      // TODO: Implement actual API call
      setBots(bots.map(bot => ({ ...bot, is_default: bot.id === botId })));
    } catch (error) {
      console.error('Failed to set default bot:', error);
    }
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-96">
        <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Instructions Banner */}
      <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
        <div className="flex">
          <div className="flex-shrink-0">
            <span className="text-blue-600 text-lg">💡</span>
          </div>
          <div className="ml-3">
            <h3 className="text-sm font-medium text-blue-800">How to use your bots</h3>
            <div className="mt-2 text-sm text-blue-700">
              <p className="mb-2">
                <strong>To invite a bot to a meeting:</strong>
              </p>
              <ol className="list-decimal list-inside space-y-1 ml-4">
                <li>Add the bot's email address to your meeting invite (just like inviting a person)</li>
                <li>The bot will automatically join when the meeting starts</li>
                <li>The bot will analyze the conversation based on its configured purpose and goals</li>
                <li>After the meeting, you'll receive detailed insights and analysis</li>
              </ol>
              <p className="mt-3">
                <strong>Pro tip:</strong> Create different bots for different meeting types (interviews, sales calls, support, etc.) 
                and invite the appropriate bot based on your meeting's purpose.
              </p>
            </div>
          </div>
        </div>
      </div>

      {/* Header */}
      <div className="flex justify-between items-center">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Bot Management</h1>
          <p className="text-gray-600">Manage your AI bots for different meeting types and purposes</p>
        </div>
        <div className="flex space-x-3">
          <button
            onClick={() => setShowCreateModal(true)}
            className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md font-medium"
          >
            Create Custom Bot
          </button>
          <button
            onClick={() => setShowTemplateModal(true)}
            className="bg-green-600 hover:bg-green-700 text-white px-4 py-2 rounded-md font-medium"
          >
            Use Template
          </button>
        </div>
      </div>

      {/* Bot Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {bots.map((bot) => (
          <div key={bot.id} className="bg-white rounded-lg shadow-md p-6 border">
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center">
                <div className="text-2xl mr-3">{getBotPurposeIcon(bot.bot_purpose)}</div>
                <div>
                  <h3 className="font-semibold text-gray-900">{bot.bot_display_name}</h3>
                  <p className="text-sm text-gray-500">{bot.bot_email}</p>
                </div>
              </div>
              <div className="flex items-center space-x-2">
                {bot.is_default && (
                  <span className="bg-yellow-100 text-yellow-800 text-xs px-2 py-1 rounded-full">
                    Default
                  </span>
                )}
                <span className={`text-xs px-2 py-1 rounded-full ${getBotPurposeColor(bot.bot_purpose)}`}>
                  {bot.bot_purpose}
                </span>
                {bot.enable_real_time_insights && (
                  <span className="bg-green-100 text-green-800 text-xs px-2 py-1 rounded-full border border-green-200">
                    ⚡ Insights
                  </span>
                )}
              </div>
            </div>

            <p className="text-gray-600 text-sm mb-4">{bot.bot_description}</p>

            <div className="mb-4">
              <h4 className="text-sm font-medium text-gray-700 mb-2">Meeting Goals:</h4>
              <div className="flex flex-wrap gap-1">
                {bot.meeting_goals.slice(0, 3).map((goal, index) => (
                  <span key={index} className="bg-gray-100 text-gray-700 text-xs px-2 py-1 rounded">
                    {goal.replace('_', ' ')}
                  </span>
                ))}
                {bot.meeting_goals.length > 3 && (
                  <span className="bg-gray-100 text-gray-700 text-xs px-2 py-1 rounded">
                    +{bot.meeting_goals.length - 3} more
                  </span>
                )}
              </div>
            </div>

            <div className="flex items-center justify-between text-sm mb-4">
              <div className="flex items-center">
                <div className={`h-2 w-2 rounded-full mr-2 ${
                  bot.status === 'active' ? 'bg-green-400' : 
                  bot.status === 'error' ? 'bg-red-400' : 'bg-gray-400'
                }`}></div>
                <span className="text-gray-600">
                  {bot.status === 'active' ? 'Active' : 
                   bot.status === 'error' ? 'Error' : 'Inactive'}
                </span>
              </div>
              <span className="text-gray-500">Gemini Pro</span>
            </div>

            <div className="flex space-x-2">
              <button
                onClick={() => toggleBotStatus(bot.id, !bot.is_active)}
                className={`flex-1 px-3 py-2 rounded-md text-sm font-medium ${
                  bot.is_active 
                    ? 'bg-red-100 text-red-700 hover:bg-red-200' 
                    : 'bg-green-100 text-green-700 hover:bg-green-200'
                }`}
              >
                {bot.is_active ? 'Deactivate' : 'Activate'}
              </button>
              {!bot.is_default && (
                <button
                  onClick={() => setDefaultBot(bot.id)}
                  className="flex-1 px-3 py-2 bg-gray-100 text-gray-700 rounded-md text-sm font-medium hover:bg-gray-200"
                >
                  Set Default
                </button>
              )}
            </div>
          </div>
        ))}
      </div>

      {/* Custom Create Bot Modal */}
      {showCreateModal && (
        <div className="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
          <div className="relative top-20 mx-auto p-5 border w-4/5 max-w-2xl shadow-lg rounded-md bg-white">
            <div className="mt-3">
              <h3 className="text-lg font-medium text-gray-900 mb-4">Create Custom Bot</h3>
              
              <div className="space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Bot Name</label>
                    <input
                      type="text"
                      value={newBot.bot_name}
                      onChange={(e) => setNewBot({ ...newBot, bot_name: e.target.value })}
                      className="w-full p-2 border border-gray-300 rounded-md"
                      placeholder="My Custom Bot"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Display Name</label>
                    <input
                      type="text"
                      value={newBot.bot_display_name}
                      onChange={(e) => setNewBot({ ...newBot, bot_display_name: e.target.value })}
                      className="w-full p-2 border border-gray-300 rounded-md"
                      placeholder="Custom Bot"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Bot Purpose</label>
                    <select
                      value={newBot.bot_purpose}
                      onChange={(e) => setNewBot({ ...newBot, bot_purpose: e.target.value })}
                      className="w-full p-2 border border-gray-300 rounded-md"
                    >
                      <option value="general">General</option>
                      <option value="interview">Interview</option>
                      <option value="sales">Sales Call</option>
                      <option value="support">Customer Support</option>
                      <option value="training">Training Session</option>
                      <option value="demo">Product Demo</option>
                    </select>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Bot Email</label>
                    <input
                      type="email"
                      value={newBot.bot_email}
                      onChange={(e) => setNewBot({ ...newBot, bot_email: e.target.value })}
                      className="w-full p-2 border border-gray-300 rounded-md"
                      placeholder="bot@yourcompany.com"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Email Username</label>
                    <input
                      type="text"
                      value={newBot.email_username}
                      onChange={(e) => setNewBot({ ...newBot, email_username: e.target.value })}
                      className="w-full p-2 border border-gray-300 rounded-md"
                      placeholder="bot@yourcompany.com"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Email Password</label>
                    <input
                      type="password"
                      value={newBot.email_password}
                      onChange={(e) => setNewBot({ ...newBot, email_password: e.target.value })}
                      className="w-full p-2 border border-gray-300 rounded-md"
                      placeholder="App password or email password"
                    />
                  </div>
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">Bot Description</label>
                  <textarea
                    value={newBot.bot_description}
                    onChange={(e) => setNewBot({ ...newBot, bot_description: e.target.value })}
                    rows={3}
                    className="w-full p-2 border border-gray-300 rounded-md"
                    placeholder="Describe what this bot should do and how it should behave..."
                  />
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">Bot Instructions</label>
                  <textarea
                    value={newBot.bot_instructions}
                    onChange={(e) => setNewBot({ ...newBot, bot_instructions: e.target.value })}
                    rows={4}
                    className="w-full p-2 border border-gray-300 rounded-md"
                    placeholder="Specific instructions for how the bot should analyze meetings and what to focus on..."
                  />
                </div>

                {/* Real-time Insights Configuration */}
                <div className="border-t pt-4">
                  <h4 className="text-sm font-medium text-gray-900 mb-3">Real-Time Insights Settings</h4>
                  
                  <div className="space-y-4">
                    <div className="flex items-center">
                      <input
                        type="checkbox"
                        id="enableRealTimeInsights"
                        checked={newBot.enable_real_time_insights}
                        onChange={(e) => setNewBot({ ...newBot, enable_real_time_insights: e.target.checked })}
                        className="mr-2"
                      />
                      <label htmlFor="enableRealTimeInsights" className="text-sm text-gray-700">
                        Enable real-time insights during meetings
                      </label>
                    </div>

                    {newBot.enable_real_time_insights && (
                      <>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Insight Frequency (seconds): {newBot.insight_frequency_seconds}
                          </label>
                          <input
                            type="range"
                            min="10"
                            max="120"
                            value={newBot.insight_frequency_seconds}
                            onChange={(e) => setNewBot({ ...newBot, insight_frequency_seconds: parseInt(e.target.value) })}
                            className="w-full"
                          />
                          <div className="flex justify-between text-xs text-gray-500 mt-1">
                            <span>10s (Very frequent)</span>
                            <span>120s (Less frequent)</span>
                          </div>
                        </div>

                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">Real-Time Insight Types</label>
                          <div className="grid grid-cols-2 gap-2">
                            {['communication', 'engagement', 'content', 'behavioral', 'interaction', 'red_flag', 'opportunity'].map((type) => (
                              <label key={type} className="flex items-center text-sm">
                                <input
                                  type="checkbox"
                                  checked={newBot.real_time_insight_types.includes(type)}
                                  onChange={(e) => {
                                    if (e.target.checked) {
                                      setNewBot({
                                        ...newBot,
                                        real_time_insight_types: [...newBot.real_time_insight_types, type]
                                      });
                                    } else {
                                      setNewBot({
                                        ...newBot,
                                        real_time_insight_types: newBot.real_time_insight_types.filter(t => t !== type)
                                      });
                                    }
                                  }}
                                  className="mr-2"
                                />
                                {type.replace('_', ' ')}
                              </label>
                            ))}
                          </div>
                        </div>

                        <div className="flex items-center">
                          <input
                            type="checkbox"
                            id="autoSuggestActions"
                            checked={newBot.auto_suggest_actions}
                            onChange={(e) => setNewBot({ ...newBot, auto_suggest_actions: e.target.checked })}
                            className="mr-2"
                          />
                          <label htmlFor="autoSuggestActions" className="text-sm text-gray-700">
                            Automatically suggest follow-up actions
                          </label>
                        </div>
                      </>
                    )}
                  </div>
                </div>
                
                <div className="flex justify-end space-x-2">
                  <button
                    onClick={() => setShowCreateModal(false)}
                    className="px-4 py-2 text-gray-700 border border-gray-300 rounded-md hover:bg-gray-50"
                  >
                    Cancel
                  </button>
                  <button
                    onClick={handleCreateBot}
                    disabled={!newBot.bot_name || !newBot.bot_email || !newBot.email_username || !newBot.email_password}
                    className="bg-blue-600 hover:bg-blue-700 disabled:bg-gray-400 text-white px-4 py-2 rounded-md"
                  >
                    Create Bot
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Template Selection Modal */}
      {showTemplateModal && (
        <div className="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
          <div className="relative top-20 mx-auto p-5 border w-4/5 max-w-4xl shadow-lg rounded-md bg-white">
            <div className="mt-3">
              <h3 className="text-lg font-medium text-gray-900 mb-4">
                {selectedTemplate ? 'Configure Bot from Template' : 'Choose a Bot Template'}
              </h3>
              
              {!selectedTemplate ? (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                  {templates.map((template) => (
                    <div key={template.id} className="border rounded-lg p-4 hover:border-blue-500 cursor-pointer"
                         onClick={() => createBotFromTemplate(template)}>
                      <div className="flex items-center mb-3">
                        <div className="text-2xl mr-3">{getBotPurposeIcon(template.bot_purpose)}</div>
                        <div>
                          <h4 className="font-semibold text-gray-900">{template.template_name}</h4>
                          <span className={`text-xs px-2 py-1 rounded-full ${getBotPurposeColor(template.bot_purpose)}`}>
                            {template.bot_purpose}
                          </span>
                        </div>
                      </div>
                      <p className="text-sm text-gray-600 mb-3">{template.template_description}</p>
                      <div className="text-xs text-gray-500">
                        Goals: {template.default_meeting_goals.join(', ')}
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="space-y-4">
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">Bot Name</label>
                      <input
                        type="text"
                        value={newBot.bot_name}
                        onChange={(e) => setNewBot({ ...newBot, bot_name: e.target.value })}
                        className="w-full p-2 border border-gray-300 rounded-md"
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">Display Name</label>
                      <input
                        type="text"
                        value={newBot.bot_display_name}
                        onChange={(e) => setNewBot({ ...newBot, bot_display_name: e.target.value })}
                        className="w-full p-2 border border-gray-300 rounded-md"
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">Bot Email</label>
                      <input
                        type="email"
                        value={newBot.bot_email}
                        onChange={(e) => setNewBot({ ...newBot, bot_email: e.target.value })}
                        className="w-full p-2 border border-gray-300 rounded-md"
                        placeholder="bot@yourcompany.com"
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">Email Username</label>
                      <input
                        type="text"
                        value={newBot.email_username}
                        onChange={(e) => setNewBot({ ...newBot, email_username: e.target.value })}
                        className="w-full p-2 border border-gray-300 rounded-md"
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">Email Password</label>
                      <input
                        type="password"
                        value={newBot.email_password}
                        onChange={(e) => setNewBot({ ...newBot, email_password: e.target.value })}
                        className="w-full p-2 border border-gray-300 rounded-md"
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">Email Provider</label>
                      <select
                        value={newBot.email_provider}
                        onChange={(e) => setNewBot({ ...newBot, email_provider: e.target.value })}
                        className="w-full p-2 border border-gray-300 rounded-md"
                      >
                        <option value="gmail">Gmail</option>
                        <option value="outlook">Outlook</option>
                        <option value="imap">Generic IMAP</option>
                      </select>
                    </div>
                  </div>
                  
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">Description</label>
                    <textarea
                      value={newBot.bot_description}
                      onChange={(e) => setNewBot({ ...newBot, bot_description: e.target.value })}
                      rows={3}
                      className="w-full p-2 border border-gray-300 rounded-md"
                    />
                  </div>
                  
                  <div className="flex justify-end space-x-2">
                    <button
                      onClick={() => {
                        setShowTemplateModal(false);
                        setSelectedTemplate(null);
                      }}
                      className="px-4 py-2 text-gray-700 border border-gray-300 rounded-md hover:bg-gray-50"
                    >
                      Cancel
                    </button>
                    <button
                      onClick={handleCreateBot}
                      disabled={!newBot.bot_name || !newBot.bot_email || !newBot.email_username || !newBot.email_password}
                      className="bg-blue-600 hover:bg-blue-700 disabled:bg-gray-400 text-white px-4 py-2 rounded-md"
                    >
                      Create Bot
                    </button>
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default BotManagementPage;
