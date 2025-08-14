import React, { useState, useEffect } from 'react';
import { Settings, Save, Bell, Mic, Brain, Users, Eye, EyeOff, Palette, Upload } from 'lucide-react';
import { useBranding } from '../contexts/BrandingContext';
import BrandedLogo from '../components/branding/BrandedLogo';

interface SettingsState {
  // AI Settings
  aiAnalysisEnabled: boolean;
  realTimeInsights: boolean;
  insightSensitivity: string;
  summaryFrequency: string;
  
  // Recording Settings
  autoStartRecording: boolean;
  recordingQuality: string;
  backgroundNoiseSuppression: boolean;
  
  // Notification Settings
  emailNotifications: boolean;
  pushNotifications: boolean;
  insightNotifications: boolean;
  
  // Organization Settings
  organizationName: string;
  primaryColor: string;
  logoUrl: string;
  
  // API Keys (for admin users)
  recallApiKey: string;
  geminiApiKey: string;
}

const SettingsPage: React.FC = () => {
  const { organization, branding, updateBranding, hasFeature } = useBranding();
  
  const [settings, setSettings] = useState<SettingsState>({
    // AI Settings
    aiAnalysisEnabled: true,
    realTimeInsights: true,
    insightSensitivity: 'medium',
    summaryFrequency: 'end_of_session',
    
    // Recording Settings
    autoStartRecording: false,
    recordingQuality: 'high',
    backgroundNoiseSuppression: true,
    
    // Notification Settings
    emailNotifications: true,
    pushNotifications: false,
    insightNotifications: true,
    
    // Organization Settings
    organizationName: branding?.platformName || 'YourVideoAgent',
    primaryColor: branding?.brandColors?.primary || '#3b82f6',
    logoUrl: branding?.logoLightUrl || '',
    
    // API Keys
    recallApiKey: '',
    geminiApiKey: '',
  });

  const [showApiKeys, setShowApiKeys] = useState(false);
  const [isSaving, setIsSaving] = useState(false);

  // Update settings when branding changes
  useEffect(() => {
    if (branding) {
      setSettings(prev => ({
        ...prev,
        organizationName: branding.platformName || 'YourVideoAgent',
        primaryColor: branding.brandColors?.primary || '#3b82f6',
        logoUrl: branding.logoLightUrl || '',
      }));
    }
  }, [branding]);

  const handleSettingChange = (key: keyof SettingsState, value: any) => {
    setSettings(prev => ({ ...prev, [key]: value }));
  };

  const handleSave = async () => {
    setIsSaving(true);
    
    try {
      // Update branding if it has changed
      if (branding) {
        await updateBranding({
          platformName: settings.organizationName,
          brandColors: {
            ...branding.brandColors,
            primary: settings.primaryColor,
          },
          logoLightUrl: settings.logoUrl,
        });
      }
      
      // TODO: Save other settings via API
      console.log('Settings saved:', settings);
    } catch (error) {
      console.error('Failed to save settings:', error);
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-3">
          <Settings className="w-8 h-8 text-primary-600" />
          <h2 className="text-3xl font-bold text-gray-900">Settings</h2>
        </div>
        
        <button
          onClick={handleSave}
          disabled={isSaving}
          className="btn-primary flex items-center space-x-2"
        >
          <Save className="w-4 h-4" />
          <span>{isSaving ? 'Saving...' : 'Save Changes'}</span>
        </button>
      </div>

      {/* AI Analysis Settings */}
      <div className="card">
        <div className="flex items-center space-x-2 mb-4">
          <Brain className="w-5 h-5 text-purple-600" />
          <h3 className="text-lg font-semibold text-gray-900">AI Analysis</h3>
        </div>
        
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <label className="text-sm font-medium text-gray-900">Enable AI Analysis</label>
              <p className="text-sm text-gray-500">Automatically analyze conversations with AI</p>
            </div>
            <label className="relative inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.aiAnalysisEnabled}
                onChange={(e) => handleSettingChange('aiAnalysisEnabled', e.target.checked)}
                className="sr-only peer"
              />
              <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div className="flex items-center justify-between">
            <div>
              <label className="text-sm font-medium text-gray-900">Real-time Insights</label>
              <p className="text-sm text-gray-500">Show insights as the conversation progresses</p>
            </div>
            <label className="relative inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.realTimeInsights}
                onChange={(e) => handleSettingChange('realTimeInsights', e.target.checked)}
                className="sr-only peer"
                disabled={!settings.aiAnalysisEnabled}
              />
              <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600 disabled:opacity-50"></div>
            </label>
          </div>

          <div>
            <label className="text-sm font-medium text-gray-900 block mb-2">Insight Sensitivity</label>
            <select
              value={settings.insightSensitivity}
              onChange={(e) => handleSettingChange('insightSensitivity', e.target.value)}
              disabled={!settings.aiAnalysisEnabled}
              className="input-field disabled:opacity-50"
            >
              <option value="low">Low - Only major insights</option>
              <option value="medium">Medium - Balanced insights</option>
              <option value="high">High - All potential insights</option>
            </select>
          </div>
        </div>
      </div>

      {/* Recording Settings */}
      <div className="card">
        <div className="flex items-center space-x-2 mb-4">
          <Mic className="w-5 h-5 text-green-600" />
          <h3 className="text-lg font-semibold text-gray-900">Recording</h3>
        </div>
        
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <label className="text-sm font-medium text-gray-900">Auto-start Recording</label>
              <p className="text-sm text-gray-500">Automatically start recording when joining meetings</p>
            </div>
            <label className="relative inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.autoStartRecording}
                onChange={(e) => handleSettingChange('autoStartRecording', e.target.checked)}
                className="sr-only peer"
              />
              <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div>
            <label className="text-sm font-medium text-gray-900 block mb-2">Recording Quality</label>
            <select
              value={settings.recordingQuality}
              onChange={(e) => handleSettingChange('recordingQuality', e.target.value)}
              className="input-field"
            >
              <option value="standard">Standard Quality</option>
              <option value="high">High Quality</option>
              <option value="ultra">Ultra Quality</option>
            </select>
          </div>

          <div className="flex items-center justify-between">
            <div>
              <label className="text-sm font-medium text-gray-900">Background Noise Suppression</label>
              <p className="text-sm text-gray-500">Reduce background noise in recordings</p>
            </div>
            <label className="relative inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.backgroundNoiseSuppression}
                onChange={(e) => handleSettingChange('backgroundNoiseSuppression', e.target.checked)}
                className="sr-only peer"
              />
              <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>
        </div>
      </div>

      {/* Notifications */}
      <div className="card">
        <div className="flex items-center space-x-2 mb-4">
          <Bell className="w-5 h-5 text-yellow-600" />
          <h3 className="text-lg font-semibold text-gray-900">Notifications</h3>
        </div>
        
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <label className="text-sm font-medium text-gray-900">Email Notifications</label>
              <p className="text-sm text-gray-500">Receive summaries and important updates via email</p>
            </div>
            <label className="relative inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.emailNotifications}
                onChange={(e) => handleSettingChange('emailNotifications', e.target.checked)}
                className="sr-only peer"
              />
              <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div className="flex items-center justify-between">
            <div>
              <label className="text-sm font-medium text-gray-900">Insight Notifications</label>
              <p className="text-sm text-gray-500">Get notified when new insights are generated</p>
            </div>
            <label className="relative inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.insightNotifications}
                onChange={(e) => handleSettingChange('insightNotifications', e.target.checked)}
                className="sr-only peer"
              />
              <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>
        </div>
      </div>

      {/* Organization Settings */}
      <div className="card">
        <div className="flex items-center space-x-2 mb-4">
          <Palette className="w-5 h-5 text-blue-600" />
          <h3 className="text-lg font-semibold text-gray-900">Branding & Organization</h3>
        </div>
        
        <div className="space-y-6">
          {/* Branding Preview */}
          {hasFeature('custom_branding') && (
            <div className="bg-gray-50 p-4 rounded-lg">
              <label className="text-sm font-medium text-gray-900 block mb-2">Preview</label>
              <div className="bg-white p-4 rounded border">
                <BrandedLogo size="lg" />
                <p className="text-sm text-gray-600 mt-2">
                  This is how your brand will appear to users
                </p>
              </div>
            </div>
          )}

          <div>
            <label className="text-sm font-medium text-gray-900 block mb-2">Organization Name</label>
            <input
              type="text"
              value={settings.organizationName}
              onChange={(e) => handleSettingChange('organizationName', e.target.value)}
              className="input-field"
              placeholder="Your Company Name"
              disabled={!hasFeature('custom_branding')}
            />
            {!hasFeature('custom_branding') && (
              <p className="text-xs text-gray-500 mt-1">
                Upgrade to Pro plan to customize branding
              </p>
            )}
          </div>

          <div>
            <label className="text-sm font-medium text-gray-900 block mb-2">Primary Brand Color</label>
            <div className="flex items-center space-x-3">
              <input
                type="color"
                value={settings.primaryColor}
                onChange={(e) => handleSettingChange('primaryColor', e.target.value)}
                className="w-12 h-12 border border-gray-300 rounded-lg cursor-pointer disabled:cursor-not-allowed disabled:opacity-50"
                disabled={!hasFeature('custom_branding')}
              />
              <input
                type="text"
                value={settings.primaryColor}
                onChange={(e) => handleSettingChange('primaryColor', e.target.value)}
                className="input-field flex-1"
                placeholder="#3b82f6"
                disabled={!hasFeature('custom_branding')}
              />
            </div>
          </div>

          <div>
            <label className="text-sm font-medium text-gray-900 block mb-2">Logo URL (Optional)</label>
            <div className="flex items-center space-x-3">
              <input
                type="url"
                value={settings.logoUrl}
                onChange={(e) => handleSettingChange('logoUrl', e.target.value)}
                className="input-field flex-1"
                placeholder="https://example.com/logo.png"
                disabled={!hasFeature('custom_branding')}
              />
              {hasFeature('custom_branding') && (
                <button
                  type="button"
                  className="btn-secondary flex items-center space-x-2"
                >
                  <Upload className="w-4 h-4" />
                  <span>Upload</span>
                </button>
              )}
            </div>
          </div>

          {/* Organization Info */}
          <div className="border-t pt-4">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
              <div>
                <span className="font-medium text-gray-900">Plan:</span>
                <span className="ml-2 text-gray-600">{organization?.plan || 'Free'}</span>
              </div>
              <div>
                <span className="font-medium text-gray-900">Status:</span>
                <span className={`ml-2 ${
                  organization?.status === 'active' ? 'text-green-600' : 'text-yellow-600'
                }`}>
                  {organization?.status || 'Active'}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* API Configuration */}
      <div className="card">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center space-x-2">
            <Users className="w-5 h-5 text-red-600" />
            <h3 className="text-lg font-semibold text-gray-900">API Configuration</h3>
          </div>
          <button
            onClick={() => setShowApiKeys(!showApiKeys)}
            className="flex items-center space-x-2 text-sm text-gray-600 hover:text-gray-800"
          >
            {showApiKeys ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
            <span>{showApiKeys ? 'Hide' : 'Show'} API Keys</span>
          </button>
        </div>

        {showApiKeys && (
          <div className="space-y-4">
            <div>
              <label className="text-sm font-medium text-gray-900 block mb-2">Recall.ai API Key</label>
              <input
                type="password"
                value={settings.recallApiKey}
                onChange={(e) => handleSettingChange('recallApiKey', e.target.value)}
                className="input-field"
                placeholder="Enter your Recall.ai API key"
              />
              <p className="text-xs text-gray-500 mt-1">Required for video recording functionality</p>
            </div>

            <div>
              <label className="text-sm font-medium text-gray-900 block mb-2">Google Gemini API Key</label>
              <input
                type="password"
                value={settings.geminiApiKey}
                onChange={(e) => handleSettingChange('geminiApiKey', e.target.value)}
                className="input-field"
                placeholder="Enter your Google Gemini API key"
              />
              <p className="text-xs text-gray-500 mt-1">Required for AI analysis features</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default SettingsPage;
