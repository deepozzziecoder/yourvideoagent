import React, { useState, useEffect } from 'react';
import { X, Settings, Mail, Lock, Globe, ExternalLink } from 'lucide-react';
import { Link } from 'react-router-dom';
import type { BotConfiguration } from '../../services/botConfigurationService';
import { BotConfigurationService } from '../../services/botConfigurationService';
import type { SharedEmailAccount, CreateSharedEmailAccountRequest } from '../../services/sharedEmailService';

interface BotFormModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (botConfig: BotConfiguration) => void;
  editingBot?: BotConfiguration | null;
  sharedEmails: SharedEmailAccount[];
}

const BotFormModal: React.FC<BotFormModalProps> = ({
  isOpen,
  onClose,
  onSubmit,
  editingBot,
  sharedEmails
}) => {
  const [showAdvanced, setShowAdvanced] = useState(false);
  const [formData, setFormData] = useState<BotConfiguration>({
    bot_email: '',
    bot_name: '',
    bot_display_name: '',
    bot_alias: '',
    shared_email_account_id: '',
    use_shared_email: true,
    email_provider: 'gmail',
    email_username: '',
    email_password: '',
    imap_host: 'imap.gmail.com',
    imap_port: 993,
    imap_use_ssl: true,
    smtp_host: 'smtp.gmail.com',
    smtp_port: 587,
    smtp_use_ssl: false,
    auto_join_meetings: true,
    email_check_interval_minutes: 5,
    meeting_url_patterns: BotConfigurationService.getDefaultMeetingPatterns(),
    subject_keywords: BotConfigurationService.getDefaultSubjectKeywords(),
    // AI Configuration
    ai_model: 'gpt-4',
    ai_temperature: 0.7,
    ai_max_tokens: 1500,
    ai_system_prompt: 'You are a professional AI interview assistant. Your role is to conduct structured interviews, ask insightful questions, and provide a comprehensive analysis of the candidate\'s responses.',
    bot_purpose: 'interview',
    bot_description: 'A professional AI bot designed to conduct interviews and analyze candidate responses.',
    bot_instructions: 'Conduct professional interviews by asking relevant questions, actively listening to responses, and providing constructive feedback.',
    bot_persona: {
      style: 'professional',
      tone: 'professional'
    },
    meeting_goals: [
      'Assess candidate qualifications',
      'Evaluate communication skills',
      'Determine cultural fit',
      'Provide detailed feedback'
    ]
  });

  useEffect(() => {
    if (editingBot) {
      setFormData({
        ...editingBot,
        email_password: '', // Don't populate password for security
      });
      setShowAdvanced(true); // Show advanced options when editing
    } else {
      // Reset to defaults when creating new bot
      setFormData({
        bot_email: '',
        bot_name: '',
        bot_display_name: '',
        bot_alias: '',
        shared_email_account_id: '',
        use_shared_email: true,
        email_provider: 'gmail',
        email_username: '',
        email_password: '',
        imap_host: 'imap.gmail.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp.gmail.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        auto_join_meetings: true,
        email_check_interval_minutes: 5,
        meeting_url_patterns: BotConfigurationService.getDefaultMeetingPatterns(),
        subject_keywords: BotConfigurationService.getDefaultSubjectKeywords(),
        ai_model: 'gpt-4',
        ai_temperature: 0.7,
        ai_max_tokens: 1500,
        ai_system_prompt: 'You are a professional AI interview assistant. Your role is to conduct structured interviews, ask insightful questions, and provide a comprehensive analysis of the candidate\'s responses.',
        bot_purpose: 'interview',
        bot_description: 'A professional AI bot designed to conduct interviews and analyze candidate responses.',
        bot_instructions: 'Conduct professional interviews by asking relevant questions, actively listening to responses, and providing constructive feedback.',
        bot_persona: {
          style: 'professional',
          tone: 'professional'
        },
        meeting_goals: [
          'Assess candidate qualifications',
          'Evaluate communication skills',
          'Determine cultural fit',
          'Provide detailed feedback'
        ]
      });
      setShowAdvanced(false);
    }
  }, [editingBot, isOpen]);

  const handleProviderChange = (provider: string) => {
    const providerConfigs = BotConfigurationService.getProviderConfigs();
    const config = providerConfigs[provider as keyof typeof providerConfigs];
    
    setFormData({
      ...formData,
      email_provider: provider as 'gmail' | 'outlook' | 'imap' | 'exchange',
      imap_host: config.imap_host,
      imap_port: config.imap_port,
      imap_use_ssl: config.imap_use_ssl,
      smtp_host: config.smtp_host,
      smtp_port: config.smtp_port,
      smtp_use_ssl: config.smtp_use_ssl,
    });
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    // Prepare the data with proper shared email handling
    const submitData = { ...formData };
    
    if (submitData.use_shared_email && submitData.shared_email_account_id) {
      // Find the selected shared email to get its address
      const selectedSharedEmail = sharedEmails.find(email => email.id === submitData.shared_email_account_id);
      if (selectedSharedEmail) {
        submitData.shared_email_address = selectedSharedEmail.email_address;
        // Construct the bot email using alias + shared email
        if (submitData.bot_alias) {
          submitData.bot_email = `${submitData.bot_alias}+${selectedSharedEmail.email_address}`;
        }
      }
    } else {
      // For direct email, use the username as the bot email
      submitData.bot_email = submitData.email_username;
    }
    
    onSubmit(submitData);
  };

  const handleGoalChange = (index: number, value: string) => {
    const newGoals = [...(formData.meeting_goals || [])];
    newGoals[index] = value;
    setFormData({ ...formData, meeting_goals: newGoals });
  };

  const addGoal = () => {
    const currentGoals = formData.meeting_goals || [];
    setFormData({ 
      ...formData, 
      meeting_goals: [...currentGoals, ''] 
    });
  };

  const removeGoal = (index: number) => {
    const newGoals = [...(formData.meeting_goals || [])];
    newGoals.splice(index, 1);
    setFormData({ ...formData, meeting_goals: newGoals });
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div className="bg-white rounded-lg max-w-4xl w-full max-h-[90vh] overflow-y-auto">
        {/* Header */}
        <div className="p-6 border-b border-gray-200">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-xl font-semibold text-gray-900">
                {editingBot ? 'Edit Bot Configuration' : 'Create Custom Bot'}
              </h2>
              <p className="text-sm text-gray-600 mt-1">
                Configure your bot with full customization options
              </p>
            </div>
            <button
              onClick={onClose}
              className="p-2 hover:bg-gray-100 rounded-lg transition-colors"
            >
              <X className="h-5 w-5 text-gray-500" />
            </button>
          </div>
        </div>

        {/* Content */}
        <form onSubmit={handleSubmit} className="p-6">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Left Column - Basic Configuration */}
            <div className="space-y-6">
              <div>
                <h3 className="text-lg font-medium text-gray-900 mb-4 flex items-center">
                  <Settings className="h-5 w-5 mr-2" />
                  Basic Configuration
                </h3>
                
                <div className="space-y-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Bot Name
                    </label>
                    <input
                      type="text"
                      value={formData.bot_name}
                      onChange={(e) => setFormData({ ...formData, bot_name: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      required
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Display Name
                    </label>
                    <input
                      type="text"
                      value={formData.bot_display_name}
                      onChange={(e) => setFormData({ ...formData, bot_display_name: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      placeholder="How the bot appears to meeting participants"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Bot Alias
                    </label>
                    <input
                      type="text"
                      value={formData.bot_alias}
                      onChange={(e) => setFormData({ ...formData, bot_alias: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      placeholder="e.g., support, sales, hr"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Bot Purpose
                    </label>
                    <select
                      value={formData.bot_purpose}
                      onChange={(e) => setFormData({ ...formData, bot_purpose: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    >
                      <option value="interview">Interview</option>
                      <option value="sales">Sales</option>
                      <option value="support">Support</option>
                      <option value="meeting">General Meeting</option>
                      <option value="training">Training</option>
                      <option value="consultation">Consultation</option>
                    </select>
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Bot Description
                    </label>
                    <textarea
                      value={formData.bot_description}
                      onChange={(e) => setFormData({ ...formData, bot_description: e.target.value })}
                      rows={3}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      placeholder="Describe what this bot does..."
                    />
                  </div>
                </div>
              </div>

              {/* Email Configuration */}
              <div>
                <h3 className="text-lg font-medium text-gray-900 mb-4 flex items-center">
                  <Mail className="h-5 w-5 mr-2" />
                  Email Configuration
                  <Link 
                    to="/email-setup-help"
                    className="ml-2 text-sm text-blue-600 hover:text-blue-700 inline-flex items-center"
                  >
                    <ExternalLink className="h-3 w-3 mr-1" />
                    Help
                  </Link>
                </h3>
                
                <div className="space-y-4">
                  <div className="flex items-center space-x-3">
                    <input
                      type="checkbox"
                      id="useSharedEmail"
                      checked={formData.use_shared_email}
                      onChange={(e) => setFormData({ ...formData, use_shared_email: e.target.checked })}
                      className="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                    />
                    <label htmlFor="useSharedEmail" className="text-sm font-medium text-gray-700">
                      Use Shared Email Account
                    </label>
                  </div>

                  {formData.use_shared_email ? (
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Select Shared Email
                      </label>
                      <select
                        value={formData.shared_email_account_id || ''}
                        onChange={(e) => setFormData({ ...formData, shared_email_account_id: e.target.value })}
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        required={formData.use_shared_email}
                      >
                        <option value="">Select an email account</option>
                        {sharedEmails.map((email) => (
                          <option key={email.id} value={email.id}>
                            {email.email_address} ({email.email_name || email.email_provider})
                          </option>
                        ))}
                      </select>
                    </div>
                  ) : (
                    <div className="space-y-4">
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Email Address
                        </label>
                        <input
                          type="email"
                          value={formData.email_username}
                          onChange={(e) => setFormData({ ...formData, email_username: e.target.value })}
                          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                          required={!formData.use_shared_email}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Email Password
                        </label>
                        <input
                          type="password"
                          value={formData.email_password}
                          onChange={(e) => setFormData({ ...formData, email_password: e.target.value })}
                          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                          required={!formData.use_shared_email && !editingBot}
                          placeholder={editingBot ? "Leave blank to keep current password" : ""}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Email Provider
                        </label>
                        <select
                          value={formData.email_provider}
                          onChange={(e) => handleProviderChange(e.target.value as CreateSharedEmailAccountRequest['email_provider'])}
                          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        >
                          <option value="gmail">Gmail</option>
                          <option value="outlook">Outlook</option>
                          <option value="imap">Custom IMAP</option>
                          <option value="exchange">Exchange</option>
                        </select>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            </div>

            {/* Right Column - AI Configuration & Advanced */}
            <div className="space-y-6">
              {/* AI Configuration */}
              <div>
                <h3 className="text-lg font-medium text-gray-900 mb-4 flex items-center">
                  <Lock className="h-5 w-5 mr-2" />
                  AI Configuration
                </h3>
                
                
                <div className="space-y-4">

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Temperature ({formData.ai_temperature})
                    </label>
                    <input
                      type="range"
                      min="0"
                      max="1"
                      step="0.1"
                      value={formData.ai_temperature}
                      onChange={(e) => setFormData({ ...formData, ai_temperature: parseFloat(e.target.value) })}
                      className="w-full"
                    />
                    <div className="flex justify-between text-xs text-gray-500 mt-1">
                      <span>Focused</span>
                      <span>Creative</span>
                    </div>
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      System Prompt
                    </label>
                    <textarea
                      value={formData.ai_system_prompt}
                      onChange={(e) => setFormData({ ...formData, ai_system_prompt: e.target.value })}
                      rows={4}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      placeholder="Define the bot's role and behavior..."
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Bot Instructions
                    </label>
                    <textarea
                      value={formData.bot_instructions}
                      onChange={(e) => setFormData({ ...formData, bot_instructions: e.target.value })}
                      rows={3}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      placeholder="Specific instructions for the bot..."
                    />
                  </div>
                </div>
              </div>

              {/* Meeting Goals */}
              <div>
                <h4 className="text-md font-medium text-gray-900 mb-3">Meeting Goals</h4>
                <div className="space-y-2">
                  {(formData.meeting_goals || []).map((goal, index) => (
                    <div key={index} className="flex items-center space-x-2">
                      <input
                        type="text"
                        value={goal}
                        onChange={(e) => handleGoalChange(index, e.target.value)}
                        className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        placeholder={`Goal ${index + 1}`}
                      />
                      <button
                        type="button"
                        onClick={() => removeGoal(index)}
                        className="p-2 text-red-600 hover:bg-red-50 rounded-lg"
                      >
                        <X className="h-4 w-4" />
                      </button>
                    </div>
                  ))}
                  <button
                    type="button"
                    onClick={addGoal}
                    className="text-sm text-blue-600 hover:text-blue-700"
                  >
                    + Add Goal
                  </button>
                </div>
              </div>

              {/* Advanced Configuration */}
              <div>
                <button
                  type="button"
                  onClick={() => setShowAdvanced(!showAdvanced)}
                  className="flex items-center text-lg font-medium text-gray-900 mb-4 hover:text-blue-600 transition-colors"
                >
                  <Globe className="h-5 w-5 mr-2" />
                  Advanced Configuration
                  <span className="ml-2 text-sm">({showAdvanced ? 'Hide' : 'Show'})</span>
                </button>

                {showAdvanced && (
                  <div className="space-y-4">
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Bot Persona Style
                      </label>
                      <select
                        value={formData.bot_persona?.style || 'professional'}
                        onChange={(e) => setFormData({ 
                          ...formData, 
                          bot_persona: { 
                            ...formData.bot_persona, 
                            style: e.target.value,
                            tone: formData.bot_persona?.tone || 'professional'
                          } 
                        })}
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      >
                        <option value="professional">Professional</option>
                        <option value="friendly">Friendly</option>
                        <option value="formal">Formal</option>
                        <option value="casual">Casual</option>
                      </select>
                    </div>

                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Email Check Interval (minutes)
                      </label>
                      <input
                        type="number"
                        min="1"
                        max="60"
                        value={formData.email_check_interval_minutes}
                        onChange={(e) => setFormData({ ...formData, email_check_interval_minutes: parseInt(e.target.value) })}
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      />
                    </div>

                    <div className="flex items-center space-x-3">
                      <input
                        type="checkbox"
                        id="autoJoinMeetings"
                        checked={formData.auto_join_meetings}
                        onChange={(e) => setFormData({ ...formData, auto_join_meetings: e.target.checked })}
                        className="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                      />
                      <label htmlFor="autoJoinMeetings" className="text-sm font-medium text-gray-700">
                        Auto-join meetings
                      </label>
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>

          {/* Footer */}
          <div className="flex justify-end space-x-3 mt-8 pt-6 border-t border-gray-200">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-gray-600 border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors flex items-center"
            >
              <Lock className="h-4 w-4 mr-2" />
              {editingBot ? 'Update Bot' : 'Create Bot'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default BotFormModal;
