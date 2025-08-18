import React, { useState, useEffect } from 'react';
import sharedEmailService, { type SharedEmailAccount, type CreateSharedEmailAccountRequest } from '../services/sharedEmailService';
import botConfigurationService, { type BotConfiguration } from '../services/botConfigurationService';
import botTemplateService, { type BotTemplate } from '../services/botTemplateService';
import TemplateConfigurationModal, { type TemplateConfiguration } from '../components/bots/TemplateConfigurationModal';
import BotTemplates from '../components/bots/BotTemplates';
import SharedEmailAccounts from '../components/bots/SharedEmailAccounts';
import BotConfigurations from '../components/bots/BotConfigurations';
import BotFormModal from '../components/bots/BotFormModal';
import EmailFormModal from '../components/bots/EmailFormModal';

const BotsPage: React.FC = () => {
  const [botConfigs, setBotConfigs] = useState<BotConfiguration[]>([]);
  const [sharedEmails, setSharedEmails] = useState<SharedEmailAccount[]>([]);
  const [botTemplates, setBotTemplates] = useState<BotTemplate[]>([]);
  const [loading, setLoading] = useState(true);
  
  // Modal states
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [showEmailForm, setShowEmailForm] = useState(false);
  const [showEditEmailForm, setShowEditEmailForm] = useState(false);
  const [showTemplateModal, setShowTemplateModal] = useState(false);
  
  // Editing states
  const [selectedTemplate, setSelectedTemplate] = useState<BotTemplate | null>(null);
  const [editingEmail, setEditingEmail] = useState<SharedEmailAccount | null>(null);
  const [editingBot, setEditingBot] = useState<BotConfiguration | null>(null);

  useEffect(() => {
    loadData();
  }, []);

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
      setBotConfigs([]);
      setSharedEmails([]);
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

  // Template handlers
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
        meeting_url_patterns: [],
        subject_keywords: [],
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

  // Bot handlers
  const handleCreateBot = async (botConfig: BotConfiguration) => {
    try {
      if (editingBot) {
        await botConfigurationService.updateBotConfiguration(botConfig);
      } else {
        await botConfigurationService.createBotConfiguration(botConfig);
      }
      
      setShowCreateForm(false);
      setEditingBot(null);
      loadData();
    } catch (error) {
      console.error('Failed to create/update bot:', error);
    }
  };

  const handleEditBot = (botConfig: BotConfiguration) => {
    setEditingBot(botConfig);
    setShowCreateForm(true);
  };

  const handleDeleteBot = async (botId: string, botName: string) => {
    console.log('🗑️ BotsPage handleDeleteBot called with:', { botId, botName });
    
    if (!window.confirm(`Are you sure you want to delete the bot "${botName}"?`)) {
      return;
    }

    try {
      console.log('🗑️ Calling deleteBotConfiguration with botId:', botId);
      await botConfigurationService.deleteBotConfiguration(botId);
      loadData();
      // Show success message
    } catch (error) {
      console.error('Failed to delete bot:', error);
      
      // Show user-friendly error message
      let errorMessage = 'Failed to delete bot configuration';
      if (error instanceof Error) {
        // Extract meaningful error from the response
        if (error.message.includes('not found')) {
          errorMessage = 'Bot configuration not found or already deleted';
        } else if (error.message.includes('Unauthorized')) {
          errorMessage = 'You do not have permission to delete this bot';
        } else if (error.message.includes('Cannot delete bot: This bot has been used in interviews')) {
          errorMessage = 'Cannot delete this bot because it has been used in interviews. The bot must remain available for historical interview data.';
        } else if (error.message.includes('Cannot delete bot')) {
          errorMessage = 'Cannot delete this bot because it is being used by other features. Please contact support if you need to remove it.';
        } else if (error.message.includes('Failed to delete')) {
          errorMessage = 'Unable to delete bot configuration. Please try again later.';
        } else if (error.message.trim()) {
          errorMessage = error.message;
        }
      }
      
      alert(`Error: ${errorMessage}`);
    }
  };

  // Email handlers
  const handleCreateSharedEmail = async (emailData: CreateSharedEmailAccountRequest) => {
    try {
      await sharedEmailService.createSharedEmailAccount(emailData);
      setShowEmailForm(false);
      loadData();
    } catch (error) {
      console.error('Failed to create shared email:', error);
    }
  };

  const handleUpdateSharedEmail = async (emailData: any) => {
    try {
      await sharedEmailService.updateSharedEmailAccount(emailData);
      setShowEditEmailForm(false);
      setEditingEmail(null);
      loadData();
    } catch (error) {
      console.error('Failed to update shared email:', error);
    }
  };

  const handleEditSharedEmail = (email: SharedEmailAccount) => {
    setEditingEmail(email);
    setShowEditEmailForm(true);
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
      <BotTemplates 
        templates={botTemplates}
        onSelectTemplate={handleCreateBotFromTemplate}
      />

      {/* Shared Email Accounts Section */}
      <SharedEmailAccounts
        sharedEmails={sharedEmails}
        onCreateEmail={() => setShowEmailForm(true)}
        onEditEmail={handleEditSharedEmail}
        onDeleteEmail={handleDeleteSharedEmail}
        onTestConnection={handleTestConnection}
      />

      {/* Bot Configuration Section */}
      <BotConfigurations
        botConfigs={botConfigs}
        sharedEmails={sharedEmails}
        onCreateBot={() => {
          setEditingBot(null);
          setShowCreateForm(true);
        }}
        onEditBot={handleEditBot}
        onDeleteBot={handleDeleteBot}
      />

      {/* Modals */}
      
      {/* Create/Edit Bot Modal */}
      <BotFormModal
        isOpen={showCreateForm}
        onClose={() => {
          setShowCreateForm(false);
          setEditingBot(null);
        }}
        onSubmit={handleCreateBot}
        editingBot={editingBot}
        sharedEmails={sharedEmails}
      />

      {/* Create Email Account Modal */}
      <EmailFormModal
        isOpen={showEmailForm}
        onClose={() => setShowEmailForm(false)}
        onSubmit={handleCreateSharedEmail}
      />

      {/* Edit Email Account Modal */}
      <EmailFormModal
        isOpen={showEditEmailForm}
        onClose={() => {
          setShowEditEmailForm(false);
          setEditingEmail(null);
        }}
        onSubmit={handleUpdateSharedEmail}
        editingEmail={editingEmail}
      />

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
