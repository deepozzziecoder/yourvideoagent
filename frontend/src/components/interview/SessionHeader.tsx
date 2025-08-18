import React from 'react';
import { Clock, ExternalLink } from 'lucide-react';
import type { InterviewSession } from '../../stores/interviewStore';

interface SessionHeaderProps {
  session: InterviewSession;
}

const SessionHeader: React.FC<SessionHeaderProps> = ({ session }) => {
  const getStatusBadgeClass = (status: string) => {
    switch (status) {
      case 'completed': return 'bg-green-100 text-green-800';
      case 'in_progress': return 'bg-yellow-100 text-yellow-800';
      case 'scheduled': return 'bg-blue-100 text-blue-800';
      case 'cancelled': return 'bg-red-100 text-red-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 mb-4">
      <div className="p-4 border-b border-gray-200 bg-gray-50">
        <div className="flex items-center justify-between flex-wrap gap-3">
          <div className="flex items-center gap-3">
            <span className={`inline-flex items-center px-2 py-1 rounded-full text-xs font-medium ${getStatusBadgeClass(session.status)}`}>
              {session.status.replace('_', ' ').toUpperCase()}
            </span>
            <h1 className="text-lg font-semibold text-gray-900 m-0">
              {session.candidate_name ? `${session.candidate_name} - Interview Session` : 'Interview Session'}
            </h1>
          </div>
          
          <div className="flex items-center gap-4 text-sm">
            <div className="flex items-center gap-2">
              <div className="w-3 h-3 bg-green-500 rounded-full animate-pulse"></div>
              <span className="font-medium">Live</span>
            </div>
            
            <div className="flex items-center gap-2">
              <Clock className="w-4 h-4 text-gray-500" />
              <span className="font-medium text-gray-700">45:32</span>
            </div>
            
            <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800">
              recording
            </span>
          </div>
        </div>

        {/* Participant Info */}
        <div className="mt-3 pt-3 border-t border-gray-200">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
            <div>
              <span className="text-gray-500">Participant:</span>
              <span className="font-medium ml-1">{session.candidate_name}</span>
            </div>
            <div>
              <span className="text-gray-500">Email:</span>
              <span className="font-medium ml-1">{session.candidate_email}</span>
            </div>
            <div>
              <span className="text-gray-500">Position:</span>
              <span className="font-medium ml-1">{session.position}</span>
            </div>
          </div>
        </div>
      </div>

      {/* Meeting URL */}
      {session.meeting_url && (
        <div className="p-4">
          <div className="bg-gray-50 rounded-lg p-3">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-900">Meeting URL</p>
                <p className="text-sm text-gray-500 truncate max-w-md">
                  {session.meeting_url}
                </p>
              </div>
              <a
                href={session.meeting_url}
                target="_blank"
                rel="noopener noreferrer"
                className="bg-gray-600 hover:bg-gray-700 text-white font-medium py-2 px-3 rounded-lg text-sm flex items-center space-x-1 transition-colors"
              >
                <ExternalLink className="w-4 h-4" />
                <span>Join</span>
              </a>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default SessionHeader;
