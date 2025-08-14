import { useState, useEffect } from 'react';
import { Shield, Mail, Settings, Activity, AlertCircle, CheckCircle, Loader } from 'lucide-react';
import botConfigService, { type BotConfiguration, type EmailStats, BotConfigurationService } from '../services/botConfigurationService';

// Get provider configurations with fallback
const PROVIDER_CONFIGS = (() => {
  try {
    return BotConfigurationService.getProviderConfigs();
  } catch (error) {
    console.warn('Failed to load provider configs, using fallback:', error);
    return {
      gmail: {
        name: 'Gmail',
        imap_host: 'imap.gmail.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp.gmail.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Use an App Password instead of your regular password for security.'
      },
      outlook: {
        name: 'Outlook/Hotmail',
        imap_host: 'outlook.office365.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp-mail.outlook.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Make sure IMAP is enabled in your Outlook settings.'
      },
      imap: {
        name: 'Custom IMAP',
        imap_host: '',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: '',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Enter your email provider\'s IMAP and SMTP settings.'
      },
      exchange: {
        name: 'Exchange Server',
        imap_host: '',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: '',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Contact your IT department for Exchange server settings.'
      }
    };
  }
})();

export default function BotConfigurationPage() {
  const [config, setConfig] = useState<BotConfiguration>({
    bot_email: '',
    bot_name: '',
    bot_display_name: '',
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
    subject_keywords: BotConfigurationService.getDefaultSubjectKeywords()
  });

  const [stats, setStats] = useState<EmailStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [testing, setTesting] = useState(false);
  const [saving, setSaving] = useState(false);
  const [hasExistingConfig, setHasExistingConfig] = useState(false);
  const [testResult, setTestResult] = useState<{ success: boolean; message: string } | null>(null);
  const [activeTab, setActiveTab] = useState<'configuration' | 'monitoring' | 'patterns'>('configuration');

  useEffect(() => {
    loadBotConfiguration();
  }, []);

  useEffect(() => {
    if (hasExistingConfig && activeTab === 'monitoring') {
      loadEmailStats();
    }
  }, [hasExistingConfig, activeTab]);

  useEffect(() => {
    // Update IMAP/SMTP settings when provider changes
    const providerConfig = PROVIDER_CONFIGS[config.email_provider];
    setConfig(prev => ({
      ...prev,
      imap_host: providerConfig.imap_host,
      imap_port: providerConfig.imap_port,
      imap_use_ssl: providerConfig.imap_use_ssl,
      smtp_host: providerConfig.smtp_host,
      smtp_port: providerConfig.smtp_port,
      smtp_use_ssl: providerConfig.smtp_use_ssl
    }));
  }, [config.email_provider]);

  const loadBotConfiguration = async () => {
    setLoading(true);
    try {
      const data = await botConfigService.getBotConfiguration();
      
      if (data) {
        setConfig({
          ...data,
          email_password: '', // Don't show encrypted password
          meeting_url_patterns: data.meeting_url_patterns || BotConfigurationService.getDefaultMeetingPatterns(),
          subject_keywords: data.subject_keywords || BotConfigurationService.getDefaultSubjectKeywords()
        });
        setHasExistingConfig(true);
      } else {
        setHasExistingConfig(false);
      }
    } catch (error) {
      console.error('Error loading bot configuration:', error);
    } finally {
      setLoading(false);
    }
  };

  const loadEmailStats = async () => {
    try {
      const data = await botConfigService.getEmailStats(7);
      setStats(data);
    } catch (error) {
      console.error('Error loading email stats:', error);
    }
  };

  const handleSave = async () => {
    setSaving(true);
    setTestResult(null);

    // Basic validation
    if (!config.bot_email.trim()) {
      setTestResult({
        success: false,
        message: 'Bot email is required'
      });
      setSaving(false);
      return;
    }

    // Email format validation
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!emailRegex.test(config.bot_email)) {
      setTestResult({
        success: false,
        message: 'Invalid email format'
      });
      setSaving(false);
      return;
    }

    if (!config.bot_name.trim()) {
      setTestResult({
        success: false,
        message: 'Bot name is required'
      });
      setSaving(false);
      return;
    }

    if (!config.email_username.trim()) {
      setTestResult({
        success: false,
        message: 'Email username is required'
      });
      setSaving(false);
      return;
    }

    if (!hasExistingConfig && !config.email_password.trim()) {
      setTestResult({
        success: false,
        message: 'Email password is required'
      });
      setSaving(false);
      return;
    }

    try {
      const data = hasExistingConfig 
        ? await botConfigService.updateBotConfiguration(config)
        : await botConfigService.createBotConfiguration(config);
      
      setConfig({
        ...data,
        email_password: '', // Don't show encrypted password
      });
      setHasExistingConfig(true);
      setTestResult({
        success: true,
        message: 'Bot configuration saved successfully!'
      });
    } catch (error) {
      setTestResult({
        success: false,
        message: `Failed to save configuration: ${error}`
      });
    } finally {
      setSaving(false);
    }
  };

  const handleTestConnection = async () => {
    setTesting(true);
    setTestResult(null);

    try {
      const data = await botConfigService.testConnection();
      setTestResult({
        success: data.connection_successful,
        message: data.connection_successful 
          ? 'Email connection successful!' 
          : data.error || 'Connection failed'
      });
    } catch (error) {
      setTestResult({
        success: false,
        message: `Error testing connection: ${error}`
      });
    } finally {
      setTesting(false);
    }
  };

  const handleDeleteConfiguration = async () => {
    if (!confirm('Are you sure you want to delete the bot configuration? This will stop all email monitoring.')) {
      return;
    }

    setLoading(true);
    try {
      await botConfigService.deleteBotConfiguration();
      setHasExistingConfig(false);
      setConfig({
        ...config,
        bot_email: '',
        bot_name: '',
        email_username: '',
        email_password: ''
      });
      setTestResult({
        success: true,
        message: 'Bot configuration deleted successfully!'
      });
    } catch (error) {
      setTestResult({
        success: false,
        message: `Error deleting configuration: ${error}`
      });
    } finally {
      setLoading(false);
    }
  };

  const handleArrayFieldChange = (field: 'meeting_url_patterns' | 'subject_keywords', value: string) => {
    const items = value.split('\n').filter(item => item.trim());
    setConfig(prev => ({
      ...prev,
      [field]: items
    }));
  };

  if (loading) {
    return (
      <div className="max-w-4xl mx-auto p-6">
        <div className="flex items-center justify-center py-12">
          <Loader className="h-8 w-8 animate-spin text-blue-600" />
          <span className="ml-3 text-lg">Loading bot configuration...</span>
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto p-6">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-gray-900 flex items-center">
          <Shield className="mr-3 h-8 w-8 text-blue-600" />
          Bot Email Configuration
        </h1>
        <p className="mt-2 text-gray-600">
          Configure your organization's bot email address to automatically detect and join meetings from calendar invites.
        </p>
      </div>

      {/* Tab Navigation */}
      <div className="border-b border-gray-200 mb-6">
        <nav className="-mb-px flex space-x-8">
          <button
            onClick={() => setActiveTab('configuration')}
            className={`py-2 px-1 border-b-2 font-medium text-sm ${
              activeTab === 'configuration'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            }`}
          >
            <Settings className="inline h-4 w-4 mr-2" />
            Configuration
          </button>
          {hasExistingConfig && (
            <>
              <button
                onClick={() => setActiveTab('monitoring')}
                className={`py-2 px-1 border-b-2 font-medium text-sm ${
                  activeTab === 'monitoring'
                    ? 'border-blue-500 text-blue-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                <Activity className="inline h-4 w-4 mr-2" />
                Monitoring
              </button>
              <button
                onClick={() => setActiveTab('patterns')}
                className={`py-2 px-1 border-b-2 font-medium text-sm ${
                  activeTab === 'patterns'
                    ? 'border-blue-500 text-blue-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                <Mail className="inline h-4 w-4 mr-2" />
                Detection Patterns
              </button>
            </>
          )}
        </nav>
      </div>

      {/* Test Result Alert */}
      {testResult && (
        <div className={`mb-6 p-4 rounded-md ${
          testResult.success ? 'bg-green-50 border border-green-200' : 'bg-red-50 border border-red-200'
        }`}>
          <div className="flex">
            {testResult.success ? (
              <CheckCircle className="h-5 w-5 text-green-400" />
            ) : (
              <AlertCircle className="h-5 w-5 text-red-400" />
            )}
            <div className="ml-3">
              <p className={`text-sm font-medium ${
                testResult.success ? 'text-green-800' : 'text-red-800'
              }`}>
                {testResult.message}
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Configuration Tab */}
      {activeTab === 'configuration' && (
        <div className="space-y-6">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Bot Identity</h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label htmlFor="bot-email" className="block text-sm font-medium text-gray-700">Bot Email Address</label>
                <input
                  id="bot-email"
                  type="email"
                  value={config.bot_email}
                  onChange={(e) => setConfig(prev => ({ ...prev, bot_email: e.target.value }))}
                  placeholder="ai-assistant@company.com"
                  className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                />
                <p className="text-xs text-gray-500 mt-1">The email address that will receive meeting invites</p>
              </div>
              <div>
                <label htmlFor="bot-name" className="block text-sm font-medium text-gray-700">Bot Name</label>
                <input
                  id="bot-name"
                  type="text"
                  value={config.bot_name}
                  onChange={(e) => setConfig(prev => ({ ...prev, bot_name: e.target.value }))}
                  placeholder="AI Meeting Assistant"
                  className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                />
              </div>
            </div>
          </div>

          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Email Provider Settings</h2>
            
            <div className="mb-4">
              <label htmlFor="email-provider" className="block text-sm font-medium text-gray-700">Email Provider</label>
              <select
                id="email-provider"
                value={config.email_provider}
                onChange={(e) => setConfig(prev => ({ ...prev, email_provider: e.target.value as any }))}
                className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
              >
                {Object.entries(PROVIDER_CONFIGS).map(([key, provider]) => (
                  <option key={key} value={key}>{provider.name}</option>
                ))}
              </select>
              <p className="text-xs text-gray-500 mt-1">
                {PROVIDER_CONFIGS[config.email_provider]?.help_text || 'Select a provider for more information.'}
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label htmlFor="email-username" className="block text-sm font-medium text-gray-700">Email Username</label>
                <input
                  id="email-username"
                  type="email"
                  value={config.email_username}
                  onChange={(e) => setConfig(prev => ({ ...prev, email_username: e.target.value }))}
                  placeholder="username@domain.com"
                  className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                />
              </div>
              <div>
                <label htmlFor="email-password" className="block text-sm font-medium text-gray-700">Email Password</label>
                <input
                  id="email-password"
                  type="password"
                  value={config.email_password}
                  onChange={(e) => setConfig(prev => ({ ...prev, email_password: e.target.value }))}
                  placeholder={hasExistingConfig ? "Leave blank to keep current password" : "Enter password"}
                  className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                />
                <p className="text-xs text-gray-500 mt-1">
                  {config.email_provider === 'gmail' ? 'Use an App Password for Gmail' : 'Your email account password'}
                </p>
              </div>
            </div>

            {config.email_provider === 'imap' && (
              <div className="mt-4 grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700">IMAP Host</label>
                  <input
                    type="text"
                    value={config.imap_host}
                    onChange={(e) => setConfig(prev => ({ ...prev, imap_host: e.target.value }))}
                    placeholder="imap.yourdomain.com"
                    className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700">IMAP Port</label>
                  <input
                    type="number"
                    value={config.imap_port}
                    onChange={(e) => setConfig(prev => ({ ...prev, imap_port: parseInt(e.target.value) }))}
                    className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
              </div>
            )}

            <div className="mt-4">
              <label htmlFor="auto-join" className="flex items-center">
                <input
                  id="auto-join"
                  type="checkbox"
                  checked={config.auto_join_meetings}
                  onChange={(e) => setConfig(prev => ({ ...prev, auto_join_meetings: e.target.checked }))}
                  className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                />
                <span className="ml-2 text-sm text-gray-700">Automatically join detected meetings</span>
              </label>
            </div>
          </div>

          <div className="flex justify-between">
            <div className="space-x-3">
              <button
                onClick={handleSave}
                disabled={saving}
                className="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 disabled:opacity-50 flex items-center"
              >
                {saving && <Loader className="h-4 w-4 animate-spin mr-2" />}
                {hasExistingConfig ? 'Update Configuration' : 'Save Configuration'}
              </button>
              {hasExistingConfig && (
                <button
                  onClick={handleTestConnection}
                  disabled={testing}
                  className="border border-gray-300 text-gray-700 px-4 py-2 rounded-md hover:bg-gray-50 disabled:opacity-50 flex items-center"
                >
                  {testing && <Loader className="h-4 w-4 animate-spin mr-2" />}
                  Test Connection
                </button>
              )}
            </div>
            {hasExistingConfig && (
              <button
                onClick={handleDeleteConfiguration}
                className="text-red-600 hover:text-red-700 px-4 py-2"
              >
                Delete Configuration
              </button>
            )}
          </div>
        </div>
      )}

      {/* Monitoring Tab */}
      {activeTab === 'monitoring' && hasExistingConfig && (
        <div className="space-y-6">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Email Processing Statistics (Last 7 Days)</h2>
            {stats ? (
              <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                <div className="bg-blue-50 p-4 rounded-lg">
                  <p className="text-2xl font-bold text-blue-600">{stats.emails_processed}</p>
                  <p className="text-sm text-gray-600">Emails Processed</p>
                </div>
                <div className="bg-green-50 p-4 rounded-lg">
                  <p className="text-2xl font-bold text-green-600">{stats.meetings_detected}</p>
                  <p className="text-sm text-gray-600">Meetings Detected</p>
                </div>
                <div className="bg-purple-50 p-4 rounded-lg">
                  <p className="text-2xl font-bold text-purple-600">{stats.sessions_created}</p>
                  <p className="text-sm text-gray-600">Sessions Created</p>
                </div>
                <div className="bg-gray-50 p-4 rounded-lg">
                  <p className={`text-2xl font-bold ${stats.health_status === 'healthy' ? 'text-green-600' : 'text-red-600'}`}>
                    {stats.health_status === 'healthy' ? '✓' : '✗'}
                  </p>
                  <p className="text-sm text-gray-600">Health Status</p>
                </div>
              </div>
            ) : (
              <div className="flex items-center justify-center py-8">
                <Loader className="h-6 w-6 animate-spin text-blue-600" />
                <span className="ml-3">Loading statistics...</span>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Detection Patterns Tab */}
      {activeTab === 'patterns' && hasExistingConfig && (
        <div className="space-y-6">
          <div className="bg-white shadow rounded-lg p-6">
            <h2 className="text-lg font-medium text-gray-900 mb-4">Meeting Detection Patterns</h2>
            
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700">Subject Keywords</label>
                <textarea
                  value={config.subject_keywords.join('\n')}
                  onChange={(e) => handleArrayFieldChange('subject_keywords', e.target.value)}
                  rows={4}
                  placeholder="meeting&#10;call&#10;interview&#10;demo"
                  className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                />
                <p className="text-xs text-gray-500 mt-1">One keyword per line. Emails containing these words in the subject will be processed.</p>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700">Meeting URL Patterns (Regex)</label>
                <textarea
                  value={config.meeting_url_patterns.join('\n')}
                  onChange={(e) => handleArrayFieldChange('meeting_url_patterns', e.target.value)}
                  rows={6}
                  className="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500 font-mono text-sm"
                />
                <p className="text-xs text-gray-500 mt-1">Regular expressions to match meeting URLs. One pattern per line.</p>
              </div>
            </div>

            <div className="mt-6">
              <button
                onClick={handleSave}
                disabled={saving}
                className="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 disabled:opacity-50 flex items-center"
              >
                {saving && <Loader className="h-4 w-4 animate-spin mr-2" />}
                Update Patterns
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
