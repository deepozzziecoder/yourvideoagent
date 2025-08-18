import React from 'react';
import { Plus, Trash2, Settings, Mail, CheckCircle, XCircle, AlertCircle, ExternalLink } from 'lucide-react';
import { Link } from 'react-router-dom';
import type { SharedEmailAccount } from '../../services/sharedEmailService';

interface SharedEmailAccountsProps {
  sharedEmails: SharedEmailAccount[];
  onCreateEmail: () => void;
  onEditEmail: (email: SharedEmailAccount) => void;
  onDeleteEmail: (emailId: string) => void;
  onTestConnection: (emailId: string) => void;
}

const SharedEmailAccounts: React.FC<SharedEmailAccountsProps> = ({
  sharedEmails,
  onCreateEmail,
  onEditEmail,
  onDeleteEmail,
  onTestConnection
}) => {
  const getConnectionStatusIcon = (email: SharedEmailAccount) => {
    if (email.connection_test_passed === true) {
      return <CheckCircle className="w-4 h-4 text-green-500" />;
    } else if (email.connection_test_passed === false) {
      return <XCircle className="w-4 h-4 text-red-500" />;
    } else {
      return <AlertCircle className="w-4 h-4 text-yellow-500" />;
    }
  };

  return (
    <div className="mb-8">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-4">
          <h2 className="text-xl font-semibold text-gray-900">Shared Email Accounts</h2>
          <Link 
            to="/email-setup-help"
            className="inline-flex items-center text-sm text-blue-600 hover:text-blue-700"
          >
            <ExternalLink className="h-4 w-4 mr-1" />
            Setup Help
          </Link>
        </div>
        <button
          onClick={onCreateEmail}
          className="flex items-center px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
        >
          <Plus className="w-4 h-4 mr-2" />
          Add Email Account
        </button>
      </div>

      {/* Help Notice */}
      <div className="bg-blue-50 border border-blue-200 rounded-lg p-4 mb-4">
        <div className="flex items-start">
          <AlertCircle className="h-5 w-5 text-blue-600 mr-2 mt-0.5" />
          <div>
            <p className="text-sm text-blue-800">
              <strong>Need help setting up Gmail or Outlook?</strong> Visit our{' '}
              <Link to="/email-setup-help" className="underline hover:no-underline">
                Email Setup Guide
              </Link>{' '}
              for step-by-step instructions on configuring app passwords and IMAP settings.
            </p>
          </div>
        </div>
      </div>

      <div className="bg-white rounded-lg shadow overflow-hidden">
        {!sharedEmails || sharedEmails.length === 0 ? (
          <div className="p-6 text-center text-gray-500">
            <Mail className="h-12 w-12 text-gray-400 mx-auto mb-4" />
            <h3 className="text-lg font-medium text-gray-900 mb-2">No shared email accounts</h3>
            <p className="text-gray-600 mb-4">
              Add a shared email account to enable your bots to receive and respond to meeting invitations.
            </p>
            <button
              onClick={onCreateEmail}
              className="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
            >
              <Plus className="w-4 h-4 mr-2" />
              Add Your First Email Account
            </button>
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
                    Connection Status
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {sharedEmails.map((email) => (
                  <tr key={email.id} className="hover:bg-gray-50">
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
                    <td className="px-6 py-4 whitespace-nowrap">
                      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 capitalize">
                        {email.email_provider}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <div className="flex items-center">
                        {getConnectionStatusIcon(email)}
                        <span className="ml-2 text-sm">
                          {email.connection_test_passed === true
                            ? 'Connected'
                            : email.connection_test_passed === false
                            ? 'Connection Failed'
                            : 'Not Tested'}
                        </span>
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium">
                      <div className="flex items-center space-x-2">
                        <button
                          onClick={() => onTestConnection(email.id)}
                          className="p-2 text-blue-600 hover:bg-blue-50 rounded-md transition-colors"
                          title="Test Connection"
                        >
                          <Settings className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => onEditEmail(email)}
                          className="p-2 text-green-600 hover:bg-green-50 rounded-md transition-colors"
                          title="Edit Account"
                        >
                          <Settings className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => onDeleteEmail(email.id)}
                          className="p-2 text-red-600 hover:bg-red-50 rounded-md transition-colors"
                          title="Delete Account"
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
  );
};

export default SharedEmailAccounts;
