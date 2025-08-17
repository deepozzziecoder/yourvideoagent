import React, { useState, useEffect } from 'react';
import { useApiClient } from '../services/apiClient';

interface APIKey {
  id: string;
  organization_id: string;
  name: string;
  key_prefix: string;
  scopes: string[];
  rate_limit_per_minute: number;
  rate_limit_per_hour: number;
  rate_limit_per_day: number;
  is_active: boolean;
  last_used_at?: string;
  usage_count: number;
  expires_at?: string;
  created_at: string;
  updated_at: string;
  key?: string; // Only present when creating
}

interface CreateAPIKeyRequest {
  name: string;
  scopes: string[];
  rate_limit_per_minute?: number;
  rate_limit_per_hour?: number;
  rate_limit_per_day?: number;
  expires_at?: string;
}

const APIKeysPage: React.FC = () => {
  const [apiKeys, setApiKeys] = useState<APIKey[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [newAPIKey, setNewAPIKey] = useState<CreateAPIKeyRequest>({
    name: '',
    scopes: [],
  });
  const [createdKey, setCreatedKey] = useState<string | null>(null);
  const apiClient = useApiClient();

  const availableScopes = [
    'sessions:read',
    'sessions:write', 
    'sessions:delete',
    'insights:read',
    'transcripts:read',
    'webhooks:manage',
    'bot:control',
    'analytics:read'
  ];

  useEffect(() => {
    loadAPIKeys();
  }, []);

  const loadAPIKeys = async () => {
    try {
      setIsLoading(true);
      const response = await apiClient.get<{ api_keys: APIKey[] }>('/api-keys');
      setApiKeys(response.api_keys || []);
    } catch (error) {
      console.error('Failed to load API keys:', error);
    } finally {
      setIsLoading(false);
    }
  };

  const createAPIKey = async () => {
    try {
      const response = await apiClient.post<APIKey>('/api-keys', newAPIKey);
      setCreatedKey(response.key || '');
      setApiKeys([response, ...apiKeys]);
      setNewAPIKey({ name: '', scopes: [] });
      // Don't close modal yet, show the created key
    } catch (error) {
      console.error('Failed to create API key:', error);
    }
  };

  const deactivateAPIKey = async (keyId: string) => {
    try {
      await apiClient.post(`/api-keys/${keyId}/deactivate`);
      setApiKeys(apiKeys.map(key => 
        key.id === keyId ? { ...key, is_active: false } : key
      ));
    } catch (error) {
      console.error('Failed to deactivate API key:', error);
    }
  };

  const activateAPIKey = async (keyId: string) => {
    try {
      await apiClient.post(`/api-keys/${keyId}/activate`);
      setApiKeys(apiKeys.map(key => 
        key.id === keyId ? { ...key, is_active: true } : key
      ));
    } catch (error) {
      console.error('Failed to activate API key:', error);
    }
  };

  const deleteAPIKey = async (keyId: string) => {
    if (!confirm('Are you sure you want to permanently delete this API key? This action cannot be undone.')) {
      return;
    }

    try {
      await apiClient.delete(`/api-keys/${keyId}`);
      setApiKeys(apiKeys.filter(key => key.id !== keyId));
    } catch (error) {
      console.error('Failed to delete API key:', error);
    }
  };

  const closeCreateModal = () => {
    setShowCreateModal(false);
    setCreatedKey(null);
    setNewAPIKey({ name: '', scopes: [] });
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-96">
        <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-center">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">API Keys</h1>
          <p className="text-gray-600">Manage API keys for programmatic access to your organization's data</p>
        </div>
        <button
          onClick={() => setShowCreateModal(true)}
          className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md font-medium"
        >
          Create API Key
        </button>
      </div>

      {/* API Keys List */}
      <div className="bg-white shadow rounded-lg">
        <div className="px-6 py-4 border-b border-gray-200">
          <h3 className="text-lg font-medium text-gray-900">Your API Keys</h3>
        </div>
        
        {apiKeys.length === 0 ? (
          <div className="px-6 py-12 text-center">
            <div className="text-gray-400 text-lg mb-2">🔑</div>
            <h3 className="text-lg font-medium text-gray-900 mb-2">No API keys yet</h3>
            <p className="text-gray-600 mb-4">Create your first API key to start using our REST API</p>
            <button
              onClick={() => setShowCreateModal(true)}
              className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md font-medium"
            >
              Create API Key
            </button>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Name & Key
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Scopes
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Usage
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
                {apiKeys.map((apiKey) => (
                  <tr key={apiKey.id} className="hover:bg-gray-50">
                    <td className="px-6 py-4 whitespace-nowrap">
                      <div>
                        <div className="text-sm font-medium text-gray-900">{apiKey.name}</div>
                        <div className="text-sm text-gray-500 font-mono">{apiKey.key_prefix}...</div>
                        <div className="text-xs text-gray-400">
                          Created {formatDate(apiKey.created_at)}
                        </div>
                      </div>
                    </td>
                    <td className="px-6 py-4">
                      <div className="flex flex-wrap gap-1">
                        {apiKey.scopes.map((scope, index) => (
                          <span 
                            key={index}
                            className="inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800"
                          >
                            {scope}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <div className="text-sm text-gray-900">
                        {apiKey.usage_count.toLocaleString()} requests
                      </div>
                      {apiKey.last_used_at && (
                        <div className="text-xs text-gray-500">
                          Last used {formatDate(apiKey.last_used_at)}
                        </div>
                      )}
                      <div className="text-xs text-gray-400">
                        Rate limit: {apiKey.rate_limit_per_minute}/min
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <span className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${
                        apiKey.is_active 
                          ? 'bg-green-100 text-green-800' 
                          : 'bg-red-100 text-red-800'
                      }`}>
                        {apiKey.is_active ? 'Active' : 'Inactive'}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium">
                      <div className="flex space-x-2">
                        {apiKey.is_active ? (
                          <button
                            onClick={() => deactivateAPIKey(apiKey.id)}
                            className="text-yellow-600 hover:text-yellow-900"
                          >
                            Deactivate
                          </button>
                        ) : (
                          <button
                            onClick={() => activateAPIKey(apiKey.id)}
                            className="text-green-600 hover:text-green-900"
                          >
                            Activate
                          </button>
                        )}
                        <button
                          onClick={() => deleteAPIKey(apiKey.id)}
                          className="text-red-600 hover:text-red-900"
                        >
                          Delete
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

      {/* Create API Key Modal */}
      {showCreateModal && (
        <div className="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
          <div className="relative top-20 mx-auto p-5 border w-96 shadow-lg rounded-md bg-white">
            <div className="mt-3">
              <h3 className="text-lg font-medium text-gray-900 mb-4">
                {createdKey ? 'API Key Created' : 'Create New API Key'}
              </h3>
              
              {createdKey ? (
                <div className="space-y-4">
                  <div className="bg-green-50 border border-green-200 rounded-md p-4">
                    <div className="flex">
                      <div className="flex-shrink-0">
                        <span className="text-green-600">✅</span>
                      </div>
                      <div className="ml-3">
                        <h3 className="text-sm font-medium text-green-800">
                          API Key Created Successfully
                        </h3>
                        <div className="mt-2 text-sm text-green-700">
                          <p>Please copy your API key now. You won't be able to see it again!</p>
                        </div>
                      </div>
                    </div>
                  </div>
                  
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Your API Key
                    </label>
                    <div className="relative">
                      <input
                        type="text"
                        value={createdKey}
                        readOnly
                        className="w-full p-2 border border-gray-300 rounded-md bg-gray-50 font-mono text-sm"
                      />
                      <button
                        onClick={() => navigator.clipboard.writeText(createdKey)}
                        className="absolute right-2 top-2 text-gray-400 hover:text-gray-600"
                        title="Copy to clipboard"
                      >
                        📋
                      </button>
                    </div>
                  </div>
                  
                  <div className="flex justify-end">
                    <button
                      onClick={closeCreateModal}
                      className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md"
                    >
                      Done
                    </button>
                  </div>
                </div>
              ) : (
                <div className="space-y-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Name
                    </label>
                    <input
                      type="text"
                      value={newAPIKey.name}
                      onChange={(e) => setNewAPIKey({ ...newAPIKey, name: e.target.value })}
                      placeholder="e.g., Production API"
                      className="w-full p-2 border border-gray-300 rounded-md"
                    />
                  </div>
                  
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Scopes
                    </label>
                    <div className="space-y-2 max-h-40 overflow-y-auto">
                      {availableScopes.map((scope) => (
                        <label key={scope} className="flex items-center">
                          <input
                            type="checkbox"
                            checked={newAPIKey.scopes.includes(scope)}
                            onChange={(e) => {
                              if (e.target.checked) {
                                setNewAPIKey({
                                  ...newAPIKey,
                                  scopes: [...newAPIKey.scopes, scope]
                                });
                              } else {
                                setNewAPIKey({
                                  ...newAPIKey,
                                  scopes: newAPIKey.scopes.filter(s => s !== scope)
                                });
                              }
                            }}
                            className="mr-2"
                          />
                          <span className="text-sm text-gray-700">{scope}</span>
                        </label>
                      ))}
                    </div>
                  </div>
                  
                  <div className="flex justify-end space-x-2">
                    <button
                      onClick={closeCreateModal}
                      className="px-4 py-2 text-gray-700 border border-gray-300 rounded-md hover:bg-gray-50"
                    >
                      Cancel
                    </button>
                    <button
                      onClick={createAPIKey}
                      disabled={!newAPIKey.name || newAPIKey.scopes.length === 0}
                      className="bg-blue-600 hover:bg-blue-700 disabled:bg-gray-400 text-white px-4 py-2 rounded-md"
                    >
                      Create API Key
                    </button>
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default APIKeysPage;
