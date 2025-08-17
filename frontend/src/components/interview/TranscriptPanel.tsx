import React, { useEffect, useRef } from 'react';
import { format } from 'date-fns';
import { Download, Copy, Volume2 } from 'lucide-react';
import { useInterviewStore } from '../../stores/interviewStore';
import type { TranscriptData } from '../../services/websocket';

interface TranscriptItemProps {
  transcript: TranscriptData;
  isLatest: boolean;
}

const TranscriptItem: React.FC<TranscriptItemProps> = ({ transcript, isLatest }) => {
  const confidenceColor = transcript.confidence >= 0.9 
    ? 'text-green-600' 
    : transcript.confidence >= 0.7 
    ? 'text-yellow-600' 
    : 'text-red-600';

  // Get the text content, handling both field names
  const textContent = transcript.text || transcript.content || '';

  return (
    <div className={`transcript-bubble ${isLatest && !transcript.is_final ? 'typing-indicator' : ''}`}>
      <div className="flex items-start justify-between">
        <div className="flex-1">
          <div className="flex items-center space-x-2 mb-2">
            <span className="text-sm font-medium text-gray-900">
              {transcript.speaker}
            </span>
            <span className={`text-xs ${confidenceColor}`}>
              {Math.round(transcript.confidence * 100)}%
            </span>
            <span className="text-xs text-gray-500">
              {format(new Date(transcript.timestamp), 'HH:mm:ss')}
            </span>
            {!transcript.is_final && (
              <span className="text-xs text-blue-600 font-medium">Live</span>
            )}
            {transcript.transcript_id && (
              <span className="text-xs text-gray-400">
                #{transcript.sequence_number || 'N/A'}
              </span>
            )}
          </div>
          <p className="text-gray-800">{textContent}</p>
          {!transcript.is_final && isLatest && (
            <div className="flex space-x-1 mt-2">
              <div className="w-2 h-2 bg-primary-600 rounded-full animate-pulse"></div>
              <div className="w-2 h-2 bg-primary-600 rounded-full animate-pulse" style={{animationDelay: '0.2s'}}></div>
              <div className="w-2 h-2 bg-primary-600 rounded-full animate-pulse" style={{animationDelay: '0.4s'}}></div>
            </div>
          )}
        </div>
        {transcript.is_final && (
          <button className="ml-2 p-1 text-gray-400 hover:text-gray-600">
            <Volume2 className="w-4 h-4" />
          </button>
        )}
      </div>
    </div>
  );
};

const TranscriptPanel: React.FC = () => {
  const { transcripts, isRecording, activeTab } = useInterviewStore();
  const scrollRef = useRef<HTMLDivElement>(null);

  // Filter transcripts based on active tab
  const filteredTranscripts = activeTab === 'final' 
    ? transcripts.filter(t => t.is_final)
    : transcripts;

  // Auto-scroll to latest transcript
  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [filteredTranscripts]);

  const downloadTranscript = () => {
    const finalTranscripts = transcripts.filter(t => t.is_final);
    const content = finalTranscripts
      .map(t => `[${format(new Date(t.timestamp), 'HH:mm:ss')}] ${t.speaker}: ${t.text || t.content || ''}`)
      .join('\n');
    
    const blob = new Blob([content], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `interview-transcript-${Date.now()}.txt`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const copyTranscript = () => {
    const finalTranscripts = transcripts.filter(t => t.is_final);
    const content = finalTranscripts
      .map(t => `[${format(new Date(t.timestamp), 'HH:mm:ss')}] ${t.speaker}: ${t.text || t.content || ''}`)
      .join('\n');
    
    navigator.clipboard.writeText(content);
    // TODO: Show toast notification
  };

  return (
    <div className="card h-[600px] flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-2">
          <h3 className="text-lg font-semibold text-gray-900">Transcript</h3>
          {isRecording && (
            <div className="flex items-center space-x-1">
              <div className="w-2 h-2 bg-red-500 rounded-full animate-pulse"></div>
              <span className="text-sm text-red-600">Recording</span>
            </div>
          )}
        </div>
        <div className="flex space-x-2">
          <button
            onClick={copyTranscript}
            className="p-2 text-gray-400 hover:text-gray-600"
            title="Copy transcript"
          >
            <Copy className="w-4 h-4" />
          </button>
          <button
            onClick={downloadTranscript}
            className="p-2 text-gray-400 hover:text-gray-600"
            title="Download transcript"
          >
            <Download className="w-4 h-4" />
          </button>
        </div>
      </div>

      {/* Transcript Content */}
      <div 
        ref={scrollRef}
        className="flex-1 overflow-y-auto space-y-3 p-2 scrollbar-thin"
      >
        {filteredTranscripts.length === 0 ? (
          <div className="flex items-center justify-center h-full text-gray-500">
            <div className="text-center">
              <p className="text-lg font-medium">No transcript available</p>
              <p className="text-sm">
                {isRecording ? 'Waiting for speech...' : 'Start recording to see transcript'}
              </p>
            </div>
          </div>
        ) : (
          filteredTranscripts.map((transcript, index) => (
            <TranscriptItem
              key={transcript.id}
              transcript={transcript}
              isLatest={index === filteredTranscripts.length - 1}
            />
          ))
        )}
      </div>
    </div>
  );
};

export default TranscriptPanel;
