import React from 'react';
import { ArrowLeft, ExternalLink, AlertCircle, CheckCircle, Shield, Mail } from 'lucide-react';
import { Link } from 'react-router-dom';

const EmailSetupHelpPage: React.FC = () => {
  return (
    <div className="max-w-4xl mx-auto p-6">
      {/* Header */}
      <div className="mb-8">
        <Link 
          to="/dashboard/bots" 
          className="inline-flex items-center text-blue-600 hover:text-blue-700 mb-4"
        >
          <ArrowLeft className="h-4 w-4 mr-2" />
          Back to Bot Management
        </Link>
        <h1 className="text-3xl font-bold text-gray-900 mb-2">Email Setup Guide</h1>
        <p className="text-gray-600">Step-by-step instructions for configuring email providers</p>
      </div>

      {/* Gmail Setup */}
      <div className="bg-white rounded-lg shadow p-6 mb-6">
        <div className="flex items-center mb-4">
          <div className="p-2 bg-red-100 rounded-lg mr-3">
            <Mail className="h-6 w-6 text-red-600" />
          </div>
          <h2 className="text-xl font-semibold text-gray-900">Gmail Setup</h2>
        </div>

        <div className="space-y-4">
          <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
            <div className="flex items-start">
              <AlertCircle className="h-5 w-5 text-yellow-600 mr-2 mt-0.5" />
              <div>
                <p className="text-sm text-yellow-800">
                  <strong>Important:</strong> Gmail requires an "App Password" for third-party applications. 
                  You cannot use your regular Gmail password.
                </p>
              </div>
            </div>
          </div>

          <div className="space-y-6">
            <div>
              <h3 className="text-lg font-medium text-gray-900 mb-3">Step 1: Enable 2-Factor Authentication</h3>
              <ol className="list-decimal list-inside space-y-2 text-gray-700 ml-4">
                <li>Go to your <a href="https://myaccount.google.com" target="_blank" rel="noopener noreferrer" className="text-blue-600 hover:underline inline-flex items-center">Google Account settings <ExternalLink className="h-3 w-3 ml-1" /></a></li>
                <li>Click "Security" in the left sidebar</li>
                <li>Under "Signing in to Google", select "2-Step Verification"</li>
                <li>Follow the prompts to enable 2FA if not already enabled</li>
              </ol>
            </div>

            <div>
              <h3 className="text-lg font-medium text-gray-900 mb-3">Step 2: Generate App Password</h3>
              <ol className="list-decimal list-inside space-y-2 text-gray-700 ml-4">
                <li>In your Google Account Security settings, find "2-Step Verification"</li>
                <li>Scroll down and click "App passwords"</li>
                <li>Select "Mail" as the app and "Other (Custom name)" as the device</li>
                <li>Enter "YourVideoAgent Bot" as the custom name</li>
                <li>Click "Generate" and copy the 16-character password</li>
                <li>Use this app password in the "Email Password" field, not your regular Gmail password</li>
              </ol>
            </div>

            <div className="bg-green-50 border border-green-200 rounded-lg p-4">
              <div className="flex items-start">
                <CheckCircle className="h-5 w-5 text-green-600 mr-2 mt-0.5" />
                <div>
                  <p className="text-sm text-green-800">
                    <strong>Default Settings:</strong> Gmail settings are automatically configured. 
                    Just enter your email and app password.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Outlook Setup */}
      <div className="bg-white rounded-lg shadow p-6 mb-6">
        <div className="flex items-center mb-4">
          <div className="p-2 bg-blue-100 rounded-lg mr-3">
            <Mail className="h-6 w-6 text-blue-600" />
          </div>
          <h2 className="text-xl font-semibold text-gray-900">Outlook/Hotmail Setup</h2>
        </div>

        <div className="space-y-4">
          <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div className="flex items-start">
              <AlertCircle className="h-5 w-5 text-blue-600 mr-2 mt-0.5" />
              <div>
                <p className="text-sm text-blue-800">
                  Outlook.com and Hotmail accounts can usually use your regular password, but app passwords 
                  are recommended for better security.
                </p>
              </div>
            </div>
          </div>

          <div className="space-y-6">
            <div>
              <h3 className="text-lg font-medium text-gray-900 mb-3">Method 1: Regular Password (Basic)</h3>
              <ol className="list-decimal list-inside space-y-2 text-gray-700 ml-4">
                <li>Use your regular Outlook.com email and password</li>
                <li>Select "Outlook" as the provider</li>
                <li>Settings are automatically configured</li>
              </ol>
            </div>

            <div>
              <h3 className="text-lg font-medium text-gray-900 mb-3">Method 2: App Password (Recommended)</h3>
              <ol className="list-decimal list-inside space-y-2 text-gray-700 ml-4">
                <li>Go to <a href="https://account.microsoft.com/security" target="_blank" rel="noopener noreferrer" className="text-blue-600 hover:underline inline-flex items-center">Microsoft Account Security <ExternalLink className="h-3 w-3 ml-1" /></a></li>
                <li>Enable "Two-step verification" if not already enabled</li>
                <li>Go to "App passwords" section</li>
                <li>Create a new app password for "Mail"</li>
                <li>Use this app password instead of your regular password</li>
              </ol>
            </div>
          </div>
        </div>
      </div>

      {/* Custom IMAP Setup */}
      <div className="bg-white rounded-lg shadow p-6 mb-6">
        <div className="flex items-center mb-4">
          <div className="p-2 bg-purple-100 rounded-lg mr-3">
            <Shield className="h-6 w-6 text-purple-600" />
          </div>
          <h2 className="text-xl font-semibold text-gray-900">Custom IMAP Setup</h2>
        </div>

        <div className="space-y-4">
          <p className="text-gray-700">
            For other email providers, you'll need to configure IMAP and SMTP settings manually.
          </p>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <h3 className="text-lg font-medium text-gray-900 mb-3">Common IMAP Settings</h3>
              <div className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="font-medium">Provider</span>
                  <span className="font-medium">IMAP Server</span>
                </div>
                <div className="flex justify-between">
                  <span>Gmail</span>
                  <span>imap.gmail.com:993</span>
                </div>
                <div className="flex justify-between">
                  <span>Outlook</span>
                  <span>outlook.office365.com:993</span>
                </div>
                <div className="flex justify-between">
                  <span>Yahoo</span>
                  <span>imap.mail.yahoo.com:993</span>
                </div>
                <div className="flex justify-between">
                  <span>Apple iCloud</span>
                  <span>imap.mail.me.com:993</span>
                </div>
              </div>
            </div>

            <div>
              <h3 className="text-lg font-medium text-gray-900 mb-3">Common SMTP Settings</h3>
              <div className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="font-medium">Provider</span>
                  <span className="font-medium">SMTP Server</span>
                </div>
                <div className="flex justify-between">
                  <span>Gmail</span>
                  <span>smtp.gmail.com:587</span>
                </div>
                <div className="flex justify-between">
                  <span>Outlook</span>
                  <span>smtp.office365.com:587</span>
                </div>
                <div className="flex justify-between">
                  <span>Yahoo</span>
                  <span>smtp.mail.yahoo.com:587</span>
                </div>
                <div className="flex justify-between">
                  <span>Apple iCloud</span>
                  <span>smtp.mail.me.com:587</span>
                </div>
              </div>
            </div>
          </div>

          <div className="bg-gray-50 rounded-lg p-4">
            <h4 className="font-medium text-gray-900 mb-2">General Settings</h4>
            <ul className="space-y-1 text-sm text-gray-700">
              <li>• IMAP Port: Usually 993 with SSL/TLS</li>
              <li>• SMTP Port: Usually 587 with STARTTLS or 465 with SSL</li>
              <li>• Authentication: Use your email and password (or app password)</li>
              <li>• Encryption: Always enable SSL/TLS for security</li>
            </ul>
          </div>
        </div>
      </div>

      {/* Troubleshooting */}
      <div className="bg-white rounded-lg shadow p-6 mb-6">
        <h2 className="text-xl font-semibold text-gray-900 mb-4">Troubleshooting</h2>
        
        <div className="space-y-4">
          <div>
            <h3 className="font-medium text-gray-900 mb-2">Connection Test Failed</h3>
            <ul className="space-y-1 text-sm text-gray-700 ml-4">
              <li>• Verify your email address and password are correct</li>
              <li>• For Gmail: Ensure you're using an app password, not your regular password</li>
              <li>• Check that 2-factor authentication is enabled (required for app passwords)</li>
              <li>• Verify IMAP/SMTP settings match your provider's requirements</li>
              <li>• Some email providers require enabling "Less secure app access"</li>
            </ul>
          </div>

          <div>
            <h3 className="font-medium text-gray-900 mb-2">Authentication Errors</h3>
            <ul className="space-y-1 text-sm text-gray-700 ml-4">
              <li>• Double-check your app password (no spaces or dashes)</li>
              <li>• Regenerate app password if it's not working</li>
              <li>• For Outlook: Try enabling "IMAP access" in settings</li>
              <li>• Some corporate accounts may block third-party access</li>
            </ul>
          </div>

          <div>
            <h3 className="font-medium text-gray-900 mb-2">Still Having Issues?</h3>
            <p className="text-sm text-gray-700 ml-4">
              Contact our support team with your email provider details and error messages. 
              We'll help you configure the correct settings.
            </p>
          </div>
        </div>
      </div>

      {/* Security Notice */}
      <div className="bg-red-50 border border-red-200 rounded-lg p-4">
        <div className="flex items-start">
          <Shield className="h-5 w-5 text-red-600 mr-2 mt-0.5" />
          <div>
            <h3 className="font-medium text-red-800 mb-1">Security Best Practices</h3>
            <ul className="text-sm text-red-700 space-y-1">
              <li>• Always use app passwords instead of your main email password</li>
              <li>• Enable 2-factor authentication on your email account</li>
              <li>• Regularly review and rotate app passwords</li>
              <li>• Never share your email credentials with anyone</li>
              <li>• Use shared email accounts for team bots to maintain access control</li>
            </ul>
          </div>
        </div>
      </div>
    </div>
  );
};

export default EmailSetupHelpPage;
