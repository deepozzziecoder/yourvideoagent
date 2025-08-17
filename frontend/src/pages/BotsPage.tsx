import React, { useState, useEffect } from 'react';
import { Plus, Trash2, Settings, Mail, CheckCircle, XCircle, AlertCircle, Star } from 'lucide-react';
import sharedEmailService, { type SharedEmailAccount, type CreateSharedEmailAccountRequest } from '../services/sharedEmailService';
import botConfigurationService, { type BotConfiguration, BotConfigurationService } from '../services/botConfigurationService';
import botTemplateService, { type BotTemplate, type CreateBotFromTemplateRequest } from '../services/botTemplateService';
import TemplateConfigurationModal, { type TemplateConfiguration } from '../components/bots/TemplateConfigurationModal';

const BotsPage: React.FC = () => {
  const [botConfigs, setBotConfigs] = useState<BotConfiguration[]>([]);
  const [sharedEmails, setSharedEmails] = useState<SharedEmailAccount[]>([]);
  const [botTemplates, setBotTemplates] = useState<BotTemplate[]>([]);
  const [loading, setLoading] = useState(true);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [showEmailForm, setShowEmailForm] = useState(false);
  const [showEditEmailForm, setShowEditEmailForm] = useState(false);
  const [showTemplateModal, setShowTemplateModal] = useState(false);
  const [selectedTemplate, setSelectedTemplate] = useState<BotTemplate | null>(null);
  const [editingEmail, setEditingEmail] = useState<SharedEmailAccount | null>(null);
  const [editingBot, setEditingBot] = useState<BotConfiguration | null>(null);

  const [formData, setFormData] = useState({
    bot_name: '',
    bot_alias: '',
    shared_email_account_id: '',
    use_shared_email: true,
    email_provider: 'gmail' as 'gmail' | 'outlook' | 'imap' | 'exchange',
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
  });

  const [emailFormData, setEmailFormData] = useState<CreateSharedEmailAccountRequest>({
    email_address: '',
    email_name: '',
    email_provider: 'gmail',
    email_password: '',
    imap_host: 'imap.gmail.com',
    imap_port: 993,
    imap_use_ssl: true,
    imap_use_starttls: false,
    smtp_host: 'smtp.gmail.com',
    smtp_port: 587,
    smtp_use_ssl: false,
    smtp_use_starttls: true,
    is_active: true,
  });

  // Helper to get the primary bot configuration (first one for backward compatibility)
  // const primaryBotConfig = botConfigs.length > 0 ? botConfigs[0] : null;

  useEffect(() => {
    loadData();
  }, []);

  const handleProviderChange = (provider: CreateSharedEmailAccountRequest['email_provider']) => {
    const providerConfigs = BotConfigurationService.getProviderConfigs();
    const config = providerConfigs[provider as keyof typeof providerConfigs];
    
    setEmailFormData({
      ...emailFormData,
      email_provider: provider,
      imap_host: config.imap_host,
      imap_port: config.imap_port,
      imap_use_ssl: config.imap_use_ssl,
      smtp_host: config.smtp_host,
      smtp_port: config.smtp_port,
      smtp_use_ssl: config.smtp_use_ssl,
    });
  };

  useEffect(() => {
    loadData();
    loadTemplates();
  }, []);

  const loadData = async () => {
    try {
      setLoading(true);
      
      // Load bot configurations
      const configs = await botConfigurationService.getBotConfigurations();
      console.log('🤖 Loaded bot configurations:', configs);
      setBotConfigs(configs || []);
      
      // Load shared emails
      const emails = await sharedEmailService.getSharedEmailAccounts();
      console.log('📧 Loaded shared emails:', emails);
      setSharedEmails(emails || []);
      
    } catch (error) {
      console.error('Failed to load data:', error);
      setBotConfigs([]);  // Set to empty array on error
      setSharedEmails([]);  // Set to empty array on error
    } finally {
      setLoading(false);
    }
  };

  const loadTemplates = async () => {
    try {
      const templates = await botTemplateService.getBotTemplates();
      setBotTemplates(templates || []);
    } catch (error) {
      console.error('Failed to load templates:', error);
      setBotTemplates([]);
    }
  };

  const handleCreateBotFromTemplate = async (template: BotTemplate) => {
    setSelectedTemplate(template);
    setShowTemplateModal(true);
  };

  const handleTemplateConfiguration = async (config: TemplateConfiguration) => {
    if (!selectedTemplate) return;

    try {
      // Resolve shared email address if using shared email
      let sharedEmailAddress = '';
      if (config.useSharedEmail && config.sharedEmailAccountId) {
        const sharedEmail = sharedEmails.find(email => email.id === config.sharedEmailAccountId);
        if (sharedEmail) {
          sharedEmailAddress = sharedEmail.email_address;
        }
      }

      // Create bot configuration directly from database template data
      const botConfig: BotConfiguration = {
        bot_email: '', // Will be constructed by backend for shared emails
        bot_name: config.botName || selectedTemplate.default_bot_name,
        bot_display_name: config.botDisplayName || selectedTemplate.default_display_name,
        bot_alias: config.botName || selectedTemplate.default_bot_name, // Use bot name as alias for shared emails
        shared_email_address: sharedEmailAddress,
        shared_email_account_id: config.useSharedEmail ? config.sharedEmailAccountId : '',
        use_shared_email: config.useSharedEmail,
        email_provider: config.useSharedEmail ? 'gmail' : (config.emailProvider || 'gmail'), // Default for shared, actual for direct
        email_username: config.useSharedEmail ? '' : (config.emailAddress || ''), // Empty for shared email
        email_password: config.useSharedEmail ? '' : (config.emailPassword || ''), // Empty for shared email
        imap_host: 'imap.gmail.com', // Default, will be set based on provider
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp.gmail.com', // Default, will be set based on provider
        smtp_port: 587,
        smtp_use_ssl: false,
        auto_join_meetings: true,
        email_check_interval_minutes: 5,
        meeting_url_patterns: BotConfigurationService.getDefaultMeetingPatterns(),
        subject_keywords: BotConfigurationService.getDefaultSubjectKeywords(),
        // AI configuration from database template
        ai_model: selectedTemplate.recommended_ai_model,
        ai_temperature: selectedTemplate.recommended_temperature,
        ai_max_tokens: selectedTemplate.recommended_max_tokens,
        ai_system_prompt: selectedTemplate.default_system_prompt,
        bot_purpose: selectedTemplate.bot_purpose,
        bot_description: selectedTemplate.template_description,
        bot_instructions: selectedTemplate.default_instructions,
        bot_persona: {
          style: selectedTemplate.default_persona?.style || 'professional',
          tone: selectedTemplate.default_persona?.tone || 'professional'
        },
        meeting_goals: selectedTemplate.default_meeting_goals,
      };

      // Create the bot using the standard bot configuration API
      await botConfigurationService.createBotConfiguration(botConfig);
      
      setShowTemplateModal(false);
      setSelectedTemplate(null);
      loadData();
    } catch (error) {
      console.error('Failed to create bot from template:', error);
    }
  };

  const handleTemplateFormSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedTemplate) return;

    try {
      const templateRequest: CreateBotFromTemplateRequest = {
        template_id: selectedTemplate.id,
        bot_email: formData.email_username,
        email_username: formData.email_username,
        email_password: formData.email_password,
        email_provider: formData.email_provider,
        custom_name: formData.bot_name || selectedTemplate.default_bot_name,
        custom_display_name: formData.bot_name || selectedTemplate.default_display_name,
        custom_description: selectedTemplate.default_description,
        shared_email_account_id: formData.use_shared_email ? formData.shared_email_account_id : undefined,
        use_shared_email: formData.use_shared_email,
      };

      await botTemplateService.createBotFromTemplate(templateRequest);
      
      setShowTemplateModal(false);
      setSelectedTemplate(null);
      resetFormData();
      loadData();
    } catch (error) {
      console.error('Failed to create bot from template:', error);
    }
  };  const handleCreateBot = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const config: BotConfiguration = {
        id: editingBot?.id, // Include the ID if we're editing
        bot_email: formData.email_username,
        bot_name: formData.bot_name,
        bot_display_name: formData.bot_name,
        bot_alias: formData.bot_alias,
        shared_email_account_id: formData.shared_email_account_id,
        use_shared_email: formData.use_shared_email,
        email_provider: formData.email_provider,
        email_username: formData.email_username,
        email_password: formData.email_password,
        imap_host: formData.imap_host,
        imap_port: formData.imap_port,
        imap_use_ssl: formData.imap_use_ssl,
        smtp_host: formData.smtp_host,
        smtp_port: formData.smtp_port,
        smtp_use_ssl: formData.smtp_use_ssl,
        auto_join_meetings: formData.auto_join_meetings,
        email_check_interval_minutes: formData.email_check_interval_minutes,
        meeting_url_patterns: formData.meeting_url_patterns,
        subject_keywords: formData.subject_keywords,
      };

      if (editingBot) {
        await botConfigurationService.updateBotConfiguration(config);
      } else {
        await botConfigurationService.createBotConfiguration(config);
      }
      
      setShowCreateForm(false);
      resetFormData();
      loadData();
    } catch (error) {
      console.error('Failed to create/update bot:', error);
    }
  };

  const resetFormData = () => {
    setFormData({
      bot_name: '',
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
    });
    setEditingBot(null); // Clear the editing state
  };

  const handleCreateSharedEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const request: CreateSharedEmailAccountRequest = {
        email_address: emailFormData.email_address,
        email_name: emailFormData.email_name,
        email_provider: emailFormData.email_provider,
        email_password: emailFormData.email_password,
        imap_host: emailFormData.imap_host,
        imap_port: emailFormData.imap_port,
        imap_use_ssl: emailFormData.imap_use_ssl,
        imap_use_starttls: emailFormData.imap_use_starttls,
        smtp_host: emailFormData.smtp_host,
        smtp_port: emailFormData.smtp_port,
        smtp_use_ssl: emailFormData.smtp_use_ssl,
        smtp_use_starttls: emailFormData.smtp_use_starttls,
        is_active: emailFormData.is_active,
      };
      
      await sharedEmailService.createSharedEmailAccount(request);
      setShowEmailForm(false);
      setEmailFormData({
        email_address: '',
        email_name: '',
        email_provider: 'gmail',
        email_password: '',
        imap_host: 'imap.gmail.com',
        imap_port: 993,
        imap_use_ssl: true,
        imap_use_starttls: false,
        smtp_host: 'smtp.gmail.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        smtp_use_starttls: true,
        is_active: true,
      });
      loadData();
    } catch (error) {
      console.error('Failed to create shared email:', error);
    }
  };

  const handleDeleteBot = async (_botId: string) => {
    if (!window.confirm('Are you sure you want to delete this bot configuration?')) {
      return;
    }

    try {
      // For now, we'll use the general delete endpoint
      // In the future, we might need a specific endpoint for deleting by ID
      await botConfigurationService.deleteBotConfiguration();
      loadData();
    } catch (error) {
      console.error('Failed to delete bot:', error);
    }
  };

  const handleEditBot = (botConfig: BotConfiguration) => {
    setEditingBot(botConfig);
    
    // Populate the form with the bot's current data
    setFormData({
      bot_name: botConfig.bot_name || '',
      bot_alias: botConfig.bot_alias || '',
      shared_email_account_id: botConfig.shared_email_account_id || '',
      use_shared_email: botConfig.use_shared_email || true,
      email_provider: botConfig.email_provider || 'gmail',
      email_username: botConfig.email_username || '',
      email_password: '', // Don't populate password for security
      imap_host: botConfig.imap_host || 'imap.gmail.com',
      imap_port: botConfig.imap_port || 993,
      imap_use_ssl: botConfig.imap_use_ssl !== false,
      smtp_host: botConfig.smtp_host || 'smtp.gmail.com',
      smtp_port: botConfig.smtp_port || 587,
      smtp_use_ssl: botConfig.smtp_use_ssl !== true,
      auto_join_meetings: botConfig.auto_join_meetings !== false,
      email_check_interval_minutes: botConfig.email_check_interval_minutes || 5,
      meeting_url_patterns: botConfig.meeting_url_patterns || BotConfigurationService.getDefaultMeetingPatterns(),
      subject_keywords: botConfig.subject_keywords || BotConfigurationService.getDefaultSubjectKeywords(),
    });
    
    setShowCreateForm(true);
  };

  const handleDeleteSharedEmail = async (emailId: string) => {
    if (window.confirm('Are you sure you want to delete this shared email account?')) {
      try {
        await sharedEmailService.deleteSharedEmailAccount(emailId);
        loadData();
      } catch (error) {
        console.error('Failed to delete shared email account:', error);
      }
    }
  };

  const getConnectionStatusIcon = (email: SharedEmailAccount) => {
    if (email.connection_test_passed === true) {
      return <CheckCircle className="w-4 h-4 text-green-500" />;
    } else if (email.connection_test_passed === false) {
      return <XCircle className="w-4 h-4 text-red-500" />;
    } else {
      return <AlertCircle className="w-4 h-4 text-yellow-500" />;
    }
  };

  const handleEditSharedEmail = (email: SharedEmailAccount) => {
    setEditingEmail(email);
    setEmailFormData({
      email_address: email.email_address,
      email_name: email.email_name || '',
      email_provider: email.email_provider,
      email_password: '', // Don't populate password for security
      imap_host: email.imap_host,
      imap_port: email.imap_port,
      imap_use_ssl: email.imap_use_ssl,
      imap_use_starttls: email.imap_use_starttls || false,
      smtp_host: email.smtp_host,
      smtp_port: email.smtp_port,
      smtp_use_ssl: email.smtp_use_ssl || false,
      smtp_use_starttls: email.smtp_use_starttls || true,
      is_active: email.is_active || true,
    });
    setShowEditEmailForm(true);
  };

  const handleUpdateSharedEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingEmail) return;
    
    try {
      const request: any = {
        id: editingEmail.id,
        email_address: emailFormData.email_address,
        email_name: emailFormData.email_name,
        email_provider: emailFormData.email_provider,
        imap_host: emailFormData.imap_host,
        imap_port: emailFormData.imap_port,
        imap_use_ssl: emailFormData.imap_use_ssl,
        imap_use_starttls: emailFormData.imap_use_starttls,
        smtp_host: emailFormData.smtp_host,
        smtp_port: emailFormData.smtp_port,
        smtp_use_ssl: emailFormData.smtp_use_ssl,
        smtp_use_starttls: emailFormData.smtp_use_starttls,
        is_active: emailFormData.is_active,
      };
      
      // Only include password if it's provided
      if (emailFormData.email_password) {
        request.email_password = emailFormData.email_password;
      }
      
      await sharedEmailService.updateSharedEmailAccount(request);
      setShowEditEmailForm(false);
      setEditingEmail(null);
      loadData();
    } catch (error) {
      console.error('Failed to update shared email:', error);
    }
  };

  const handleTestConnection = async (emailId: string) => {
    try {
      const result = await sharedEmailService.testSharedEmailConnection(emailId);
      if (result.success) {
        alert('Connection test successful!');
      } else {
        alert(`Connection test failed: ${result.error || 'Unknown error'}`);
      }
      loadData(); // Refresh to show updated connection status
    } catch (error) {
      console.error('Failed to test connection:', error);
      alert('Failed to test connection. Please try again.');
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="max-w-6xl mx-auto p-6">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-gray-900 mb-2">Bot Management</h1>
        <p className="text-gray-600">Manage your AI interview bot and shared email accounts</p>
      </div>

      {/* Bot Templates Section */}
      <div className="bg-white rounded-lg shadow p-6 mb-6">
        <div className="flex justify-between items-center mb-6">
          <div>
            <h2 className="text-xl font-semibold text-gray-900">🚀 Bot Templates</h2>
            <p className="text-sm text-gray-600 mt-1">Choose from our curated collection of specialized bot templates</p>
          </div>
          <div className="flex items-center space-x-2">
            <Star className="h-5 w-5 text-yellow-500" />
            <span className="text-sm text-gray-600">{botTemplates.length} templates available</span>
          </div>
        </div>
        
        {botTemplates.length > 0 ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            {botTemplates.map((template) => {
              const purposeIcon = botTemplateService.getTemplatePurposeIcon(template.bot_purpose);
              const purposeColor = botTemplateService.getTemplatePurposeColor(template.bot_purpose);
              
              return (
                <div
                  key={template.id}
                  className={`border-2 rounded-lg p-4 hover:shadow-md cursor-pointer transition-all hover:scale-105 ${purposeColor}`}
                  onClick={() => handleCreateBotFromTemplate(template)}
                >
                  <div className="flex items-center mb-3">
                    <div className="p-2 bg-white rounded-lg mr-3">
                      <span className="text-xl">{purposeIcon}</span>
                    </div>
                    <div className="flex-1 min-w-0">
                      <h3 className="font-medium text-gray-900 truncate">{template.template_name}</h3>
                      <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-white bg-opacity-50">
                        {template.bot_purpose.replace('_', ' ')}
                      </span>
                    </div>
                  </div>
                  
                  <p className="text-sm text-gray-700 mb-3 overflow-hidden" style={{ 
                    display: '-webkit-box', 
                    WebkitLineClamp: 2, 
                    WebkitBoxOrient: 'vertical' 
                  }}>
                    {template.template_description}
                  </p>
                  
                  <div className="space-y-2 text-xs text-gray-600">
                    <div className="flex items-center justify-between">
                      <span>Model:</span>
                      <span className="font-medium">{template.recommended_ai_model}</span>
                    </div>
                    <div className="flex items-center justify-between">
                      <span>Goals:</span>
                      <span className="font-medium">{template.default_meeting_goals.length} defined</span>
                    </div>
                  </div>
                  
                  <div className="mt-3 pt-3 border-t border-white border-opacity-50">
                    <div className="flex items-center justify-between text-sm">
                      <span className="text-gray-700">Ready to use</span>
                      <div className="flex items-center text-blue-700">
                        <Star className="h-4 w-4 mr-1" />
                        <span>Select</span>
                      </div>
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        ) : (
          <div className="text-center py-12">
            <AlertCircle className="h-12 w-12 text-gray-400 mx-auto mb-4" />
            <h3 className="text-lg font-medium text-gray-900 mb-2">No templates found</h3>
            <p className="text-gray-600">
              No templates are currently available
            </p>
          </div>
        )}
      </div>

      {/* Shared Email Accounts Section */}
      <div className="mb-8">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-xl font-semibold text-gray-900">Shared Email Accounts</h2>
          <button
            onClick={() => setShowEmailForm(true)}
            className="flex items-center px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
          >
            <Plus className="w-4 h-4 mr-2" />
            Add Email Account
          </button>
        </div>

        <div className="bg-white rounded-lg shadow overflow-hidden">
          {!sharedEmails || sharedEmails.length === 0 ? (
            <div className="p-6 text-center text-gray-500">
              No shared email accounts configured. Add one to get started.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="min-w-full divide-y divide-gray-200">
                <thead className="bg-gray-50">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Email Account
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Provider
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Status
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody className="bg-white divide-y divide-gray-200">
                  {sharedEmails.map((email) => (
                    <tr key={email.id}>
                      <td className="px-6 py-4 whitespace-nowrap">
                        <div className="flex items-center">
                          <Mail className="w-5 h-5 text-gray-400 mr-3" />
                          <div>
                            <div className="text-sm font-medium text-gray-900">
                              {email.email_address}
                            </div>
                            {email.email_name && (
                              <div className="text-sm text-gray-500">{email.email_name}</div>
                            )}
                          </div>
                        </div>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                        {email.email_provider}
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap">
                        <div className="flex items-center">
                          {getConnectionStatusIcon(email)}
                          <span className="ml-2 text-sm">
                            {email.connection_test_passed === true
                              ? 'Connected'
                              : email.connection_test_passed === false
                              ? 'Failed'
                              : 'Not tested'}
                          </span>
                        </div>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm font-medium">
                        <div className="flex items-center space-x-2">
                          <button
                            onClick={() => handleTestConnection(email.id)}
                            className="text-blue-600 hover:text-blue-900"
                            title="Test Connection"
                          >
                            <Settings className="w-4 h-4" />
                          </button>
                          <button
                            onClick={() => handleEditSharedEmail(email)}
                            className="text-green-600 hover:text-green-900"
                            title="Edit"
                          >
                            <Settings className="w-4 h-4" />
                          </button>
                          <button
                            onClick={() => handleDeleteSharedEmail(email.id)}
                            className="text-red-600 hover:text-red-900"
                            title="Delete"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {/* Bot Configuration Section */}
      <div>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-xl font-semibold text-gray-900">Bot Configuration</h2>
          <button
            onClick={() => {
              resetFormData(); // Clear any editing state
              setShowCreateForm(true);
            }}
            className="flex items-center px-4 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700"
          >
            <Plus className="w-4 h-4 mr-2" />
            Create New Bot
          </button>
        </div>

        <div className="bg-white rounded-lg shadow overflow-hidden">
          {botConfigs.length === 0 ? (
            <div className="p-6 text-center text-gray-500">
              No bot configurations found. Create one to get started.
            </div>
          ) : (
            <div className="p-6">
              <h3 className="text-lg font-medium text-gray-900 mb-4">
                Bot Configurations ({botConfigs.length})
              </h3>
              <div className="space-y-6">
                {botConfigs.map((botConfig, index) => (
                  <div key={botConfig.id || index} className="border border-gray-200 rounded-lg p-4">
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                      <div>
                        <h4 className="text-sm font-medium text-gray-500">Bot Name</h4>
                        <p className="text-lg font-semibold text-gray-900">{botConfig.bot_name}</p>
                      </div>
                      <div>
                        <h4 className="text-sm font-medium text-gray-500">Bot Alias</h4>
                        <p className="text-lg font-semibold text-gray-900">{botConfig.bot_alias || 'Not set'}</p>
                      </div>
                      <div>
                        <h4 className="text-sm font-medium text-gray-500">Email</h4>
                        <p className="text-lg font-semibold text-gray-900">
                          {botConfig.use_shared_email && botConfig.shared_email_account_id ? (
                            <span className="text-blue-600">
                              {botConfig.bot_alias}+{sharedEmails.find(e => e.id === botConfig.shared_email_account_id)?.email_address || 'Unknown'}
                            </span>
                          ) : (
                            <span className="text-gray-500">{botConfig.bot_email || 'Not configured'}</span>
                          )}
                        </p>
                      </div>
                      <div>
                        <h4 className="text-sm font-medium text-gray-500">Provider</h4>
                        <p className="text-lg font-semibold text-gray-900">{botConfig.email_provider}</p>
                      </div>
                      <div>
                        <h4 className="text-sm font-medium text-gray-500">Status</h4>
                        <div className="flex items-center">
                          {botConfig.connection_test_passed ? (
                            <CheckCircle className="w-4 h-4 text-green-500 mr-2" />
                          ) : botConfig.use_shared_email ? (
                            <CheckCircle className="w-4 h-4 text-blue-500 mr-2" />
                          ) : (
                            <XCircle className="w-4 h-4 text-red-500 mr-2" />
                          )}
                          <span className="text-sm">
                            {botConfig.connection_test_passed ? 'Connected' : 
                             botConfig.use_shared_email ? 'Using Shared Email' : 'Connection issue'}
                          </span>
                        </div>
                      </div>
                      <div>
                        <h4 className="text-sm font-medium text-gray-500">Actions</h4>
                        <div className="flex items-center space-x-2">
                          <button
                            onClick={() => handleEditBot(botConfig)}
                            className="p-2 text-blue-600 hover:bg-blue-50 rounded-md"
                            title="Edit Bot"
                          >
                            <Settings className="w-4 h-4" />
                          </button>
                          <button
                            onClick={() => handleDeleteBot(botConfig.id || '')}
                            className="p-2 text-red-600 hover:bg-red-50 rounded-md"
                            title="Delete Bot"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Create/Edit Bot Modal */}
      {showCreateForm && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-lg max-w-2xl w-full p-6 max-h-[80vh] overflow-y-auto">
            <h3 className="text-lg font-semibold mb-4">
              {editingBot ? 'Edit Bot Configuration' : 'Create New Bot'}
            </h3>
            <form onSubmit={handleCreateBot}>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="md:col-span-2">
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Bot Name
                  </label>
                  <input
                    type="text"
                    value={formData.bot_name}
                    onChange={(e) => setFormData({ ...formData, bot_name: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    required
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
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    placeholder="e.g., support, sales, hr"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Use Shared Email
                  </label>
                  <input
                    type="checkbox"
                    checked={formData.use_shared_email}
                    onChange={(e) => setFormData({ ...formData, use_shared_email: e.target.checked })}
                    className="rounded"
                  />
                </div>
                {formData.use_shared_email && (
                  <div className="md:col-span-2">
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Shared Email Account
                    </label>
                    <select
                      value={formData.shared_email_account_id}
                      onChange={(e) => setFormData({ ...formData, shared_email_account_id: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                      required={formData.use_shared_email}
                    >
                      <option value="">Select a shared email account</option>
                      {sharedEmails.map((email) => (
                        <option key={email.id} value={email.id}>
                          {email.email_address} ({email.email_provider})
                        </option>
                      ))}
                    </select>
                  </div>
                )}
                {!formData.use_shared_email && (
                  <>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Email Username
                      </label>
                      <input
                        type="email"
                        value={formData.email_username}
                        onChange={(e) => setFormData({ ...formData, email_username: e.target.value })}
                        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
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
                        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                        required={!formData.use_shared_email}
                      />
                    </div>
                  </>
                )}
              </div>
              <div className="flex justify-end gap-3 mt-6">
                <button
                  type="button"
                  onClick={() => {
                    setShowCreateForm(false);
                    resetFormData();
                  }}
                  className="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-2 bg-green-600 text-white rounded-md hover:bg-green-700"
                >
                  {editingBot ? 'Update Bot' : 'Create Bot'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Create Email Account Modal */}
      {showEmailForm && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-lg max-w-2xl w-full p-6 max-h-[80vh] overflow-y-auto">
            <h3 className="text-lg font-semibold mb-4">Add Shared Email Account</h3>
            <form onSubmit={handleCreateSharedEmail}>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="md:col-span-2">
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Email Address
                  </label>
                  <input
                    type="email"
                    value={emailFormData.email_address}
                    onChange={(e) => setEmailFormData({ ...emailFormData, email_address: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    required
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Display Name
                  </label>
                  <input
                    type="text"
                    value={emailFormData.email_name}
                    onChange={(e) => setEmailFormData({ ...emailFormData, email_name: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Provider
                  </label>
                  <select
                    value={emailFormData.email_provider}
                    onChange={(e) => handleProviderChange(e.target.value as CreateSharedEmailAccountRequest['email_provider'])}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="gmail">Gmail</option>
                    <option value="outlook">Outlook</option>
                    <option value="imap">Custom IMAP</option>
                    <option value="exchange">Exchange</option>
                  </select>
                  
                  {/* Help text for the selected provider */}
                  {emailFormData.email_provider && (
                    <div className="mt-2 p-3 bg-blue-50 border border-blue-200 rounded-md">
                      <p className="text-sm text-blue-800">
                        {BotConfigurationService.getProviderConfigs()[emailFormData.email_provider as keyof ReturnType<typeof BotConfigurationService.getProviderConfigs>].help_text}
                      </p>
                    </div>
                  )}
                </div>
                
                {/* Show additional fields for custom IMAP and Exchange */}
                {(emailFormData.email_provider === 'imap' || emailFormData.email_provider === 'exchange') && (
                  <>
                    <div className="md:col-span-2">
                      <h4 className="text-sm font-medium text-gray-900 mb-3">IMAP Settings</h4>
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            IMAP Host
                          </label>
                          <input
                            type="text"
                            value={emailFormData.imap_host}
                            onChange={(e) => setEmailFormData({ ...emailFormData, imap_host: e.target.value })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            placeholder="imap.example.com"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            IMAP Port
                          </label>
                          <input
                            type="number"
                            value={emailFormData.imap_port}
                            onChange={(e) => setEmailFormData({ ...emailFormData, imap_port: parseInt(e.target.value) || 993 })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Use SSL
                          </label>
                          <input
                            type="checkbox"
                            checked={emailFormData.imap_use_ssl}
                            onChange={(e) => setEmailFormData({ ...emailFormData, imap_use_ssl: e.target.checked })}
                            className="rounded mt-3"
                          />
                        </div>
                      </div>
                    </div>
                    
                    <div className="md:col-span-2">
                      <h4 className="text-sm font-medium text-gray-900 mb-3">SMTP Settings</h4>
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            SMTP Host
                          </label>
                          <input
                            type="text"
                            value={emailFormData.smtp_host}
                            onChange={(e) => setEmailFormData({ ...emailFormData, smtp_host: e.target.value })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            placeholder="smtp.example.com"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            SMTP Port
                          </label>
                          <input
                            type="number"
                            value={emailFormData.smtp_port}
                            onChange={(e) => setEmailFormData({ ...emailFormData, smtp_port: parseInt(e.target.value) || 587 })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Use SSL
                          </label>
                          <input
                            type="checkbox"
                            checked={emailFormData.smtp_use_ssl}
                            onChange={(e) => setEmailFormData({ ...emailFormData, smtp_use_ssl: e.target.checked })}
                            className="rounded mt-3"
                          />
                        </div>
                      </div>
                    </div>
                  </>
                )}
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Password
                  </label>
                  <input
                    type="password"
                    value={emailFormData.email_password}
                    onChange={(e) => setEmailFormData({ ...emailFormData, email_password: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    required
                  />
                </div>
              </div>
              <div className="flex justify-end gap-3 mt-6">
                <button
                  type="button"
                  onClick={() => setShowEmailForm(false)}
                  className="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
                >
                  Add Email Account
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Edit Email Account Modal */}
      {showEditEmailForm && editingEmail && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-lg max-w-2xl w-full p-6 max-h-[80vh] overflow-y-auto">
            <h3 className="text-lg font-semibold mb-4">Edit Shared Email Account</h3>
            <form onSubmit={handleUpdateSharedEmail}>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="md:col-span-2">
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Email Address
                  </label>
                  <input
                    type="email"
                    value={emailFormData.email_address}
                    onChange={(e) => setEmailFormData({ ...emailFormData, email_address: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    required
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Display Name
                  </label>
                  <input
                    type="text"
                    value={emailFormData.email_name}
                    onChange={(e) => setEmailFormData({ ...emailFormData, email_name: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Provider
                  </label>
                  <select
                    value={emailFormData.email_provider}
                    onChange={(e) => handleProviderChange(e.target.value as CreateSharedEmailAccountRequest['email_provider'])}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="gmail">Gmail</option>
                    <option value="outlook">Outlook</option>
                    <option value="imap">Custom IMAP</option>
                    <option value="exchange">Exchange</option>
                  </select>
                </div>
                
                {/* Show additional fields for custom IMAP and Exchange */}
                {(emailFormData.email_provider === 'imap' || emailFormData.email_provider === 'exchange') && (
                  <>
                    <div className="md:col-span-2">
                      <h4 className="text-sm font-medium text-gray-900 mb-3">IMAP Settings</h4>
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            IMAP Host
                          </label>
                          <input
                            type="text"
                            value={emailFormData.imap_host}
                            onChange={(e) => setEmailFormData({ ...emailFormData, imap_host: e.target.value })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            placeholder="imap.example.com"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            IMAP Port
                          </label>
                          <input
                            type="number"
                            value={emailFormData.imap_port}
                            onChange={(e) => setEmailFormData({ ...emailFormData, imap_port: parseInt(e.target.value) || 993 })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Use SSL
                          </label>
                          <input
                            type="checkbox"
                            checked={emailFormData.imap_use_ssl}
                            onChange={(e) => setEmailFormData({ ...emailFormData, imap_use_ssl: e.target.checked })}
                            className="rounded mt-3"
                          />
                        </div>
                      </div>
                    </div>
                    
                    <div className="md:col-span-2">
                      <h4 className="text-sm font-medium text-gray-900 mb-3">SMTP Settings</h4>
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            SMTP Host
                          </label>
                          <input
                            type="text"
                            value={emailFormData.smtp_host}
                            onChange={(e) => setEmailFormData({ ...emailFormData, smtp_host: e.target.value })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            placeholder="smtp.example.com"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            SMTP Port
                          </label>
                          <input
                            type="number"
                            value={emailFormData.smtp_port}
                            onChange={(e) => setEmailFormData({ ...emailFormData, smtp_port: parseInt(e.target.value) || 587 })}
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-2">
                            Use SSL
                          </label>
                          <input
                            type="checkbox"
                            checked={emailFormData.smtp_use_ssl}
                            onChange={(e) => setEmailFormData({ ...emailFormData, smtp_use_ssl: e.target.checked })}
                            className="rounded mt-3"
                          />
                        </div>
                      </div>
                    </div>
                  </>
                )}
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Password (leave blank to keep current)
                  </label>
                  <input
                    type="password"
                    value={emailFormData.email_password}
                    onChange={(e) => setEmailFormData({ ...emailFormData, email_password: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    placeholder="Enter new password or leave blank"
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Active
                  </label>
                  <input
                    type="checkbox"
                    checked={emailFormData.is_active}
                    onChange={(e) => setEmailFormData({ ...emailFormData, is_active: e.target.checked })}
                    className="rounded mt-3"
                  />
                </div>
              </div>
              <div className="flex justify-end gap-3 mt-6">
                <button
                  type="button"
                  onClick={() => {
                    setShowEditEmailForm(false);
                    setEditingEmail(null);
                  }}
                  className="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
                >
                  Update Email Account
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Template Configuration Modal */}
      {showTemplateModal && selectedTemplate && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-lg max-w-2xl w-full p-6 max-h-[80vh] overflow-y-auto">
            <h3 className="text-lg font-semibold mb-4">
              Configure {selectedTemplate.template_name}
            </h3>
            <div className="mb-4 p-4 bg-gray-50 rounded-lg">
              <div className="flex items-center mb-2">
                <span className="text-2xl mr-3">{botTemplateService.getTemplatePurposeIcon(selectedTemplate.bot_purpose)}</span>
                <div>
                  <h4 className="font-medium">{selectedTemplate.template_name}</h4>
                  <p className="text-sm text-gray-600">{selectedTemplate.template_description}</p>
                </div>
              </div>
            </div>
            
            <form onSubmit={handleTemplateFormSubmit}>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="md:col-span-2">
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Bot Name (optional - will use template default if empty)
                  </label>
                  <input
                    type="text"
                    value={formData.bot_name}
                    onChange={(e) => setFormData({ ...formData, bot_name: e.target.value })}
                    placeholder={selectedTemplate.default_bot_name}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>

                {/* Shared Email Selection */}
                <div className="md:col-span-2">
                  <label className="flex items-center text-sm font-medium text-gray-700 mb-2">
                    <input
                      type="checkbox"
                      checked={formData.use_shared_email}
                      onChange={(e) => setFormData({ ...formData, use_shared_email: e.target.checked })}
                      className="mr-2"
                    />
                    Use Shared Email Account
                  </label>
                  {formData.use_shared_email && (
                    <select
                      value={formData.shared_email_account_id}
                      onChange={(e) => setFormData({ ...formData, shared_email_account_id: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                      required
                    >
                      <option value="">Select a shared email account</option>
                      {sharedEmails.map((email) => (
                        <option key={email.id} value={email.id}>
                          {email.email_address} ({email.email_name})
                        </option>
                      ))}
                    </select>
                  )}
                </div>

                {/* Direct Email Configuration (if not using shared email) */}
                {!formData.use_shared_email && (
                  <>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Email Address
                      </label>
                      <input
                        type="email"
                        value={formData.email_username}
                        onChange={(e) => setFormData({ ...formData, email_username: e.target.value })}
                        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                        required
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
                        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                        required
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Email Provider
                      </label>
                      <select
                        value={formData.email_provider}
                        onChange={(e) => {
                          const provider = e.target.value as 'gmail' | 'outlook' | 'imap' | 'exchange';
                          setFormData({ ...formData, email_provider: provider });
                        }}
                        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                      >
                        <option value="gmail">Gmail</option>
                        <option value="outlook">Outlook</option>
                        <option value="imap">Custom IMAP</option>
                        <option value="exchange">Exchange</option>
                      </select>
                    </div>
                  </>
                )}
              </div>

              <div className="flex justify-end gap-3 mt-6">
                <button
                  type="button"
                  onClick={() => {
                    setShowTemplateModal(false);
                    setSelectedTemplate(null);
                    resetFormData();
                  }}
                  className="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
                >
                  Create Bot from Template
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Template Configuration Modal */}
      <TemplateConfigurationModal
        template={selectedTemplate}
        isOpen={showTemplateModal}
        onClose={() => {
          setShowTemplateModal(false);
          setSelectedTemplate(null);
        }}
        onConfirm={handleTemplateConfiguration}
        sharedEmails={sharedEmails}
      />
    </div>
  );
};

export default BotsPage;
