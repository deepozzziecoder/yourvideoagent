import React, { useState, useEffect } from 'react';
import { Play, Square, Mic, Settings, AlertCircle, CheckCircle } from 'lucide-react';
import { useStartRecallBot, useStopRecallBot, useBotStatus } from '../../hooks/useInterview';
import { useInterviewStore } from '../../stores/interviewStore';

interface BotControlsProps {
  sessionId: string;
}

const BotControls: React.FC<BotControlsProps> = ({ sessionId }) => {
  const [meetingUrl, setMeetingUrl] = useState('');
  const [showUrlInput, setShowUrlInput] = useState(false);
  const [autoStartAttempted, setAutoStartAttempted] = useState(false);
  
  const { currentSession, isRecording, setRecording } = useInterviewStore();
  const { data: botStatus } = useBotStatus(sessionId);
  const { mutate: startBot, isPending: isStarting } = useStartRecallBot();
  const { mutate: stopBot, isPending: isStopping } = useStopRecallBot();

  // Auto-start bot when component mounts if meeting URL is available
  useEffect(() => {
    if (!autoStartAttempted && currentSession?.meeting_url && !isRecording && !isStarting) {
      console.log('[BotControls] Auto-starting bot for session:', sessionId);
      setAutoStartAttempted(true);
      
      startBot(
        { sessionId, meetingUrl: currentSession.meeting_url },
        {
          onSuccess: () => {
            console.log('[BotControls] Auto-start successful');
            setRecording(true);
          },
          onError: (error) => {
            console.error('[BotControls] Auto-start failed:', error);
            // Don't set autoStartAttempted to false here to avoid infinite retries
            // User can manually start if auto-start fails
          }
        }
      );
    }
  }, [currentSession?.meeting_url, isRecording, isStarting, autoStartAttempted, sessionId, startBot, setRecording]);

  const handleStartRecording = () => {
    if (!meetingUrl && !currentSession?.meeting_url) {
      setShowUrlInput(true);
      return;
    }

    const urlToUse = meetingUrl || currentSession?.meeting_url || '';
    startBot(
      { sessionId, meetingUrl: urlToUse },
      {
        onSuccess: () => {
          setRecording(true);
          setShowUrlInput(false);
          setMeetingUrl('');
        },
        onError: (error) => {
          console.error('Failed to start bot:', error);
        }
      }
    );
  };

  const handleStopRecording = () => {
    stopBot(sessionId, {
      onSuccess: () => {
        setRecording(false);
      },
      onError: (error) => {
        console.error('Failed to stop bot:', error);
      }
    });
  };

  const getBotStatusInfo = () => {
    if (!botStatus) return { status: 'disconnected', color: 'gray', text: 'Not Connected' };
    
    switch ((botStatus as any).status) {
      case 'joining_call':
        return { status: 'connecting', color: 'yellow', text: 'Joining Call...' };
      case 'in_meeting':
        return { status: 'recording', color: 'green', text: 'Recording' };
      case 'call_ended':
        return { status: 'ended', color: 'blue', text: 'Call Ended' };
      case 'done':
        return { status: 'completed', color: 'blue', text: 'Completed' };
      default:
        if (autoStartAttempted && !isRecording) {
          return { status: 'ready', color: 'blue', text: 'Ready' };
        }
        return { status: 'disconnected', color: 'gray', text: 'Ready to Start' };
    }
  };

  const statusInfo = getBotStatusInfo();

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 mb-4">
      <div className="p-4">
        <div className="flex items-center justify-between flex-wrap gap-3">
          <div className="flex items-center space-x-4">
            {/* Bot Status */}
            <div className="flex items-center space-x-2">
              <div className={`w-3 h-3 rounded-full ${
                statusInfo.color === 'green' ? 'bg-green-500 animate-pulse' :
                statusInfo.color === 'yellow' ? 'bg-yellow-500 animate-pulse' :
                statusInfo.color === 'blue' ? 'bg-blue-500' :
                'bg-gray-300'
              }`} />
              <span className="text-sm font-medium text-gray-700">
                {statusInfo.text}
              </span>
              {autoStartAttempted && currentSession?.meeting_url && (
                <div title="Auto-start enabled">
                  <CheckCircle className="w-4 h-4 text-green-500" />
                </div>
              )}
            </div>

            {/* Recording Controls - Show manual controls only if auto-start wasn't attempted or failed */}
            {(!autoStartAttempted || !currentSession?.meeting_url) && (
              <div className="flex space-x-2">
                {!isRecording ? (
                  <button
                    onClick={handleStartRecording}
                    disabled={isStarting}
                    className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-lg transition-colors flex items-center space-x-2 disabled:opacity-50"
                  >
                    <Play className="w-4 h-4" />
                    <span>{isStarting ? 'Starting...' : 'Start Recording'}</span>
                  </button>
                ) : (
                  <button
                    onClick={handleStopRecording}
                    disabled={isStopping}
                    className="bg-red-600 hover:bg-red-700 text-white font-medium py-2 px-4 rounded-lg transition-colors flex items-center space-x-2 disabled:opacity-50"
                  >
                    <Square className="w-4 h-4" />
                    <span>{isStopping ? 'Stopping...' : 'Stop Recording'}</span>
                  </button>
                )}
              </div>
            )}
            
            {/* Always show stop button when recording */}
            {isRecording && (
              <div className="flex space-x-2">
                <button
                  onClick={handleStopRecording}
                  disabled={isStopping}
                  className="bg-red-600 hover:bg-red-700 text-white font-medium py-2 px-4 rounded-lg transition-colors flex items-center space-x-2 disabled:opacity-50"
                >
                  <Square className="w-4 h-4" />
                  <span>{isStopping ? 'Stopping...' : 'Stop Recording'}</span>
                </button>
              </div>
            )}
          </div>

          {/* Settings */}
          <button className="p-2 text-gray-400 hover:text-gray-600 transition-colors">
            <Settings className="w-5 h-5" />
          </button>
        </div>

        {/* Meeting URL Input */}
        {showUrlInput && (
          <div className="mt-4 p-4 bg-blue-50 border border-blue-200 rounded-lg">
            <div className="flex items-start space-x-2">
              <AlertCircle className="w-5 h-5 text-blue-600 mt-0.5 flex-shrink-0" />
              <div className="flex-1">
                <h4 className="text-sm font-medium text-blue-900 mb-2">
                  Meeting URL Required
                </h4>
                <input
                  type="url"
                  value={meetingUrl}
                  onChange={(e) => setMeetingUrl(e.target.value)}
                  placeholder="https://zoom.us/j/123456789 or https://meet.google.com/abc-def-ghi"
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 mb-3"
                />
                <div className="flex space-x-2">
                  <button
                    onClick={handleStartRecording}
                    disabled={!meetingUrl || isStarting}
                    className="bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-3 rounded-lg text-sm disabled:opacity-50 transition-colors"
                  >
                    Start Recording
                  </button>
                  <button
                    onClick={() => setShowUrlInput(false)}
                    className="bg-gray-600 hover:bg-gray-700 text-white font-medium py-2 px-3 rounded-lg text-sm transition-colors"
                  >
                    Cancel
                  </button>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Recording Stats */}
        {isRecording && (
          <div className="mt-4 p-4 bg-green-50 border border-green-200 rounded-lg">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-2">
                <div className="w-2 h-2 bg-red-500 rounded-full animate-pulse"></div>
                <span className="text-sm font-medium text-green-900">
                  AI Bot Active - Real-time analysis in progress
                </span>
              </div>
              <div className="flex items-center space-x-4 text-sm text-green-700">
                <div className="flex items-center space-x-1">
                  <Mic className="w-4 h-4" />
                  <span>Audio: Active</span>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default BotControls;
