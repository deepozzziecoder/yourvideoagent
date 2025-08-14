import React, { useState } from 'react';
import { format } from 'date-fns';
import { Brain, AlertTriangle, TrendingUp, MessageSquare, Eye } from 'lucide-react';
import { useInterviewStore } from '../../stores/interviewStore';
import { useSessionInsights, useGenerateInterviewSummary } from '../../hooks/useInterview';
import type { AIInsightData } from '../../services/websocket';

interface InsightItemProps {
  insight: AIInsightData;
}

const InsightItem: React.FC<InsightItemProps> = ({ insight }) => {
  const [expanded, setExpanded] = useState(false);

  const getInsightIcon = (type: string) => {
    switch (type) {
      case 'communication': return MessageSquare;
      case 'behavioral': return Eye;
      case 'coaching': return TrendingUp;
      case 'red_flag': return AlertTriangle;
      default: return Brain;
    }
  };

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case 'high': return 'border-red-400 bg-red-50';
      case 'medium': return 'border-yellow-400 bg-yellow-50';
      case 'low': return 'border-green-400 bg-green-50';
      default: return 'border-purple-400 bg-purple-50';
    }
  };

  const getConfidenceColor = (confidence: number) => {
    if (confidence >= 0.9) return 'text-green-600';
    if (confidence >= 0.7) return 'text-yellow-600';
    return 'text-red-600';
  };

  const Icon = getInsightIcon(insight.type);

  return (
    <div className={`ai-insight border-l-4 ${getSeverityColor(insight.severity)}`}>
      <div className="flex items-start justify-between">
        <div className="flex items-start space-x-3 flex-1">
          <Icon className="w-5 h-5 text-purple-600 mt-0.5" />
          <div className="flex-1">
            <div className="flex items-center space-x-2 mb-1">
              <h4 className="text-sm font-semibold text-gray-900">{insight.title}</h4>
              <span className={`text-xs ${getConfidenceColor(insight.confidence)}`}>
                {Math.round(insight.confidence * 100)}%
              </span>
            </div>
            <p className="text-sm text-gray-700 mb-2">{insight.description}</p>
            
            {insight.suggestions && insight.suggestions.length > 0 && (
              <div className="mt-2">
                <button
                  onClick={() => setExpanded(!expanded)}
                  className="text-xs text-purple-600 hover:text-purple-700 font-medium"
                >
                  {expanded ? 'Hide' : 'Show'} suggestions ({insight.suggestions.length})
                </button>
                
                {expanded && (
                  <ul className="mt-2 space-y-1">
                    {insight.suggestions.map((suggestion, index) => (
                      <li key={index} className="text-xs text-gray-600 pl-2 border-l-2 border-purple-200">
                        {suggestion}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            )}
          </div>
        </div>
        
        <div className="text-xs text-gray-500 ml-2">
          {format(new Date(insight.timestamp), 'HH:mm')}
        </div>
      </div>
    </div>
  );
};

interface AIInsightsPanelProps {
  sessionId: string;
}

const AIInsightsPanel: React.FC<AIInsightsPanelProps> = ({ sessionId }) => {
  const { insights } = useInterviewStore();
  const { data: serverInsights } = useSessionInsights(sessionId);
  const { mutate: generateSummary, isPending: isGenerating } = useGenerateInterviewSummary(sessionId);
  
  const [filter, setFilter] = useState<string>('all');

  // Combine real-time insights with server insights
  const allInsights = [...insights, ...((serverInsights as any)?.insights || [])];
  
  const filteredInsights = filter === 'all' 
    ? allInsights 
    : allInsights.filter(insight => insight.type === filter);

  const insightTypes = [
    { key: 'all', label: 'All', count: allInsights.length },
    { key: 'communication', label: 'Communication', count: allInsights.filter(i => i.type === 'communication').length },
    { key: 'behavioral', label: 'Behavioral', count: allInsights.filter(i => i.type === 'behavioral').length },
    { key: 'coaching', label: 'Coaching', count: allInsights.filter(i => i.type === 'coaching').length },
    { key: 'red_flag', label: 'Red Flags', count: allInsights.filter(i => i.type === 'red_flag').length },
  ];

  return (
    <div className="card h-[600px] flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-gray-900">AI Insights</h3>
        <button
          onClick={() => generateSummary()}
          disabled={isGenerating}
          className="btn-primary text-sm disabled:opacity-50"
        >
          {isGenerating ? 'Generating...' : 'Generate Summary'}
        </button>
      </div>

      {/* Filter Tabs */}
      <div className="flex space-x-1 mb-4 bg-gray-100 p-1 rounded-lg">
        {insightTypes.map(type => (
          <button
            key={type.key}
            onClick={() => setFilter(type.key)}
            className={`
              flex items-center space-x-1 px-3 py-1 rounded text-xs font-medium transition-colors
              ${filter === type.key
                ? 'bg-white text-purple-700 shadow-sm'
                : 'text-gray-600 hover:text-gray-900'
              }
            `}
          >
            <span>{type.label}</span>
            {type.count > 0 && (
              <span className={`
                inline-flex items-center justify-center w-4 h-4 text-xs rounded-full
                ${filter === type.key ? 'bg-purple-100 text-purple-700' : 'bg-gray-200 text-gray-600'}
              `}>
                {type.count}
              </span>
            )}
          </button>
        ))}
      </div>

      {/* Insights Content */}
      <div className="flex-1 overflow-y-auto space-y-3 scrollbar-thin">
        {filteredInsights.length === 0 ? (
          <div className="flex items-center justify-center h-full text-gray-500">
            <div className="text-center">
              <Brain className="mx-auto h-12 w-12 text-gray-400 mb-4" />
              <p className="text-lg font-medium">No insights yet</p>
              <p className="text-sm">
                AI insights will appear here as the interview progresses
              </p>
            </div>
          </div>
        ) : (
          filteredInsights.map((insight) => (
            <InsightItem key={insight.id} insight={insight} />
          ))
        )}
      </div>
    </div>
  );
};

export default AIInsightsPanel;
