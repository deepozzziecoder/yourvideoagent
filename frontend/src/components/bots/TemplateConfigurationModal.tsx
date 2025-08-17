import React, { useState } from 'react';
import { X, Settings, Mail, Lock, Globe } from 'lucide-react';
import type { BotTemplate } from '../../services/botTemplateService';
import botTemplateService from '../../services/botTemplateService';
import type { SharedEmailAccount } from '../../services/sharedEmailService';

interface TemplateConfigurationModalProps {
  template: BotTemplate | null;
  isOpen: boolean;
  onClose: () => void;
  onConfirm: (config: TemplateConfiguration) => void;
  sharedEmails: SharedEmailAccount[];
}

export interface TemplateConfiguration {
  templateId: string;
  botName: string;
  botDisplayName: string;
  useSharedEmail: boolean;
  sharedEmailAccountId?: string;
  emailAddress?: string;
  emailPassword?: string;
  emailProvider?: 'gmail' | 'outlook' | 'imap' | 'exchange';
  customInstructions?: string;
  customSystemPrompt?: string;
  temperature?: number;
  maxTokens?: number;
}

const TemplateConfigurationModal: React.FC<TemplateConfigurationModalProps> = ({
  template,
  isOpen,
  onClose,
  onConfirm,
  sharedEmails
}) => {
  const [config, setConfig] = useState<TemplateConfiguration>({
    templateId: '',
    botName: '',
    botDisplayName: '',
    useSharedEmail: true,
    emailProvider: 'gmail',
    temperature: 0.5,
    maxTokens: 1500
  });

  const [showAdvanced, setShowAdvanced] = useState(false);

  React.useEffect(() => {
    if (template) {
      setConfig({
        templateId: template.id,
        botName: template.default_bot_name,
        botDisplayName: template.default_display_name,
        useSharedEmail: true,
        emailProvider: 'gmail',
        temperature: template.recommended_temperature,
        maxTokens: template.recommended_max_tokens,
        customInstructions: template.default_instructions,
        customSystemPrompt: template.default_system_prompt
      });
    }
  }, [template]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onConfirm(config);
    onClose();
  };

  if (!isOpen || !template) return null;

  // Get icon and color from botTemplateService
  const purposeIcon = botTemplateService.getTemplatePurposeIcon(template.bot_purpose);
  const purposeColor = botTemplateService.getTemplatePurposeColor(template.bot_purpose);

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div className="bg-white rounded-lg max-w-4xl w-full max-h-[90vh] overflow-y-auto">
        {/* Header */}
        <div className="p-6 border-b border-gray-200">
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-4">
              <div className={`p-3 rounded-lg ${purposeColor}`}>
                <span className="text-2xl">{purposeIcon}</span>
              </div>
              <div>
                <h2 className="text-xl font-semibold text-gray-900">Configure {template.template_name}</h2>
                <p className="text-sm text-gray-600">{template.template_description}</p>
              </div>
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
                      value={config.botName}
                      onChange={(e) => setConfig({ ...config, botName: e.target.value })}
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
                      value={config.botDisplayName}
                      onChange={(e) => setConfig({ ...config, botDisplayName: e.target.value })}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                      required
                    />
                  </div>
                </div>
              </div>

              {/* Email Configuration */}
              <div>
                <h3 className="text-lg font-medium text-gray-900 mb-4 flex items-center">
                  <Mail className="h-5 w-5 mr-2" />
                  Email Configuration
                </h3>
                
                <div className="space-y-4">
                  <div className="flex items-center space-x-3">
                    <input
                      type="checkbox"
                      id="useSharedEmail"
                      checked={config.useSharedEmail}
                      onChange={(e) => setConfig({ ...config, useSharedEmail: e.target.checked })}
                      className="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                    />
                    <label htmlFor="useSharedEmail" className="text-sm font-medium text-gray-700">
                      Use Shared Email Account
                    </label>
                  </div>

                  {config.useSharedEmail ? (
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Select Shared Email
                      </label>
                      <select
                        value={config.sharedEmailAccountId || ''}
                        onChange={(e) => setConfig({ ...config, sharedEmailAccountId: e.target.value })}
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        required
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
                          value={config.emailAddress || ''}
                          onChange={(e) => setConfig({ ...config, emailAddress: e.target.value })}
                          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                          required={!config.useSharedEmail}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Email Password
                        </label>
                        <input
                          type="password"
                          value={config.emailPassword || ''}
                          onChange={(e) => setConfig({ ...config, emailPassword: e.target.value })}
                          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                          required={!config.useSharedEmail}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Email Provider
                        </label>
                        <select
                          value={config.emailProvider}
                          onChange={(e) => setConfig({ ...config, emailProvider: e.target.value as 'gmail' | 'outlook' | 'imap' | 'exchange' })}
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

            {/* Right Column - Template Details & Advanced */}
            <div className="space-y-6">
              {/* Template Details */}
              <div className="bg-gray-50 p-4 rounded-lg">
                <h4 className="font-medium text-gray-900 mb-2">Template Details</h4>
                <div className="space-y-2 text-sm text-gray-600">
                  <div className="flex justify-between">
                    <span>Purpose:</span>
                    <span className="font-medium capitalize">{template.bot_purpose.replace('_', ' ')}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>AI Model:</span>
                    <span className="font-medium">{template.recommended_ai_model}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>Meeting Goals:</span>
                    <span className="font-medium">{template.default_meeting_goals.length} defined</span>
                  </div>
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
                    <div className="grid grid-cols-2 gap-4">
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Temperature ({config.temperature})
                        </label>
                        <input
                          type="range"
                          min="0"
                          max="1"
                          step="0.1"
                          value={config.temperature}
                          onChange={(e) => setConfig({ ...config, temperature: parseFloat(e.target.value) })}
                          className="w-full"
                        />
                        <div className="flex justify-between text-xs text-gray-500 mt-1">
                          <span>Focused</span>
                          <span>Creative</span>
                        </div>
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          Max Tokens
                        </label>
                        <input
                          type="number"
                          min="100"
                          max="4000"
                          value={config.maxTokens}
                          onChange={(e) => setConfig({ ...config, maxTokens: parseInt(e.target.value) })}
                          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        />
                      </div>
                    </div>

                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Custom Instructions (Optional)
                      </label>
                      <textarea
                        value={config.customInstructions || ''}
                        onChange={(e) => setConfig({ ...config, customInstructions: e.target.value })}
                        rows={3}
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        placeholder="Override default instructions..."
                      />
                    </div>

                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-2">
                        Custom System Prompt (Optional)
                      </label>
                      <textarea
                        value={config.customSystemPrompt || ''}
                        onChange={(e) => setConfig({ ...config, customSystemPrompt: e.target.value })}
                        rows={4}
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                        placeholder="Override default system prompt..."
                      />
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
              Create Bot from Template
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default TemplateConfigurationModal;
