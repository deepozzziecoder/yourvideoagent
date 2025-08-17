import React, { useState } from 'react';
import { X, Brain, CheckCircle, AlertCircle, FileText, XCircle, ChevronDown, ChevronUp, Lightbulb } from 'lucide-react';
import { format } from 'date-fns';

interface AIInsight {
  id: string;
  session_id: string;
  type: string;
  category: string;
  title: string;
  description: string;
  confidence: number;
  severity: string;
  timestamp: string;
  context?: any;
  suggestions?: any[];
}

interface InsightsModalProps {
  isOpen: boolean;
  onClose: () => void;
  insights: AIInsight[];
  sessionId: string;
}

const InsightsModal: React.FC<InsightsModalProps> = ({ isOpen, onClose, insights }) => {
  const [expandedSuggestions, setExpandedSuggestions] = useState<Set<string>>(new Set());
  
  if (!isOpen) return null;

  const toggleSuggestions = (insightId: string) => {
    const newExpanded = new Set(expandedSuggestions);
    if (newExpanded.has(insightId)) {
      newExpanded.delete(insightId);
    } else {
      newExpanded.add(insightId);
    }
    setExpandedSuggestions(newExpanded);
  };

  const parseInsightDescription = (description: string) => {
    try {
      // Clean up markdown code blocks and backticks
      let cleanedDescription = description;
      
      // Remove markdown code blocks (```json and ```)
      cleanedDescription = cleanedDescription.replace(/```json\s*/g, '');
      cleanedDescription = cleanedDescription.replace(/```\s*/g, '');
      
      // Remove any remaining backticks
      cleanedDescription = cleanedDescription.replace(/`/g, '');
      
      // Trim whitespace
      cleanedDescription = cleanedDescription.trim();
      
      // Try to parse as JSON
      const parsed = JSON.parse(cleanedDescription);
      return parsed;
    } catch (error) {
      console.warn('Failed to parse insight description as JSON:', error);
      // If not JSON, return as plain text (also clean backticks)
      const cleanedText = description.replace(/```json\s*/g, '').replace(/```\s*/g, '').replace(/`/g, '').trim();
      return { content: cleanedText };
    }
  };

  // Parse suggestions from insight description or metadata
  const extractSuggestions = (insight: AIInsight): string[] => {
    // First check if suggestions exist in the insight object directly
    if (insight.suggestions && insight.suggestions.length > 0) {
      return insight.suggestions;
    }

    // Try to extract from description if it contains "Show suggestions"
    const description = insight.description;
    const suggestionMatch = description.match(/Show suggestions \((\d+)\)/i);
    
    if (suggestionMatch) {
      // Look for suggestions in the text following "Show suggestions"
      const parts = description.split(/Show suggestions \(\d+\)/i);
      if (parts.length > 1) {
        // Try to extract suggestions from the remaining text
        const suggestionText = parts[1].trim();
        if (suggestionText) {
          // Simple heuristic: split by periods, bullets, or line breaks
          const extracted = suggestionText
            .split(/[•\n]|(\d+\.)|(-\s)/)
            .map(s => s.trim())
            .filter(s => s && s.length > 10); // Filter out empty or very short strings
          
          if (extracted.length > 0) {
            return extracted;
          }
        }
      }
      
      // Fallback: generate generic suggestions based on the insight type
      return generateDefaultSuggestions(insight);
    }

    return [];
  };

  // Generate default suggestions based on insight type and content
  const generateDefaultSuggestions = (insight: AIInsight): string[] => {
    const suggestions: string[] = [];
    
    switch (insight.type) {
      case 'technical':
        suggestions.push(
          "Ensure all technical systems are functioning properly",
          "Document any technical issues for follow-up",
          "Consider having backup plans for technical difficulties"
        );
        break;
      case 'communication':
        suggestions.push(
          "Acknowledge the communication style observed",
          "Encourage clear and direct communication",
          "Ask clarifying questions if needed"
        );
        break;
      case 'engagement':
        suggestions.push(
          "Maintain the positive engagement level",
          "Build on the enthusiasm shown",
          "Use this momentum to drive productive discussion"
        );
        break;
      case 'behavioral':
        suggestions.push(
          "Note the behavioral pattern for future reference",
          "Adapt communication style to match participant preferences",
          "Consider how this affects meeting dynamics"
        );
        break;
      default:
        suggestions.push(
          "Consider the implications of this insight",
          "Discuss with team if appropriate",
          "Monitor for similar patterns in future sessions"
        );
    }

    return suggestions.slice(0, 3); // Limit to 3 suggestions
  };

  const getInsightIcon = (type: string) => {
    switch (type) {
      case 'summary':
        return <FileText className="h-5 w-5" />;
      case 'key_point':
        return <CheckCircle className="h-5 w-5" />;
      case 'concern':
        return <AlertCircle className="h-5 w-5" />;
      case 'action_item':
        return <XCircle className="h-5 w-5" />;
      default:
        return <Brain className="h-5 w-5" />;
    }
  };

  const getInsightColor = (type: string) => {
    switch (type) {
      case 'summary':
        return 'bg-blue-100 text-blue-800 border-blue-200';
      case 'key_point':
        return 'bg-green-100 text-green-800 border-green-200';
      case 'concern':
        return 'bg-yellow-100 text-yellow-800 border-yellow-200';
      case 'action_item':
        return 'bg-red-100 text-red-800 border-red-200';
      default:
        return 'bg-gray-100 text-gray-800 border-gray-200';
    }
  };

  const renderInsightContent = (insight: AIInsight) => {
    // Clean the description to remove "Show suggestions" text
    let cleanedDescription = insight.description;
    cleanedDescription = cleanedDescription.replace(/Show suggestions \(\d+\)/gi, '').trim();
    
    const parsed = parseInsightDescription(cleanedDescription);
    
    if (typeof parsed === 'object' && parsed.overall_assessment) {
      // This is a structured meeting summary
      return (
        <div className="space-y-4">
          <div>
            <span className="font-medium text-gray-900">Overall Assessment: </span>
            <span className={`inline-block px-3 py-1 rounded-full text-sm font-medium ${
              parsed.overall_assessment === 'poor' ? 'bg-red-100 text-red-800' :
              parsed.overall_assessment === 'good' ? 'bg-green-100 text-green-800' :
              'bg-yellow-100 text-yellow-800'
            }`}>
              {parsed.overall_assessment}
            </span>
          </div>
          
          {parsed.key_highlights && parsed.key_highlights.length > 0 && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Key Highlights:</h4>
              <ul className="list-disc list-inside text-sm text-gray-700 space-y-1 ml-4">
                {parsed.key_highlights.map((highlight: string, index: number) => (
                  <li key={index}>{highlight}</li>
                ))}
              </ul>
            </div>
          )}
          
          {parsed.areas_of_concern && parsed.areas_of_concern.length > 0 && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Areas of Concern:</h4>
              <ul className="list-disc list-inside text-sm text-gray-700 space-y-1 ml-4">
                {parsed.areas_of_concern.map((concern: string, index: number) => (
                  <li key={index}>{concern}</li>
                ))}
              </ul>
            </div>
          )}
          
          {parsed.recommendations && parsed.recommendations.length > 0 && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Recommendations:</h4>
              <ul className="list-disc list-inside text-sm text-gray-700 space-y-1 ml-4">
                {parsed.recommendations.map((rec: string, index: number) => (
                  <li key={index}>{rec}</li>
                ))}
              </ul>
            </div>
          )}
          
          {parsed.goal_achievement && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Goal Achievement:</h4>
              <p className="text-sm text-gray-700">{parsed.goal_achievement}</p>
            </div>
          )}
          
          {parsed.communication_quality && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Communication Quality:</h4>
              <p className="text-sm text-gray-700">{parsed.communication_quality}</p>
            </div>
          )}
          
          {parsed.engagement_level && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Engagement Level:</h4>
              <p className="text-sm text-gray-700">{parsed.engagement_level}</p>
            </div>
          )}
          
          {parsed.next_steps && parsed.next_steps.length > 0 && (
            <div>
              <h4 className="font-medium text-gray-900 mb-2">Next Steps:</h4>
              <ul className="list-disc list-inside text-sm text-gray-700 space-y-1 ml-4">
                {parsed.next_steps.map((step: string, index: number) => (
                  <li key={index}>{step}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      );
    } else {
      // Plain text or simple content
      return (
        <p className="text-sm text-gray-700 leading-relaxed">
          {parsed.content || cleanedDescription}
        </p>
      );
    }
  };

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div className="bg-white rounded-lg max-w-4xl w-full max-h-[90vh] overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between p-6 border-b border-gray-200">
          <div className="flex items-center space-x-3">
            <Brain className="h-6 w-6 text-purple-600" />
            <h2 className="text-xl font-semibold text-gray-900">
              AI Insights for Session
            </h2>
            <span className="bg-gray-100 text-gray-700 px-2 py-1 rounded text-sm">
              {insights.length} insights
            </span>
          </div>
          <button
            onClick={onClose}
            className="text-gray-400 hover:text-gray-600 transition-colors"
          >
            <X className="h-6 w-6" />
          </button>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto p-6">
          {insights.length === 0 ? (
            <div className="text-center py-12">
              <Brain className="w-12 h-12 text-gray-400 mx-auto mb-4" />
              <h3 className="text-lg font-medium text-gray-900 mb-2">No insights available</h3>
              <p className="text-gray-500">
                AI insights will be generated automatically after the video call is completed.
              </p>
            </div>
          ) : (
            <div className="space-y-6">
              {insights.map((insight) => (
                <div 
                  key={insight.id} 
                  className={`border rounded-lg p-6 ${getInsightColor(insight.type)}`}
                >
                  <div className="flex items-start justify-between mb-4">
                    <div className="flex items-center space-x-3">
                      {getInsightIcon(insight.type)}
                      <div>
                        <h3 className="text-lg font-semibold text-gray-900">
                          {insight.title}
                        </h3>
                        {insight.category && (
                          <p className="text-sm text-gray-600 mt-1">
                            {insight.category.replace('_', ' ')}
                          </p>
                        )}
                      </div>
                    </div>
                    <div className="text-right">
                      <div className="flex items-center space-x-2 text-sm text-gray-600">
                        <span>Confidence: {Math.round(insight.confidence * 100)}%</span>
                        {insight.severity && (
                          <span className={`px-2 py-1 rounded text-xs font-medium ${
                            insight.severity === 'high' ? 'bg-red-100 text-red-800' :
                            insight.severity === 'medium' ? 'bg-yellow-100 text-yellow-800' :
                            'bg-blue-100 text-blue-800'
                          }`}>
                            {insight.severity}
                          </span>
                        )}
                      </div>
                      <p className="text-xs text-gray-500 mt-1">
                        {format(new Date(insight.timestamp), 'MMM d, yyyy h:mm a')}
                      </p>
                    </div>
                  </div>

                  <div className="mt-4">
                    {renderInsightContent(insight)}
                  </div>

                  {/* Enhanced Suggestions Section */}
                  {(() => {
                    const suggestions = extractSuggestions(insight);
                    return suggestions.length > 0 && (
                      <div className="mt-4">
                        <button
                          onClick={() => toggleSuggestions(insight.id)}
                          className="flex items-center justify-between w-full p-3 bg-blue-50 hover:bg-blue-100 rounded-lg border border-blue-200 transition-colors"
                        >
                          <div className="flex items-center space-x-2">
                            <Lightbulb className="h-4 w-4 text-blue-600" />
                            <span className="font-medium text-blue-900">
                              Show {suggestions.length} Actionable Suggestion{suggestions.length > 1 ? 's' : ''}
                            </span>
                          </div>
                          {expandedSuggestions.has(insight.id) ? (
                            <ChevronUp className="h-4 w-4 text-blue-600" />
                          ) : (
                            <ChevronDown className="h-4 w-4 text-blue-600" />
                          )}
                        </button>
                        
                        {expandedSuggestions.has(insight.id) && (
                          <div className="mt-3 p-4 bg-gradient-to-r from-blue-50 to-indigo-50 rounded-lg border border-blue-200">
                            <h4 className="font-semibold text-blue-900 mb-3 flex items-center">
                              <Lightbulb className="h-4 w-4 mr-2" />
                              Recommended Actions:
                            </h4>
                            <div className="space-y-3">
                              {suggestions.map((suggestion: string, idx: number) => (
                                <div key={idx} className="flex items-start space-x-3 p-3 bg-white rounded-md border border-blue-100">
                                  <div className="flex-shrink-0 w-6 h-6 bg-blue-600 text-white rounded-full flex items-center justify-center text-xs font-bold">
                                    {idx + 1}
                                  </div>
                                  <div className="flex-1">
                                    <p className="text-sm text-gray-800 leading-relaxed">{suggestion}</p>
                                  </div>
                                </div>
                              ))}
                            </div>
                            <div className="mt-3 pt-3 border-t border-blue-200">
                              <p className="text-xs text-blue-700 italic">
                                💡 These suggestions are AI-generated based on the conversation context. Use your judgment to determine the best course of action.
                              </p>
                            </div>
                          </div>
                        )}
                      </div>
                    );
                  })()}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="border-t border-gray-200 px-6 py-4 bg-gray-50">
          <div className="flex justify-between items-center">
            <p className="text-sm text-gray-600">
              Insights generated using AI analysis of video call content
            </p>
            <button
              onClick={onClose}
              className="btn-primary"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};

export default InsightsModal;
