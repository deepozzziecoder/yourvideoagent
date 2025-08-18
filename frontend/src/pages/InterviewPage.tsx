import React, { useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useInterviewSession } from '../hooks/useInterview';
import { useWebSocket } from '../hooks/useWebSocket';
import { useInterviewStore } from '../stores/interviewStore';
import { useAuth } from '../contexts/AuthContext';

import TranscriptPanel from '../components/interview/TranscriptPanel';
import AIInsightsPanel from '../components/interview/AIInsightsPanel';
import BotControls from '../components/interview/BotControls';
import SessionHeader from '../components/interview/SessionHeader';
import ConnectionStatus from '../components/interview/ConnectionStatus';
import LoadingSpinner from '../components/common/LoadingSpinner';
import ErrorMessage from '../components/common/ErrorMessage';

const InterviewPage: React.FC = () => {
  const { sessionId } = useParams<{ sessionId: string }>();
  const { tokens } = useAuth(); // Get tokens from auth context
  
  // Redirect if no sessionId provided
  if (!sessionId) {
    return (
      <ErrorMessage
        title="Invalid Interview URL"
        message="Please provide a valid interview session ID to access the interview."
        action={
          <button onClick={() => window.history.back()} className="inline-flex items-center justify-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-indigo-600 hover:bg-purple-700 transition-colors">
            Go Back
          </button>
        }
      />
    );
  }
  
  // Hooks
  const { data: session, isLoading, error } = useInterviewSession(sessionId);
  const { isConnected, connectionState } = useWebSocket(sessionId, tokens?.accessToken);
  
  // Store
  const { 
    setCurrentSession, 
    clearSession, 
    activeTab, 
    setActiveTab,
    showInsights,
    setShowInsights 
  } = useInterviewStore();

  useEffect(() => {
    if (session) {
      setCurrentSession(session as any);
    }
    
    return () => {
      clearSession();
    };
  }, [session, setCurrentSession, clearSession]);

  if (isLoading) {
    return (
      <div className="flex justify-center items-center h-64">
        <LoadingSpinner size="lg" />
      </div>
    );
  }

  if (error || !session) {
    return (
      <ErrorMessage
        title="Interview not found"
        message="The interview session could not be loaded. Please check the URL and try again."
        action={
          <button onClick={() => window.history.back()} className="inline-flex items-center justify-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-indigo-600 hover:bg-purple-700 transition-colors">
            Go Back
          </button>
        }
      />
    );
  }

  return (
    <div className="w-full max-w-none px-2 md:px-4 mx-auto space-y-3 md:space-y-6">
      {/* Connection Status */}
      <ConnectionStatus isConnected={isConnected} connectionState={connectionState} />
      
      {/* Auto-setup Status */}
      {isConnected && (session as any)?.meeting_url && (
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <div className="bg-green-50 px-3 py-2 md:px-4 md:py-3 border-b border-green-200">
            <div className="flex items-start space-x-2">
              <div className="w-2 h-2 bg-green-500 rounded-full animate-pulse mt-2"></div>
              <div>
                <h4 className="text-sm font-medium text-green-900 mb-1">
                  🤖 AI Interview Assistant Ready
                </h4>
                <p className="text-sm text-green-700">
                  WebSocket connected and bot configured for auto-recording. The interview will automatically 
                  start transcribing and generating AI insights when participants join the meeting.
                </p>
              </div>
            </div>
          </div>
        </div>
      )}
      
      {/* Session Header */}
      <SessionHeader session={session as any} />
      
      {/* Bot Controls */}
      <BotControls sessionId={sessionId} />
      
      {/* Main Content Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-3 md:gap-6">
        {/* Transcript Panel */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <div className="bg-gray-50 px-3 py-2 md:px-4 md:py-3 border-b border-gray-200">
            <div className="flex items-center justify-between">
              <h3 className="text-base md:text-lg font-semibold text-gray-900">Live Transcript</h3>
              <div className="flex space-x-1 md:space-x-2">
                <button
                  onClick={() => setActiveTab('live')}
                  className={`px-2 py-1 md:px-3 rounded text-xs md:text-sm font-medium transition-colors ${
                    activeTab === 'live'
                      ? 'bg-indigo-100 text-indigo-700'
                      : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                  }`}
                >
                  Live
                </button>
                <button
                  onClick={() => setActiveTab('final')}
                  className={`px-2 py-1 md:px-3 rounded text-xs md:text-sm font-medium transition-colors ${
                    activeTab === 'final'
                      ? 'bg-indigo-100 text-indigo-700'
                      : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                  }`}
                >
                  Final
                </button>
              </div>
            </div>
          </div>
          <div className="p-3 md:p-4">
            <TranscriptPanel />
          </div>
        </div>
        
        {/* AI Insights Panel */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <div className="bg-gray-50 px-3 py-2 md:px-4 md:py-3 border-b border-gray-200">
            <div className="flex items-center justify-between">
              <h3 className="text-base md:text-lg font-semibold text-gray-900">AI Insights</h3>
              <button
                onClick={() => setShowInsights(!showInsights)}
                className={`px-2 py-1 md:px-3 rounded text-xs md:text-sm font-medium transition-colors ${
                  showInsights
                    ? 'bg-purple-100 text-purple-700'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                }`}
              >
                {showInsights ? 'Hide' : 'Show'} Insights
              </button>
            </div>
          </div>
          <div className="p-3 md:p-4">
            {showInsights && <AIInsightsPanel sessionId={sessionId} />}
          </div>
        </div>
      </div>
    </div>
  );
};

export default InterviewPage;
