import React from 'react';
import { X, Brain, AlertCircle, CheckCircle, Clock, Target } from 'lucide-react';
import { format } from 'date-fns';

interface Insight {
  id: string;
  session_id: string;
  type: string;
  category: string;
  title: string;
  description: string;
  confidence: number;
  severity: 'low' | 'medium' | 'high';
  timestamp: string;
  context?: {
    call_type?: string;
    type?: string;
  };
  suggestions?: string[];
}

interface InsightsModalProps {
  isOpen: boolean;
  onClose: () => void;
  insights: Insight[];
  sessionId: string;
}

const InsightsModal: React.FC<InsightsModalProps> = ({ isOpen, onClose, insights, sessionId }) => {
  if (!isOpen) return null;

  const parseDescription = (description: string) => {
    try {
      // Remove the ```json prefix and ``` suffix if present
      const cleanDescription = description.replace(/^```json\n/, '').replace(/\n```$/, '');
      return JSON.parse(cleanDescription);
    } catch (error) {
      // If parsing fails, return the raw description
      return { raw_content: description };
    }
  };

  const getSeverityIcon = (severity: string) => {
    switch (severity) {
      case 'high':
        return <AlertCircle className="w-5 h-5 text-red-500" />;
      case 'medium':
        return <AlertCircle className="w-5 h-5 text-yellow-500" />;
      case 'low':
        return <CheckCircle className="w-5 h-5 text-green-500" />;
      default:
        return <Brain className="w-5 h-5 text-blue-500" />;
    }
  };

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case 'high':
        return 'bg-red-50 border-red-200';
      case 'medium':
        return 'bg-yellow-50 border-yellow-200';
      case 'low':
        return 'bg-green-50 border-green-200';
      default:
        return 'bg-blue-50 border-blue-200';
    }
  };

  const renderInsightContent = (insight: Insight) => {
    const parsedData = parseDescription(insight.description);

    if (parsedData.raw_content) {
      return (
        <div className="prose prose-sm max-w-none">
          <p className="text-gray-700 whitespace-pre-wrap">{parsedData.raw_content}</p>
        </div>
      );
    }

    return (
      <div className="space-y-4">
        {/* Overall Assessment */}
        {parsedData.overall_assessment && (
          <div className="bg-gray-50 rounded-lg p-4">
            <h4 className="font-semibold text-gray-900 mb-2">Overall Assessment</h4>
            <span className={`
              inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium capitalize
              ${parsedData.overall_assessment === 'excellent' ? 'bg-green-100 text-green-800' : ''}
              ${parsedData.overall_assessment === 'good' ? 'bg-blue-100 text-blue-800' : ''}
              ${parsedData.overall_assessment === 'fair' ? 'bg-yellow-100 text-yellow-800' : ''}
              ${parsedData.overall_assessment === 'poor' ? 'bg-red-100 text-red-800' : ''}
            `}>
              {parsedData.overall_assessment}
            </span>
          </div>
        )}

        {/* Key Highlights */}
        {parsedData.key_highlights && parsedData.key_highlights.length > 0 && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2 flex items-center">
              <CheckCircle className="w-4 h-4 mr-2 text-green-500" />
              Key Highlights
            </h4>
            <ul className="space-y-2">
              {parsedData.key_highlights.map((highlight: string, index: number) => (
                <li key={index} className="flex items-start">
                  <span className="inline-block w-1.5 h-1.5 bg-green-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                  <span className="text-gray-700">{highlight}</span>
                </li>
              ))}
            </ul>
          </div>
        )}

        {/* Areas of Concern */}
        {parsedData.areas_of_concern && parsedData.areas_of_concern.length > 0 && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2 flex items-center">
              <AlertCircle className="w-4 h-4 mr-2 text-yellow-500" />
              Areas of Concern
            </h4>
            <ul className="space-y-2">
              {parsedData.areas_of_concern.map((concern: string, index: number) => (
                <li key={index} className="flex items-start">
                  <span className="inline-block w-1.5 h-1.5 bg-yellow-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                  <span className="text-gray-700">{concern}</span>
                </li>
              ))}
            </ul>
          </div>
        )}

        {/* Goal Achievement */}
        {parsedData.goal_achievement && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2 flex items-center">
              <Target className="w-4 h-4 mr-2 text-blue-500" />
              Goal Achievement
            </h4>
            <p className="text-gray-700">{parsedData.goal_achievement}</p>
          </div>
        )}

        {/* Communication Quality */}
        {parsedData.communication_quality && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2">Communication Quality</h4>
            <p className="text-gray-700">{parsedData.communication_quality}</p>
          </div>
        )}

        {/* Engagement Level */}
        {parsedData.engagement_level && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2">Engagement Level</h4>
            <p className="text-gray-700">{parsedData.engagement_level}</p>
          </div>
        )}

        {/* Recommendations */}
        {parsedData.recommendations && parsedData.recommendations.length > 0 && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2 flex items-center">
              <Brain className="w-4 h-4 mr-2 text-purple-500" />
              Recommendations
            </h4>
            <ul className="space-y-2">
              {parsedData.recommendations.map((recommendation: string, index: number) => (
                <li key={index} className="flex items-start">
                  <span className="inline-block w-1.5 h-1.5 bg-purple-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                  <span className="text-gray-700">{recommendation}</span>
                </li>
              ))}
            </ul>
          </div>
        )}

        {/* Next Steps */}
        {parsedData.next_steps && parsedData.next_steps.length > 0 && (
          <div>
            <h4 className="font-semibold text-gray-900 mb-2 flex items-center">
              <Clock className="w-4 h-4 mr-2 text-indigo-500" />
              Next Steps
            </h4>
            <ul className="space-y-2">
              {parsedData.next_steps.map((step: string, index: number) => (
                <li key={index} className="flex items-start">
                  <span className="inline-block w-1.5 h-1.5 bg-indigo-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                  <span className="text-gray-700">{step}</span>
                </li>
              ))}
            </ul>
          </div>
        )}

        {/* Confidence Score */}
        {parsedData.confidence && (
          <div className="bg-gray-50 rounded-lg p-3">
            <div className="flex items-center justify-between">
              <span className="text-sm font-medium text-gray-900">AI Confidence Score</span>
              <span className="text-sm font-semibold text-gray-900">
                {Math.round(parsedData.confidence * 100)}%
              </span>
            </div>
            <div className="mt-2 w-full bg-gray-200 rounded-full h-2">
              <div 
                className="bg-blue-600 h-2 rounded-full transition-all duration-300"
                style={{ width: `${parsedData.confidence * 100}%` }}
              ></div>
            </div>
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex items-center justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        {/* Background overlay */}
        <div 
          className="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
          onClick={onClose}
        ></div>

        {/* Modal panel */}
        <div className="inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-4xl sm:w-full sm:p-6">
          {/* Header */}
          <div className="flex items-center justify-between mb-6">
            <div className="flex items-center space-x-3">
              <div className="p-2 bg-purple-100 rounded-lg">
                <Brain className="w-6 h-6 text-purple-600" />
              </div>
              <div>
                <h3 className="text-lg font-semibold text-gray-900">
                  AI Insights & Analysis
                </h3>
                <p className="text-sm text-gray-500">
                  Session: {sessionId} • {insights.length} insight{insights.length !== 1 ? 's' : ''}
                </p>
              </div>
            </div>
            <button
              onClick={onClose}
              className="p-2 text-gray-400 hover:text-gray-600 rounded-lg hover:bg-gray-100"
            >
              <X className="w-5 h-5" />
            </button>
          </div>

          {/* Content */}
          <div className="max-h-96 overflow-y-auto space-y-6">
            {insights.map((insight) => (
              <div
                key={insight.id}
                className={`border rounded-lg p-6 ${getSeverityColor(insight.severity)}`}
              >
                {/* Insight Header */}
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-start space-x-3">
                    {getSeverityIcon(insight.severity)}
                    <div>
                      <h4 className="font-semibold text-gray-900">{insight.title}</h4>
                      <div className="flex items-center space-x-3 mt-1">
                        <span className="text-xs text-gray-500 capitalize">
                          {insight.category.replace(/_/g, ' ')}
                        </span>
                        <span className="text-xs text-gray-500">
                          {format(new Date(insight.timestamp), 'MMM d, yyyy h:mm a')}
                        </span>
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center space-x-2">
                    <span className="text-xs bg-blue-100 text-blue-800 px-2 py-1 rounded">
                      {Math.round(insight.confidence * 100)}% confidence
                    </span>
                  </div>
                </div>

                {/* Insight Content */}
                {renderInsightContent(insight)}

                {/* Context */}
                {insight.context && (
                  <div className="mt-4 pt-4 border-t border-gray-200">
                    <div className="flex items-center space-x-4 text-xs text-gray-500">
                      {insight.context.call_type && (
                        <span>Call Type: {insight.context.call_type.replace(/_/g, ' ')}</span>
                      )}
                      {insight.context.type && (
                        <span>Analysis Type: {insight.context.type}</span>
                      )}
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>

          {/* Footer */}
          <div className="mt-6 pt-4 border-t border-gray-200">
            <div className="flex justify-end">
              <button
                onClick={onClose}
                className="btn-secondary"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default InsightsModal;
