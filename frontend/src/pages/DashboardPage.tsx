import React, { useMemo } from 'react';
import { Calendar, Users, Clock, Mic, CheckCircle, Bot } from 'lucide-react';
import { Link, useNavigate } from 'react-router-dom';
import { useInterviewSessions } from '../hooks/useInterview';
import { useBotConfigurations } from '../hooks/useBots';
import { format, startOfWeek, endOfWeek, isWithinInterval, isToday } from 'date-fns';
import LoadingSpinner from '../components/common/LoadingSpinner';
import ErrorMessage from '../components/common/ErrorMessage';
import type { InterviewSession } from '../stores/interviewStore';

const DashboardPage: React.FC = () => {
  const navigate = useNavigate();
  const { data: sessionsData, isLoading, error } = useInterviewSessions();
  const { data: botsData, isLoading: botsLoading } = useBotConfigurations();

  // Extract sessions from the response (handle both array and object formats)
  const sessions = useMemo(() => {
    if (!sessionsData) return [];
    
    // Handle both response formats: direct array or object with sessions property
    if (Array.isArray(sessionsData)) {
      return sessionsData as InterviewSession[];
    } else if ((sessionsData as any)?.sessions) {
      return (sessionsData as any).sessions as InterviewSession[];
    }
    
    return [];
  }, [sessionsData]);

  // Calculate actual stats from the data
  const stats = useMemo(() => {
    // Extract bot configurations from the response
    const botConfigurations = botsData ? (Array.isArray(botsData) ? botsData : (botsData as any).configurations || []) : [];
    const totalBots = botConfigurations.length;
    
    if (!sessions.length) {
      return [
        { name: 'AI Assistants', value: totalBots, icon: Bot, color: 'text-purple-600' },
        { name: 'Video Calls', value: 0, icon: Users, color: 'text-blue-600' },
        { name: 'This Week', value: 0, icon: Calendar, color: 'text-green-600' },
        { name: 'Completed', value: 0, icon: CheckCircle, color: 'text-emerald-600' },
      ];
    }

    const sessionList = sessions;
    const totalSessions = sessionList.length;

    // Calculate sessions this week
    const now = new Date();
    const weekStart = startOfWeek(now, { weekStartsOn: 0 }); // Sunday
    const weekEnd = endOfWeek(now, { weekStartsOn: 0 }); // Saturday
    
    const thisWeekSessions = sessionList.filter((session: InterviewSession) => {
      const sessionDate = new Date(session.scheduled_at);
      return isWithinInterval(sessionDate, { start: weekStart, end: weekEnd });
    }).length;

    // Calculate completed sessions
    const completedSessions = sessionList.filter((session: InterviewSession) => 
      session.status === 'completed'
    ).length;

    return [
      { name: 'AI Assistants', value: totalBots, icon: Bot, color: 'text-purple-600' },
      { name: 'Video Calls', value: totalSessions, icon: Users, color: 'text-blue-600' },
      { name: 'This Week', value: thisWeekSessions, icon: Calendar, color: 'text-green-600' },
      { name: 'Completed', value: completedSessions, icon: CheckCircle, color: 'text-emerald-600' },
    ];
  }, [sessions, botsData]);

  if (isLoading || botsLoading) {
    return (
      <div className="flex justify-center items-center h-64">
        <LoadingSpinner size="lg" />
      </div>
    );
  }

  if (error) {
    return (
      <ErrorMessage
        title="Failed to load dashboard"
        message="There was an error loading your session data. Please try again."
        action={
          <button 
            onClick={() => window.location.reload()} 
            className="btn-primary"
          >
            Retry
          </button>
        }
      />
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-start">
        <div>
          <h2 className="text-3xl font-bold text-gray-900">Video Call Dashboard</h2>
          <p className="mt-2 text-gray-600">Manage your AI-powered video call recordings and insights</p>
        </div>
        <div className="bg-blue-50 border border-blue-200 rounded-lg p-4 max-w-md">
          <h3 className="text-sm font-medium text-blue-900 mb-2">🎥 Getting Started</h3>
          <p className="text-sm text-blue-700 mb-3">
            Start recording and analyzing your video calls with AI. Your bot will automatically join meetings, 
            transcribe conversations, and provide real-time insights during calls.
          </p>
          <Link 
            to="/dashboard/bots" 
            className="inline-flex items-center text-sm font-medium text-blue-600 hover:text-blue-800"
          >
            Configure Your AI Assistant →
          </Link>
        </div>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {stats.map((stat) => {
          const Icon = stat.icon;
          return (
            <div key={stat.name} className="card">
              <div className="flex items-center">
                <div className="p-2 bg-gray-100 rounded-lg">
                  <Icon className={`h-6 w-6 ${stat.color}`} />
                </div>
                <div className="ml-4">
                  <p className="text-sm font-medium text-gray-500">{stat.name}</p>
                  <p className="text-2xl font-bold text-gray-900">{stat.value}</p>
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Today's Sessions */}
      {sessions.length > 0 && (() => {
        const todaySessions = sessions.filter((session: InterviewSession) => {
          const sessionDate = new Date(session.scheduled_at);
          return isToday(sessionDate);
        });

        if (todaySessions.length > 0) {
          return (
            <div className="card">
              <div className="flex items-center mb-4">
                <Calendar className="h-5 w-5 text-blue-600 mr-2" />
                <h3 className="text-lg font-semibold text-gray-900">Today's Video Calls</h3>
                <span className="ml-2 bg-blue-100 text-blue-800 text-xs font-medium px-2 py-1 rounded-full">
                  {todaySessions.length}
                </span>
              </div>
              <div className="space-y-3">
                {todaySessions.map((session: InterviewSession) => (
                  <div key={session.id} className="flex items-center justify-between p-3 bg-blue-50 rounded-lg">
                    <div className="flex items-center">
                      <div className="w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center mr-3">
                        <Mic className="w-5 h-5 text-blue-600" />
                      </div>
                      <div>
                        <p className="text-sm font-medium text-gray-900">{session.candidate_name || 'Video Call'}</p>
                        <p className="text-xs text-gray-500">{session.position || 'AI-Assisted Recording'}</p>
                      </div>
                    </div>
                    <div className="text-right">
                      <p className="text-sm font-medium text-gray-900">
                        {format(new Date(session.scheduled_at), 'h:mm a')}
                      </p>
                      <Link
                        to={`/interview/${session.id}`}
                        className="text-xs text-blue-600 hover:text-blue-800"
                      >
                        Join →
                      </Link>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          );
        }
        return null;
      })()}

      {/* Recent Sessions */}
      <div className="card">
        <div className="flex justify-between items-center mb-6">
          <h3 className="text-lg font-semibold text-gray-900">Recent Video Calls</h3>
          <Link to="/dashboard/reports" className="text-primary-600 hover:text-primary-700 font-medium">
            View all
          </Link>
        </div>

        {!sessions.length ? (
          <div className="text-center py-12">
            <Mic className="mx-auto h-12 w-12 text-gray-400" />
            <h3 className="mt-4 text-lg font-medium text-gray-900">No video calls yet</h3>
            <p className="mt-2 text-sm text-gray-500 max-w-md mx-auto">
              Configure your AI assistant to join existing meetings. Your bot will automatically join video calls, 
              transcribe conversations, and provide real-time insights during interviews.
            </p>
            <div className="mt-6 space-y-2">
              <Link to="/dashboard/bots" className="inline-flex items-center justify-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-indigo-600 hover:bg-purple-700 transition-colors">
                <Bot className="w-4 h-4 mr-2" />
                Configure Bot
              </Link>
              <div className="text-xs text-gray-500">
                Need help? <Link to="/dashboard/bots" className="text-blue-600 hover:text-blue-800">Set up your AI assistant first</Link>
              </div>
            </div>
          </div>
        ) : (
          <div className="overflow-hidden">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Participant
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Call Type
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Status
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Date & Time
                  </th>
                  <th className="relative px-6 py-3">
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {sessions.slice(0, 5).map((session: InterviewSession) => (
                  <tr 
                    key={session.id} 
                    className="hover:bg-gray-50 cursor-pointer"
                    onClick={() => navigate(`/dashboard/session/${session.id}`)}
                  >
                    <td className="px-6 py-4 whitespace-nowrap">
                      <div>
                        <div className="text-sm font-medium text-gray-900">
                          {session.candidate_name || 'Anonymous User'}
                        </div>
                        <div className="text-sm text-gray-500">
                          {session.candidate_email || 'No email provided'}
                        </div>
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {session.position || 'Video Call Recording'}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <span className={`
                        badge
                        ${session.status === 'completed' ? 'badge-success' : ''}
                        ${session.status === 'in_progress' ? 'badge-warning' : ''}
                        ${session.status === 'scheduled' ? 'bg-blue-100 text-blue-800' : ''}
                      `}>
                        {session.status.replace('_', ' ')}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      <div className="flex items-center">
                        <Clock className="w-4 h-4 mr-1" />
                        {format(new Date(session.scheduled_at), 'MMM d, yyyy h:mm a')}
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <Link
                        to={`/dashboard/session/${session.id}`}
                        className="text-primary-600 hover:text-primary-900"
                        onClick={(e) => e.stopPropagation()}
                      >
                        View Details
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
};

export default DashboardPage;
