import React from 'react';
import { format } from 'date-fns';
import { Calendar, User, Briefcase, Clock, ExternalLink } from 'lucide-react';
import type { InterviewSession } from '../../stores/interviewStore';

interface SessionHeaderProps {
  session: InterviewSession;
}

const SessionHeader: React.FC<SessionHeaderProps> = ({ session }) => {
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'completed': return 'badge-success';
      case 'in_progress': return 'badge-warning';
      case 'scheduled': return 'bg-blue-100 text-blue-800';
      case 'cancelled': return 'badge-error';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  return (
    <div className="card">
      <div className="flex items-start justify-between">
        <div className="flex-1">
          <div className="flex items-center space-x-3 mb-4">
            <h1 className="text-2xl font-bold text-gray-900">
              Interview Session
            </h1>
            <span className={`badge ${getStatusColor(session.status)}`}>
              {session.status.replace('_', ' ')}
            </span>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            {/* Candidate Info */}
            <div className="flex items-center space-x-2">
              <User className="w-5 h-5 text-gray-400" />
              <div>
                <p className="text-sm font-medium text-gray-900">
                  {session.candidate_name}
                </p>
                <p className="text-sm text-gray-500">
                  {session.candidate_email}
                </p>
              </div>
            </div>

            {/* Position */}
            <div className="flex items-center space-x-2">
              <Briefcase className="w-5 h-5 text-gray-400" />
              <div>
                <p className="text-sm font-medium text-gray-900">Position</p>
                <p className="text-sm text-gray-500">{session.position}</p>
              </div>
            </div>

            {/* Scheduled Time */}
            <div className="flex items-center space-x-2">
              <Calendar className="w-5 h-5 text-gray-400" />
              <div>
                <p className="text-sm font-medium text-gray-900">Scheduled</p>
                <p className="text-sm text-gray-500">
                  {format(new Date(session.scheduled_at), 'MMM d, yyyy')}
                </p>
              </div>
            </div>

            {/* Duration */}
            <div className="flex items-center space-x-2">
              <Clock className="w-5 h-5 text-gray-400" />
              <div>
                <p className="text-sm font-medium text-gray-900">Duration</p>
                <p className="text-sm text-gray-500">
                  {session.status === 'completed' ? '45 min' : 'In progress...'}
                </p>
              </div>
            </div>
          </div>

          {/* Meeting URL */}
          {session.meeting_url && (
            <div className="mt-4 p-3 bg-gray-50 rounded-lg">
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
                  className="btn-secondary text-sm flex items-center space-x-1"
                >
                  <ExternalLink className="w-4 h-4" />
                  <span>Join</span>
                </a>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default SessionHeader;
