import React from 'react';
import { Wifi, WifiOff, RefreshCw } from 'lucide-react';

interface ConnectionStatusProps {
  isConnected: boolean;
  connectionState: string;
}

const ConnectionStatus: React.FC<ConnectionStatusProps> = ({ 
  isConnected, 
  connectionState 
}) => {
  const getStatusInfo = () => {
    switch (connectionState) {
      case 'connecting':
        return {
          icon: RefreshCw,
          text: 'Connecting to server...',
          color: 'bg-yellow-50 border-yellow-200 text-yellow-800'
        };
      case 'connected':
        return {
          icon: Wifi,
          text: 'Connected to server',
          color: 'bg-green-50 border-green-200 text-green-800'
        };
      case 'disconnected':
      case 'closed':
        return {
          icon: WifiOff,
          text: 'Disconnected from server',
          color: 'bg-red-50 border-red-200 text-red-800'
        };
      case 'error':
        return {
          icon: WifiOff,
          text: 'Connection error',
          color: 'bg-red-50 border-red-200 text-red-800'
        };
      default:
        return {
          icon: WifiOff,
          text: 'Unknown connection status',
          color: 'bg-gray-50 border-gray-200 text-gray-800'
        };
    }
  };

  const statusInfo = getStatusInfo();
  const Icon = statusInfo.icon;

  // Don't show if connected (reduce UI clutter)
  if (isConnected && connectionState === 'connected') {
    return null;
  }

  return (
    <div className={`bg-white rounded-lg shadow-sm border p-3 mb-4 ${statusInfo.color}`}>
      <div className="flex items-center space-x-2">
        <Icon className={`w-4 h-4 ${connectionState === 'connecting' ? 'animate-spin' : ''}`} />
        <span className="text-sm font-medium">{statusInfo.text}</span>
        {!isConnected && (
          <button 
            onClick={() => window.location.reload()} 
            className="text-sm underline hover:no-underline transition-colors"
          >
            Retry
          </button>
        )}
      </div>
    </div>
  );
};

export default ConnectionStatus;
