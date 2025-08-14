import React from 'react';
import { Plus, Calendar, Users, TrendingUp, Clock, Mic } from 'lucide-react';
import { Link } from 'react-router-dom';
import { useInterviewSessions } from '../hooks/useInterview';
import { format } from 'date-fns';
import LoadingSpinner from '../components/common/LoadingSpinner';
import ErrorMessage from '../components/common/ErrorMessage';

const DashboardPage: React.FC = () => {
  const { data: sessions, isLoading, error } = useInterviewSessions();

  const stats = [
    { name: 'Total Interviews', value: (sessions as any)?.sessions?.length || 0, icon: Users, color: 'text-blue-600' },
    { name: 'This Week', value: '3', icon: Calendar, color: 'text-green-600' },
    { name: 'Success Rate', value: '87%', icon: TrendingUp, color: 'text-purple-600' },
  ];

  if (isLoading) {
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
        message="There was an error loading your interview data. Please try again."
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
      <div className="flex justify-between items-center">
        <h2 className="text-3xl font-bold text-gray-900">Dashboard</h2>
        <Link to="/interview/new" className="btn-primary flex items-center">
          <Plus className="w-4 h-4 mr-2" />
          New Interview
        </Link>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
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

      {/* Recent Interviews */}
      <div className="card">
        <div className="flex justify-between items-center mb-6">
          <h3 className="text-lg font-semibold text-gray-900">Recent Interviews</h3>
          <Link to="/interviews" className="text-primary-600 hover:text-primary-700 font-medium">
            View all
          </Link>
        </div>

        {!(sessions as any)?.sessions?.length ? (
          <div className="text-center py-12">
            <Mic className="mx-auto h-12 w-12 text-gray-400" />
            <h3 className="mt-4 text-lg font-medium text-gray-900">No interviews yet</h3>
            <p className="mt-2 text-sm text-gray-500">
              Get started by creating your first interview session.
            </p>
            <Link to="/interview/new" className="btn-primary mt-4 inline-flex items-center">
              <Plus className="w-4 h-4 mr-2" />
              Create Interview
            </Link>
          </div>
        ) : (
          <div className="overflow-hidden">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Candidate
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Position
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Status
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Scheduled
                  </th>
                  <th className="relative px-6 py-3">
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {(sessions as any).sessions.slice(0, 5).map((session: any) => (
                  <tr key={session.id} className="hover:bg-gray-50">
                    <td className="px-6 py-4 whitespace-nowrap">
                      <div>
                        <div className="text-sm font-medium text-gray-900">
                          {session.candidate_name}
                        </div>
                        <div className="text-sm text-gray-500">
                          {session.candidate_email}
                        </div>
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {session.position}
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
                        {format(new Date(session.scheduled_at), 'MMM d, yyyy')}
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <Link
                        to={`/interview/${session.id}`}
                        className="text-primary-600 hover:text-primary-900"
                      >
                        View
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
