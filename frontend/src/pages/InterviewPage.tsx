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
import NewInterviewForm from '../components/interview/NewInterviewForm';
import LoadingSpinner from '../components/common/LoadingSpinner';
import ErrorMessage from '../components/common/ErrorMessage';

const InterviewPage: React.FC = () => {
  const { sessionId } = useParams<{ sessionId: string }>();
  const { tokens } = useAuth(); // Get tokens from auth context
  
  // If sessionId is "new", show the new interview form
  if (sessionId === 'new') {
    return <NewInterviewForm />;
  }
  
  // Hooks
  const { data: session, isLoading, error } = useInterviewSession(sessionId!);
  const { isConnected, connectionState } = useWebSocket(sessionId!, tokens?.accessToken);
  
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
          <button onClick={() => window.history.back()} className="btn-primary">
            Go Back
          </button>
        }
      />
    );
  }

  return (
    <div className="space-y-6">
      {/* Connection Status */}
      <ConnectionStatus isConnected={isConnected} connectionState={connectionState} />
      
      {/* Auto-setup Status */}
      {isConnected && (session as any)?.meeting_url && (
        <div className="bg-green-50 border border-green-200 rounded-lg p-4">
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
      )}
      
      {/* Session Header */}
      <SessionHeader session={session as any} />
      
      {/* Bot Controls */}
      <BotControls sessionId={sessionId!} />
      
      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Transcript Panel */}
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-lg font-semibold text-gray-900">Live Transcript</h3>
            <div className="flex space-x-2">
              <button
                onClick={() => setActiveTab('live')}
                className={`px-3 py-1 rounded text-sm font-medium ${
                  activeTab === 'live'
                    ? 'bg-primary-100 text-primary-700'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                }`}
              >
                Live
              </button>
              <button
                onClick={() => setActiveTab('final')}
                className={`px-3 py-1 rounded text-sm font-medium ${
                  activeTab === 'final'
                    ? 'bg-primary-100 text-primary-700'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                }`}
              >
                Final
              </button>
            </div>
          </div>
          <TranscriptPanel />
        </div>
        
        {/* AI Insights Panel */}
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-lg font-semibold text-gray-900">AI Insights</h3>
            <button
              onClick={() => setShowInsights(!showInsights)}
              className={`px-3 py-1 rounded text-sm font-medium ${
                showInsights
                  ? 'bg-purple-100 text-purple-700'
                  : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
              }`}
            >
              {showInsights ? 'Hide' : 'Show'} Insights
            </button>
          </div>
          {showInsights && <AIInsightsPanel sessionId={sessionId!} />}
        </div>
      </div>
    </div>
  );
};

export default InterviewPage;
