import React, { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { 
  ArrowLeft, 
  Users, 
  Calendar, 
  Clock, 
  Mic, 
  MessageSquare, 
  Brain,
  Download,
  Copy
} from 'lucide-react';
import { format } from 'date-fns';
import { useInterviewSession, useSessionTranscripts, useSessionInsights } from '../hooks/useInterview';
import LoadingSpinner from './common/LoadingSpinner';
import ErrorMessage from './common/ErrorMessage';

interface Transcript {
  id: string;
  speaker_name: string;
  speaker_email?: string;
  content: string;
  start_time_ms: number;
  end_time_ms: number;
  sequence_number: number;
  confidence_score: number;
  timestamp: string;
  is_host: boolean;
  word_count: number;
}

interface Insight {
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
  suggestions?: string[];
}

const SessionDetails: React.FC = () => {
  const { sessionId } = useParams<{ sessionId: string }>();
  const navigate = useNavigate();
  const [activeTab, setActiveTab] = useState<'transcripts' | 'insights'>('transcripts');

  const { data: session, isLoading: sessionLoading, error: sessionError } = useInterviewSession(sessionId!);
  const { data: transcriptsData, isLoading: transcriptsLoading } = useSessionTranscripts(sessionId!);
  const { data: insightsData, isLoading: insightsLoading } = useSessionInsights(sessionId!);

  // Extract transcripts and insights from response
  const transcripts: Transcript[] = (transcriptsData as any)?.transcripts || [];
  const insights: Insight[] = (insightsData as any)?.insights || [];
  
  // Cast session to proper type
  const sessionData = session as any;

  if (sessionLoading) {
    return (
      <div className="flex justify-center items-center h-64">
        <LoadingSpinner size="lg" />
      </div>
    );
  }

  if (sessionError || !session) {
    return (
      <ErrorMessage
        title="Session not found"
        message="The video call session you're looking for doesn't exist or you don't have access to it."
        action={
          <button onClick={() => navigate('/dashboard')} className="btn-primary">
            Back to Dashboard
          </button>
        }
      />
    );
  }

  const downloadTranscripts = () => {
    const content = transcripts
      .map((t: Transcript) => `[${format(new Date(t.start_time_ms), 'HH:mm:ss')}] ${t.speaker_name}: ${t.content}`)
      .join('\n\n');
    
    const blob = new Blob([content], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `video-call-transcript-${sessionId}-${format(new Date(), 'yyyy-MM-dd')}.txt`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const copyTranscripts = async () => {
    const content = transcripts
      .map((t: Transcript) => `${t.speaker_name}: ${t.content}`)
      .join('\n\n');
    
    try {
      await navigator.clipboard.writeText(content);
      // TODO: Show success toast
    } catch (err) {
      console.error('Failed to copy:', err);
    }
  };

  const formatDuration = (startMs: number, endMs: number) => {
    const durationMs = endMs - startMs;
    const seconds = Math.round(durationMs / 1000);
    const minutes = Math.floor(seconds / 60);
    const remainingSeconds = seconds % 60;
    return `${minutes}:${remainingSeconds.toString().padStart(2, '0')}`;
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-4">
          <button
            onClick={() => navigate('/dashboard')}
            className="p-2 text-gray-500 hover:text-gray-700 rounded-lg hover:bg-gray-100"
          >
            <ArrowLeft className="w-5 h-5" />
          </button>
          <div>
            <h1 className="text-2xl font-bold text-gray-900">
              Video Call Session
            </h1>
            <p className="text-gray-600">
              {sessionData.candidate_name || 'Anonymous Participant'} • {format(new Date(sessionData.scheduled_at), 'MMM d, yyyy')}
            </p>
          </div>
        </div>
        
        <div className="flex items-center space-x-2">
          <span className={`
            badge
            ${sessionData.status === 'completed' ? 'badge-success' : ''}
            ${sessionData.status === 'in_progress' ? 'badge-warning' : ''}
            ${sessionData.status === 'scheduled' ? 'bg-blue-100 text-blue-800' : ''}
          `}>
            {sessionData.status.replace('_', ' ')}
          </span>
        </div>
      </div>

      {/* Session Info Cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="card">
          <div className="flex items-center">
            <Users className="w-8 h-8 text-blue-600 mr-3" />
            <div>
              <p className="text-sm text-gray-500">Participant</p>
              <p className="font-semibold">{sessionData.candidate_name || 'Anonymous'}</p>
            </div>
          </div>
        </div>
        
        <div className="card">
          <div className="flex items-center">
            <Calendar className="w-8 h-8 text-green-600 mr-3" />
            <div>
              <p className="text-sm text-gray-500">Date</p>
              <p className="font-semibold">{format(new Date(sessionData.scheduled_at), 'MMM d, yyyy')}</p>
            </div>
          </div>
        </div>
        
        <div className="card">
          <div className="flex items-center">
            <Clock className="w-8 h-8 text-purple-600 mr-3" />
            <div>
              <p className="text-sm text-gray-500">Time</p>
              <p className="font-semibold">{format(new Date(sessionData.scheduled_at), 'h:mm a')}</p>
            </div>
          </div>
        </div>
        
        <div className="card">
          <div className="flex items-center">
            <MessageSquare className="w-8 h-8 text-orange-600 mr-3" />
            <div>
              <p className="text-sm text-gray-500">Transcripts</p>
              <p className="font-semibold">{transcripts.length} segments</p>
            </div>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="border-b border-gray-200">
        <nav className="-mb-px flex space-x-8">
          <button
            onClick={() => setActiveTab('transcripts')}
            className={`
              py-2 px-1 border-b-2 font-medium text-sm
              ${activeTab === 'transcripts'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }
            `}
          >
            <div className="flex items-center">
              <Mic className="w-4 h-4 mr-2" />
              Transcripts ({transcripts.length})
            </div>
          </button>
          
          <button
            onClick={() => setActiveTab('insights')}
            className={`
              py-2 px-1 border-b-2 font-medium text-sm
              ${activeTab === 'insights'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }
            `}
          >
            <div className="flex items-center">
              <Brain className="w-4 h-4 mr-2" />
              AI Insights ({insights.length})
            </div>
          </button>
        </nav>
      </div>

      {/* Content */}
      <div className="card">
        {activeTab === 'transcripts' && (
          <div>
            {/* Transcripts Header */}
            <div className="flex items-center justify-between mb-6">
              <h3 className="text-lg font-semibold text-gray-900">Call Transcripts</h3>
              {transcripts.length > 0 && (
                <div className="flex space-x-2">
                  <button
                    onClick={copyTranscripts}
                    className="btn-secondary text-sm"
                  >
                    <Copy className="w-4 h-4 mr-2" />
                    Copy
                  </button>
                  <button
                    onClick={downloadTranscripts}
                    className="btn-secondary text-sm"
                  >
                    <Download className="w-4 h-4 mr-2" />
                    Download
                  </button>
                </div>
              )}
            </div>

            {/* Transcripts Content */}
            {transcriptsLoading ? (
              <div className="flex justify-center py-8">
                <LoadingSpinner />
              </div>
            ) : transcripts.length === 0 ? (
              <div className="text-center py-12">
                <Mic className="w-12 h-12 text-gray-400 mx-auto mb-4" />
                <h3 className="text-lg font-medium text-gray-900 mb-2">No transcripts available</h3>
                <p className="text-gray-500">
                  Transcripts will appear here once the video call recording is processed.
                </p>
              </div>
            ) : (
              <div className="space-y-4 max-h-96 overflow-y-auto">
                {transcripts.map((transcript: Transcript, index: number) => (
                  <div
                    key={transcript.id || index}
                    className={`
                      p-4 rounded-lg border-l-4
                      ${transcript.is_host 
                        ? 'bg-blue-50 border-blue-400' 
                        : 'bg-gray-50 border-gray-400'
                      }
                    `}
                  >
                    <div className="flex items-start justify-between mb-2">
                      <div className="flex items-center space-x-2">
                        <span className="font-medium text-gray-900">
                          {transcript.speaker_name}
                        </span>
                        {transcript.is_host && (
                          <span className="badge badge-primary text-xs">Host</span>
                        )}
                      </div>
                      <div className="flex items-center space-x-2 text-xs text-gray-500">
                        <Clock className="w-3 h-3" />
                        <span>
                          {format(new Date(transcript.start_time_ms), 'HH:mm:ss')} - {format(new Date(transcript.end_time_ms), 'HH:mm:ss')}
                        </span>
                        <span>({formatDuration(transcript.start_time_ms, transcript.end_time_ms)})</span>
                      </div>
                    </div>
                    <p className="text-gray-700 leading-relaxed">{transcript.content}</p>
                    {transcript.confidence_score && (
                      <div className="mt-2 text-xs text-gray-500">
                        Confidence: {Math.round(transcript.confidence_score * 100)}%
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {activeTab === 'insights' && (
          <div>
            {/* Insights Header */}
            <div className="flex items-center justify-between mb-6">
              <h3 className="text-lg font-semibold text-gray-900">AI Analysis & Insights</h3>
            </div>

            {/* Insights Content */}
            {insightsLoading ? (
              <div className="flex justify-center py-8">
                <LoadingSpinner />
              </div>
            ) : insights.length === 0 ? (
              <div className="text-center py-12">
                <Brain className="w-12 h-12 text-gray-400 mx-auto mb-4" />
                <h3 className="text-lg font-medium text-gray-900 mb-2">No insights available</h3>
                <p className="text-gray-500">
                  AI insights will be generated automatically after the video call is completed.
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {insights.map((insight: Insight, index: number) => (
                  <div key={insight.id || index} className="p-4 bg-gradient-to-r from-purple-50 to-blue-50 rounded-lg border border-purple-200">
                    <div className="flex items-start justify-between mb-2">
                      <div className="flex items-center space-x-2">
                        <Brain className="w-5 h-5 text-purple-600" />
                        <div>
                          <span className="font-medium text-gray-900">
                            {insight.title}
                          </span>
                          <span className="text-sm text-gray-500 ml-2 capitalize">
                            {insight.type?.replace('_', ' ') || 'Analysis'}
                          </span>
                        </div>
                      </div>
                      {insight.confidence && (
                        <span className="text-xs bg-purple-100 text-purple-700 px-2 py-1 rounded">
                          {Math.round(insight.confidence * 100)}% confidence
                        </span>
                      )}
                    </div>
                    <p className="text-gray-700 leading-relaxed mb-2">{insight.description}</p>
                    {insight.suggestions && insight.suggestions.length > 0 && (
                      <div className="mt-3">
                        <h5 className="text-sm font-semibold text-purple-700 mb-1">Suggestions:</h5>
                        <ul className="space-y-1">
                          {insight.suggestions.map((suggestion, idx) => (
                            <li key={idx} className="text-sm text-gray-600 pl-2 border-l-2 border-purple-300">
                              {suggestion}
                            </li>
                          ))}
                        </ul>
                      </div>
                    )}
                    {insight.timestamp && (
                      <div className="text-xs text-gray-500 mt-2">
                        Generated: {format(new Date(insight.timestamp), 'MMM d, yyyy h:mm a')}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
};

export default SessionDetails;
