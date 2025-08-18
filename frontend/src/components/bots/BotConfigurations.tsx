import React from 'react';
import { Plus, Trash2, Settings, CheckCircle, XCircle } from 'lucide-react';
import type { BotConfiguration } from '../../services/botConfigurationService';
import type { SharedEmailAccount } from '../../services/sharedEmailService';

interface BotConfigurationsProps {
  botConfigs: BotConfiguration[];
  sharedEmails: SharedEmailAccount[];
  onCreateBot: () => void;
  onEditBot: (botConfig: BotConfiguration) => void;
  onDeleteBot: (botId: string, botName: string) => void;
}

const BotConfigurations: React.FC<BotConfigurationsProps> = ({
  botConfigs,
  sharedEmails,
  onCreateBot,
  onEditBot,
  onDeleteBot
}) => {
  return (
    <div>
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-xl font-semibold text-gray-900">Bot Configurations</h2>
        <button
          onClick={onCreateBot}
          className="flex items-center px-4 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700"
        >
          <Plus className="w-4 h-4 mr-2" />
          Create Custom Bot
        </button>
      </div>

      <div className="bg-white rounded-lg shadow overflow-hidden">
        {botConfigs.length === 0 ? (
          <div className="p-6 text-center text-gray-500">
            <div className="text-center py-12">
              <div className="mx-auto h-12 w-12 text-gray-400 mb-4">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M9.75 17L9 20l-1 1h8l-1-1-.75-3M3 13h18M5 17h14a2 2 0 002-2V5a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                </svg>
              </div>
              <h3 className="text-lg font-medium text-gray-900 mb-2">No bot configurations</h3>
              <p className="text-gray-600 mb-4">
                Create your first bot configuration or use one of our templates above to get started.
              </p>
              <button
                onClick={onCreateBot}
                className="inline-flex items-center px-4 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700"
              >
                <Plus className="w-4 h-4 mr-2" />
                Create Your First Bot
              </button>
            </div>
          </div>
        ) : (
          <div className="p-6">
            <h3 className="text-lg font-medium text-gray-900 mb-4">
              Active Bots ({botConfigs.length})
            </h3>
            <div className="space-y-6">
              {botConfigs.map((botConfig, index) => (
                <div key={botConfig.id || index} className="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow">
                  <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                    <div>
                      <h4 className="text-sm font-medium text-gray-500">Bot Name</h4>
                      <p className="text-lg font-semibold text-gray-900">{botConfig.bot_name}</p>
                      {botConfig.bot_display_name && botConfig.bot_display_name !== botConfig.bot_name && (
                        <p className="text-sm text-gray-600">Display: {botConfig.bot_display_name}</p>
                      )}
                    </div>
                    
                    <div>
                      <h4 className="text-sm font-medium text-gray-500">Bot Alias</h4>
                      <p className="text-lg font-semibold text-gray-900">{botConfig.bot_alias || 'Not set'}</p>
                    </div>
                    
                    <div>
                      <h4 className="text-sm font-medium text-gray-500">Email Configuration</h4>
                      <div className="space-y-1">
                        {botConfig.use_shared_email && botConfig.shared_email_account_id ? (
                          <div>
                            <p className="text-sm font-medium text-blue-600">
                              Shared Email: {botConfig.bot_alias}+{sharedEmails.find(e => e.id === botConfig.shared_email_account_id)?.email_address || 'Unknown'}
                            </p>
                            <p className="text-xs text-gray-500">Using shared email account</p>
                          </div>
                        ) : (
                          <div>
                            <p className="text-sm font-medium text-gray-900">{botConfig.bot_email || 'Not configured'}</p>
                            <p className="text-xs text-gray-500">Direct email connection</p>
                          </div>
                        )}
                      </div>
                    </div>
                    
                    <div>
                      <h4 className="text-sm font-medium text-gray-500">Provider</h4>
                      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 capitalize">
                        {botConfig.email_provider}
                      </span>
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
                          onClick={() => onEditBot(botConfig)}
                          className="p-2 text-blue-600 hover:bg-blue-50 rounded-md transition-colors"
                          title="Edit Bot Configuration"
                        >
                          <Settings className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => {
                            console.log('🗑️ Delete button clicked for bot:', {
                              id: botConfig.id,
                              name: botConfig.bot_name,
                              email: botConfig.bot_email
                            });
                            onDeleteBot(botConfig.id || '', botConfig.bot_name);
                          }}
                          className="p-2 text-red-600 hover:bg-red-50 rounded-md transition-colors"
                          title="Delete Bot"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </div>
                  </div>

                  {/* Additional Details Section */}
                  {(botConfig.bot_purpose || botConfig.ai_model || botConfig.meeting_goals) && (
                    <div className="mt-4 pt-4 border-t border-gray-200">
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
                        {botConfig.bot_purpose && (
                          <div>
                            <span className="font-medium text-gray-500">Purpose:</span>
                            <span className="ml-2 text-gray-700 capitalize">{botConfig.bot_purpose.replace('_', ' ')}</span>
                          </div>
                        )}
                        {botConfig.ai_model && (
                          <div>
                            <span className="font-medium text-gray-500">AI Model:</span>
                            <span className="ml-2 text-gray-700">{botConfig.ai_model}</span>
                          </div>
                        )}
                        {botConfig.meeting_goals && botConfig.meeting_goals.length > 0 && (
                          <div>
                            <span className="font-medium text-gray-500">Goals:</span>
                            <span className="ml-2 text-gray-700">{botConfig.meeting_goals.length} configured</span>
                          </div>
                        )}
                      </div>
                    </div>
                  )}
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default BotConfigurations;
