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
    <div className={`bg-white border-radius rounded-lg p-4 mb-3 border-l-4 ${getSeverityColor(insight.severity)} shadow-sm`}>
      <div className="flex items-start justify-between">
        <div className="flex items-start space-x-3 flex-1">
          <Icon className="w-5 h-5 text-purple-600 mt-0.5 flex-shrink-0" />
          <div className="flex-1">
            <div className="flex items-center space-x-2 mb-1 flex-wrap">
              <h4 className="text-sm font-semibold text-gray-900">{insight.title}</h4>
              <span className={`text-xs font-medium ${getConfidenceColor(insight.confidence)}`}>
                {Math.round(insight.confidence * 100)}%
              </span>
            </div>
            
            {/* Prioritize suggestions as primary content */}
            {insight.suggestions && insight.suggestions.length > 0 ? (
              <div className="mb-2">
                <div className="mb-2">
                  <h5 className="text-xs font-semibold text-purple-700 mb-1">
                    Next Actions:
                  </h5>
                  <ul className="space-y-1">
                    {insight.suggestions.map((suggestion, index) => (
                      <li key={index} className="text-sm text-gray-800 pl-2 border-l-2 border-purple-300 relative">
                        <span className="absolute left-[-0.25rem] text-purple-600">•</span>
                        {suggestion}
                      </li>
                    ))}
                  </ul>
                </div>
                
                {/* Show description as secondary with expand/collapse */}
                <div>
                  <button
                    onClick={() => setExpanded(!expanded)}
                    className="text-xs text-gray-600 hover:text-gray-800 font-medium bg-none border-none cursor-pointer p-0"
                  >
                    {expanded ? 'Hide' : 'Show'} details
                  </button>
                  
                  {expanded && (
                    <div className="text-xs text-gray-600 mt-1 bg-gray-50 p-2 rounded">
                      {insight.description}
                    </div>
                  )}
                </div>
              </div>
            ) : (
              /* If no suggestions, show description as primary */
              <p className="text-sm text-gray-700 mb-2 line-height-1-4">{insight.description}</p>
            )}
          </div>
        </div>
        
        <div className="text-xs text-gray-500 ml-2 flex-shrink-0">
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


  // Helper function to calculate similarity between two insights
  const calculateInsightSimilarity = (insight1: AIInsightData, insight2: AIInsightData): number => {
    const titleSimilarity = insight1.title.toLowerCase() === insight2.title.toLowerCase() ? 1 : 0;
    const categorySimilarity = insight1.category === insight2.category ? 1 : 0;
    const typeSimilarity = insight1.type === insight2.type ? 1 : 0;
    
    // Check description similarity (simple containment check)
    const desc1 = insight1.description.toLowerCase();
    const desc2 = insight2.description.toLowerCase();
    const descSimilarity = desc1.includes(desc2) || desc2.includes(desc1) ? 0.8 : 0;
    
    // Weighted similarity
    return (titleSimilarity * 0.4 + categorySimilarity * 0.3 + typeSimilarity * 0.2 + descSimilarity * 0.1);
  };

  // Deduplicate insights from multiple sources
  const deduplicateInsights = (realTimeInsights: AIInsightData[], serverInsights: AIInsightData[]): AIInsightData[] => {
    const combined = [...realTimeInsights];
    
    // Add server insights only if they're not duplicates
    serverInsights.forEach(serverInsight => {
      const isDuplicate = combined.some(insight => {
        const similarity = calculateInsightSimilarity(insight, serverInsight);
        return similarity > 0.8; // 80% similarity threshold
      });
      
      if (!isDuplicate) {
        combined.push(serverInsight);
      }
    });
    
    // Sort by timestamp (newest first)
    return combined.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime());
  };

  // Combine and deduplicate insights from both sources
  const allInsights = deduplicateInsights(
    insights, 
    ((serverInsights as any)?.insights || [])
  );
  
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
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 h-[500px] md:h-[600px] flex flex-col">
      {/* Header */}
      <div className="p-4 border-b border-gray-200 bg-gray-50">
        <div className="flex items-center justify-between mb-3">
          <div>
            <h3 className="text-lg font-semibold text-gray-900 m-0">AI Insights</h3>
            <p className="text-sm text-gray-600 mt-1">Real-time analysis and coaching</p>
          </div>
          <button
            onClick={() => generateSummary()}
            disabled={isGenerating}
            className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-3 rounded-lg text-sm disabled:opacity-50 transition-colors"
          >
            {isGenerating ? 'Generating...' : 'Generate Summary'}
          </button>
        </div>

        {/* Filter Tabs */}
        <div className="flex flex-wrap gap-1">
          {insightTypes.map(type => (
            <button
              key={type.key}
              onClick={() => setFilter(type.key)}
              className={`
                flex items-center gap-1 px-3 py-1 rounded text-xs font-medium transition-colors border
                ${filter === type.key
                  ? 'bg-white text-purple-700 shadow-sm border-purple-300'
                  : 'text-gray-600 hover:text-gray-900 bg-white border-gray-300 hover:border-gray-400'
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
      </div>

      {/* Insights Content */}
      <div className="flex-1 overflow-y-auto p-4" style={{scrollbarWidth: 'thin'}}>
        {filteredInsights.length === 0 ? (
          <div className="flex items-center justify-center h-full text-gray-500">
            <div className="text-center">
              <svg className="mx-auto h-12 w-12 text-gray-400 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z"></path>
              </svg>
              <p className="text-lg font-medium">No insights yet</p>
              <p className="text-sm">
                AI insights will appear here as the interview progresses
              </p>
            </div>
          </div>
        ) : (
          <div className="space-y-3">
            {filteredInsights.map((insight) => (
              <InsightItem key={insight.id} insight={insight} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default AIInsightsPanel;
