import React, { useState, useEffect, useRef } from 'react';
import { useApiClient } from '../../services/apiClient';

interface RealTimeInsight {
  id: string;
  session_id: string;
  type: string;
  category: string;
  title: string;
  description: string;
  confidence: number;
  severity: 'low' | 'medium' | 'high' | 'critical';
  timestamp: string;
  suggestions: string[];
}

interface RealTimeAlert {
  id: string;
  session_id: string;
  bot_id: string;
  alert_type: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  title: string;
  message: string;
  confidence: number;
  suggested_actions: string[];
  requires_action: boolean;
  auto_interrupt: boolean;
  timestamp: string;
}

interface RealTimeInsightUpdate {
  session_id: string;
  bot_id: string;
  update_type: 'insight' | 'alert' | 'summary';
  insight?: RealTimeInsight;
  alert?: RealTimeAlert;
  timestamp: string;
}

interface RealTimeInsightsPanelProps {
  sessionId: string;
  botId?: string;
  websocketUrl: string;
  onAlert?: (alert: RealTimeAlert) => void;
  maxInsights?: number;
}

const RealTimeInsightsPanel: React.FC<RealTimeInsightsPanelProps> = ({
  sessionId,
  websocketUrl,
  onAlert,
  maxInsights = 50
}) => {
  const [insights, setInsights] = useState<RealTimeInsight[]>([]);
  const [alerts, setAlerts] = useState<RealTimeAlert[]>([]);
  const [isConnected, setIsConnected] = useState(false);
  const [stats, setStats] = useState<any>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const apiClient = useApiClient();

  // Establish WebSocket connection
  useEffect(() => {
    const connectWebSocket = () => {
      const wsUrl = `${websocketUrl}?session_id=${sessionId}`;
      const ws = new WebSocket(wsUrl);

      ws.onopen = () => {
        console.log('[RealTimeInsights] WebSocket connected');
        setIsConnected(true);
      };

      ws.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
          handleWebSocketMessage(message);
        } catch (error) {
          console.error('[RealTimeInsights] Failed to parse WebSocket message:', error);
        }
      };

      ws.onclose = () => {
        console.log('[RealTimeInsights] WebSocket disconnected');
        setIsConnected(false);
        // Attempt to reconnect after delay
        setTimeout(connectWebSocket, 3000);
      };

      ws.onerror = (error) => {
        console.error('[RealTimeInsights] WebSocket error:', error);
      };

      wsRef.current = ws;
    };

    connectWebSocket();

    return () => {
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [sessionId, websocketUrl]);

  // Handle incoming WebSocket messages
  const handleWebSocketMessage = (message: any) => {
    if (message.type === 'realtime_insight') {
      const update: RealTimeInsightUpdate = message.data;
      
      if (update.insight) {
        setInsights(prev => {
          const newInsights = [update.insight!, ...prev].slice(0, maxInsights);
          return newInsights;
        });
      }
    } else if (message.type === 'realtime_alert') {
      const update: RealTimeInsightUpdate = message.data;
      
      if (update.alert) {
        setAlerts(prev => [update.alert!, ...prev].slice(0, 20));
        
        // Trigger alert callback
        if (onAlert) {
          onAlert(update.alert);
        }
      }
    }
  };

  // Load session stats periodically
  useEffect(() => {
    const loadStats = async () => {
      try {
        const sessionStats = await apiClient.get(`/realtime-insights/${sessionId}/stats`);
        setStats(sessionStats);
      } catch (error) {
        console.error('Failed to load session stats:', error);
      }
    };

    const interval = setInterval(loadStats, 10000); // Every 10 seconds
    loadStats(); // Load immediately

    return () => clearInterval(interval);
  }, [sessionId, apiClient]);

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case 'critical': return 'bg-red-100 text-red-800 border-red-200';
      case 'high': return 'bg-orange-100 text-orange-800 border-orange-200';
      case 'medium': return 'bg-yellow-100 text-yellow-800 border-yellow-200';
      case 'low': return 'bg-blue-100 text-blue-800 border-blue-200';
      default: return 'bg-gray-100 text-gray-800 border-gray-200';
    }
  };

  const getInsightTypeIcon = (type: string) => {
    switch (type) {
      case 'communication': return '💬';
      case 'engagement': return '⚡';
      case 'behavioral': return '🧠';
      case 'interaction': return '🤝';
      case 'red_flag': return '🚩';
      case 'opportunity': return '💡';
      case 'content': return '📄';
      default: return '📊';
    }
  };

  const formatTimestamp = (timestamp: string) => {
    return new Date(timestamp).toLocaleTimeString();
  };

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 h-full flex flex-col">
      {/* Header */}
      <div className="p-4 border-b border-gray-200">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <h3 className="text-lg font-semibold text-gray-900">Real-Time Insights</h3>
            <div className={`w-2 h-2 rounded-full ${isConnected ? 'bg-green-500' : 'bg-red-500'}`}></div>
          </div>
          {stats && (
            <div className="text-sm text-gray-600">
              {stats.insights_generated} insights • {stats.alerts_triggered} alerts
            </div>
          )}
        </div>
      </div>

      {/* Alerts Section */}
      {alerts.length > 0 && (
        <div className="p-4 border-b border-gray-200 bg-red-50">
          <h4 className="text-sm font-medium text-red-900 mb-2">Active Alerts</h4>
          <div className="space-y-2 max-h-32 overflow-y-auto">
            {alerts.slice(0, 3).map((alert) => (
              <div key={alert.id} className={`p-2 rounded border ${getSeverityColor(alert.severity)}`}>
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <p className="text-sm font-medium">{alert.title}</p>
                    <p className="text-xs mt-1">{alert.message}</p>
                  </div>
                  <span className="text-xs">{formatTimestamp(alert.timestamp)}</span>
                </div>
                {alert.suggested_actions.length > 0 && (
                  <div className="mt-2">
                    <p className="text-xs font-medium">Suggested Actions:</p>
                    <ul className="text-xs list-disc list-inside">
                      {alert.suggested_actions.slice(0, 2).map((action, idx) => (
                        <li key={idx}>{action}</li>
                      ))}
                    </ul>
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Insights List */}
      <div className="flex-1 overflow-hidden">
        <div className="p-4">
          <h4 className="text-sm font-medium text-gray-700 mb-3">Live Insights</h4>
        </div>
        
        <div className="flex-1 overflow-y-auto px-4 pb-4">
          {insights.length === 0 ? (
            <div className="text-center text-gray-500 mt-8">
              <div className="text-4xl mb-2">🔍</div>
              <p className="text-sm">No insights yet</p>
              <p className="text-xs mt-1">Insights will appear as the meeting progresses</p>
            </div>
          ) : (
            <div className="space-y-3">
              {insights.map((insight) => (
                <div key={insight.id} className="bg-gray-50 rounded-lg p-3 border border-gray-200">
                  <div className="flex items-start justify-between mb-2">
                    <div className="flex items-center space-x-2">
                      <span className="text-lg">{getInsightTypeIcon(insight.type)}</span>
                      <span className={`px-2 py-1 text-xs rounded-full ${getSeverityColor(insight.severity)}`}>
                        {insight.severity}
                      </span>
                      <span className="text-xs text-gray-500">
                        {Math.round(insight.confidence * 100)}% confidence
                      </span>
                    </div>
                    <span className="text-xs text-gray-500">{formatTimestamp(insight.timestamp)}</span>
                  </div>
                  
                  <h5 className="font-medium text-sm text-gray-900 mb-1">{insight.title}</h5>
                  <p className="text-sm text-gray-600 mb-2">{insight.description}</p>
                  
                  {insight.suggestions.length > 0 && (
                    <div className="mt-2">
                      <p className="text-xs font-medium text-gray-700">Suggestions:</p>
                      <ul className="text-xs text-gray-600 list-disc list-inside mt-1">
                        {insight.suggestions.slice(0, 2).map((suggestion, idx) => (
                          <li key={idx}>{suggestion}</li>
                        ))}
                      </ul>
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Footer */}
      <div className="p-3 border-t border-gray-200 bg-gray-50">
        <div className="flex items-center justify-between text-xs text-gray-500">
          <span>
            {isConnected ? (
              <span className="text-green-600">● Connected</span>
            ) : (
              <span className="text-red-600">● Disconnected</span>
            )}
          </span>
          {stats && (
            <span>Updated {formatTimestamp(stats.last_analysis)}</span>
          )}
        </div>
      </div>
    </div>
  );
};

export default RealTimeInsightsPanel;
