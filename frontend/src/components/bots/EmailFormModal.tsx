import React, { useState, useEffect } from 'react';
import { X, Mail, ExternalLink, AlertCircle } from 'lucide-react';
import { Link } from 'react-router-dom';
import type { SharedEmailAccount, CreateSharedEmailAccountRequest } from '../../services/sharedEmailService';
import { BotConfigurationService } from '../../services/botConfigurationService';

interface EmailFormModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (emailData: CreateSharedEmailAccountRequest | any) => void;
  editingEmail?: SharedEmailAccount | null;
}

const EmailFormModal: React.FC<EmailFormModalProps> = ({
  isOpen,
  onClose,
  onSubmit,
  editingEmail
}) => {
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

  useEffect(() => {
    if (editingEmail) {
      setEmailFormData({
        email_address: editingEmail.email_address,
        email_name: editingEmail.email_name || '',
        email_provider: editingEmail.email_provider,
        email_password: '', // Don't populate password for security
        imap_host: editingEmail.imap_host,
        imap_port: editingEmail.imap_port,
        imap_use_ssl: editingEmail.imap_use_ssl,
        imap_use_starttls: editingEmail.imap_use_starttls || false,
        smtp_host: editingEmail.smtp_host,
        smtp_port: editingEmail.smtp_port,
        smtp_use_ssl: editingEmail.smtp_use_ssl || false,
        smtp_use_starttls: editingEmail.smtp_use_starttls || true,
        is_active: editingEmail.is_active || true,
      });
    } else {
      // Reset to defaults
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
    }
  }, [editingEmail, isOpen]);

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

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    if (editingEmail) {
      // For updates, include the ID and only send password if provided
      const updateData: any = {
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
        updateData.email_password = emailFormData.email_password;
      }
      
      onSubmit(updateData);
    } else {
      onSubmit(emailFormData);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div className="bg-white rounded-lg max-w-2xl w-full p-6 max-h-[80vh] overflow-y-auto">
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center space-x-3">
            <div className="p-2 bg-blue-100 rounded-lg">
              <Mail className="h-6 w-6 text-blue-600" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-gray-900">
                {editingEmail ? 'Edit Shared Email Account' : 'Add Shared Email Account'}
              </h3>
              <p className="text-sm text-gray-600">
                Configure email settings for your bot
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-2 hover:bg-gray-100 rounded-lg transition-colors"
          >
            <X className="h-5 w-5 text-gray-500" />
          </button>
        </div>

        {/* Help Notice */}
        <div className="bg-blue-50 border border-blue-200 rounded-lg p-4 mb-6">
          <div className="flex items-start">
            <AlertCircle className="h-5 w-5 text-blue-600 mr-2 mt-0.5" />
            <div>
              <p className="text-sm text-blue-800">
                <strong>Need help with email setup?</strong> Check our{' '}
                <Link to="/email-setup-help" className="underline hover:no-underline inline-flex items-center">
                  Email Setup Guide <ExternalLink className="h-3 w-3 ml-1" />
                </Link>{' '}
                for detailed instructions on Gmail app passwords and other providers.
              </p>
            </div>
          </div>
        </div>

        <form onSubmit={handleSubmit}>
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
                placeholder="your-bot@example.com"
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
                placeholder="Bot Display Name"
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
            
            {/* Help text for the selected provider */}
            {emailFormData.email_provider && (
              <div className="md:col-span-2 p-3 bg-gray-50 border border-gray-200 rounded-md">
                <p className="text-sm text-gray-700">
                  {BotConfigurationService.getProviderConfigs()[emailFormData.email_provider as keyof ReturnType<typeof BotConfigurationService.getProviderConfigs>].help_text}
                </p>
              </div>
            )}
            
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
            
            <div className="md:col-span-2">
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Password {editingEmail && '(leave blank to keep current)'}
              </label>
              <input
                type="password"
                value={emailFormData.email_password}
                onChange={(e) => setEmailFormData({ ...emailFormData, email_password: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                required={!editingEmail}
                placeholder={editingEmail ? "Enter new password or leave blank" : "Enter your email password or app password"}
              />
            </div>
            
            {editingEmail && (
              <div className="md:col-span-2">
                <label className="flex items-center text-sm font-medium text-gray-700">
                  <input
                    type="checkbox"
                    checked={emailFormData.is_active}
                    onChange={(e) => setEmailFormData({ ...emailFormData, is_active: e.target.checked })}
                    className="mr-2 rounded"
                  />
                  Active
                </label>
              </div>
            )}
          </div>
          
          <div className="flex justify-end gap-3 mt-6">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
            >
              {editingEmail ? 'Update Email Account' : 'Add Email Account'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default EmailFormModal;
