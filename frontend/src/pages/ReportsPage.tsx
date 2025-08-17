import React, { useState, useEffect } from 'react';
import { FileText, Search, Filter, Calendar, Clock, Bot, Brain, Eye } from 'lucide-react';
import { useInterviewSessions, useSessionInsights } from '../hooks/useInterview';
import { format } from 'date-fns';
import LoadingSpinner from '../components/common/LoadingSpinner';
import ErrorMessage from '../components/common/ErrorMessage';
import { InterviewReport } from '../components/reports';
import InsightsModal from '../components/modals/InsightsModal';

interface Session {
  id: string;
  interview_id: string;
  title?: string;
  description?: string;
  meeting_url: string;
  status: string;
  scheduled_at?: string;
  started_at?: string;
  ended_at?: string;
  bot_id?: string;
  bot_status?: string;
  created_at: string;
  updated_at?: string;
}

const ReportsPage: React.FC = () => {
  const { data: sessionsData, isLoading, error } = useInterviewSessions();
  const [selectedSession, setSelectedSession] = useState<Session | null>(null);
  const [insightsModalOpen, setInsightsModalOpen] = useState(false);
  const [selectedSessionForInsights, setSelectedSessionForInsights] = useState<string | null>(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');
  const [dateFilter, setDateFilter] = useState('all');
  const [currentPage, setCurrentPage] = useState(1);
  const sessionsPerPage = 10;

  // Get insights for the selected session
  const { data: insightsData } = useSessionInsights(
    selectedSessionForInsights || ''
  );

  // Extract sessions from the response
  const sessions: Session[] = Array.isArray(sessionsData) ? sessionsData : (sessionsData as any)?.sessions || [];

  // Handler for opening insights modal
  const handleViewInsights = (sessionId: string) => {
    setSelectedSessionForInsights(sessionId);
    setInsightsModalOpen(true);
  };

  // Handler for closing insights modal
  const handleCloseInsights = () => {
    setInsightsModalOpen(false);
    setSelectedSessionForInsights(null);
  };

  // Filter sessions based on search and filters
  const filteredSessions = sessions.filter((session) => {
    const matchesSearch = 
      session.title?.toLowerCase().includes(searchTerm.toLowerCase()) ||
      session.description?.toLowerCase().includes(searchTerm.toLowerCase()) ||
      session.interview_id.toLowerCase().includes(searchTerm.toLowerCase());

    const matchesStatus = statusFilter === 'all' || session.status === statusFilter;

    const matchesDate = (() => {
      if (dateFilter === 'all') return true;
      
      // Use the actual session date (started_at, scheduled_at, or created_at as fallback)
      const sessionDateString = session.started_at || session.scheduled_at || session.created_at;
      const sessionDate = new Date(sessionDateString);
      const now = new Date();
      
      // Reset time to compare only dates
      const sessionDateOnly = new Date(sessionDate.getFullYear(), sessionDate.getMonth(), sessionDate.getDate());
      const nowDateOnly = new Date(now.getFullYear(), now.getMonth(), now.getDate());
      
      const daysDiff = Math.floor((nowDateOnly.getTime() - sessionDateOnly.getTime()) / (1000 * 60 * 60 * 24));

      switch (dateFilter) {
        case 'today':
          return daysDiff === 0;
        case 'week':
          return daysDiff >= 0 && daysDiff <= 7;
        case 'month':
          return daysDiff >= 0 && daysDiff <= 30;
        default:
          return true;
      }
    })();

    return matchesSearch && matchesStatus && matchesDate;
  });

  // Pagination logic
  const totalPages = Math.ceil(filteredSessions.length / sessionsPerPage);
  const startIndex = (currentPage - 1) * sessionsPerPage;
  const endIndex = startIndex + sessionsPerPage;
  const paginatedSessions = filteredSessions.slice(startIndex, endIndex);

  // Reset to page 1 when filters change
  useEffect(() => {
    setCurrentPage(1);
  }, [searchTerm, statusFilter, dateFilter]);

  const getStatusColor = (status: string) => {
    switch (status?.toLowerCase()) {
      case 'completed':
        return 'bg-green-100 text-green-800';
      case 'active':
      case 'recording':
        return 'bg-blue-100 text-blue-800';
      case 'scheduled':
        return 'bg-yellow-100 text-yellow-800';
      case 'cancelled':
        return 'bg-red-100 text-red-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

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
        title="Failed to load reports"
        message="There was an error loading your session reports. Please try again."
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

  // If a session is selected, show the detailed report
  if (selectedSession) {
    return (
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-4">
            <button
              onClick={() => setSelectedSession(null)}
              className="text-gray-600 hover:text-gray-900 font-medium"
            >
              ← Back to Reports
            </button>
            <h2 className="text-2xl font-bold text-gray-900">
              Video Call Report
            </h2>
          </div>
        </div>
        
        <InterviewReport session={selectedSession} />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-center">
        <h2 className="text-3xl font-bold text-gray-900">Video Call Reports</h2>
        <div className="text-sm text-gray-500">
          Showing {Math.min(startIndex + 1, filteredSessions.length)}-{Math.min(endIndex, filteredSessions.length)} of {filteredSessions.length} calls
          {sessions.length !== filteredSessions.length && ` (${sessions.length} total)`}
        </div>
      </div>

      {/* Filters */}
      <div className="card">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          {/* Search */}
          <div className="relative">
            <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 h-4 w-4" />
            <input
              type="text"
              placeholder="Search video calls..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="pl-10 pr-4 py-2 w-full border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
            />
          </div>

          {/* Status Filter */}
          <div className="relative">
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 appearance-none bg-white"
            >
              <option value="all">All Statuses</option>
              <option value="completed">Completed</option>
              <option value="active">Active</option>
              <option value="scheduled">Scheduled</option>
              <option value="cancelled">Cancelled</option>
            </select>
            <Filter className="absolute right-3 top-1/2 transform -translate-y-1/2 text-gray-400 h-4 w-4 pointer-events-none" />
          </div>

          {/* Date Filter */}
          <div className="relative">
            <select
              value={dateFilter}
              onChange={(e) => setDateFilter(e.target.value)}
              className="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 appearance-none bg-white"
            >
              <option value="all">All Time</option>
              <option value="today">Today</option>
              <option value="week">This Week</option>
              <option value="month">This Month</option>
            </select>
            <Calendar className="absolute right-3 top-1/2 transform -translate-y-1/2 text-gray-400 h-4 w-4 pointer-events-none" />
          </div>

          {/* Clear Filters */}
          <button
            onClick={() => {
              setSearchTerm('');
              setStatusFilter('all');
              setDateFilter('all');
              setCurrentPage(1);
            }}
            className="btn-secondary"
          >
            Clear Filters
          </button>
        </div>
      </div>

      {/* Reports List */}
      <div className="card">
        {filteredSessions.length === 0 ? (
          <div className="text-center py-12">
            <FileText className="mx-auto h-12 w-12 text-gray-400" />
            <h3 className="mt-4 text-lg font-medium text-gray-900">
              {sessions.length === 0 ? 'No video calls yet' : 'No matching calls'}
            </h3>
            <p className="mt-2 text-sm text-gray-500">
              {sessions.length === 0 
                ? 'Complete some video call recordings to generate reports.'
                : 'Try adjusting your filters to see more results.'
              }
            </p>
          </div>
        ) : (
          <div className="space-y-4">
            <div className="overflow-x-auto">
              <table className="min-w-full divide-y divide-gray-200">
                <thead className="bg-gray-50">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider min-w-0 w-2/5">
                      Call Details
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider w-24">
                      Status
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider w-32">
                      Date
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider w-20">
                      Duration
                    </th>
                    <th className="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider w-40">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody className="bg-white divide-y divide-gray-200">
                  {paginatedSessions.map((session) => {
                  const startTime = session.started_at || session.scheduled_at;
                  const endTime = session.ended_at;
                  const duration = startTime && endTime 
                    ? Math.round((new Date(endTime).getTime() - new Date(startTime).getTime()) / (1000 * 60))
                    : null;

                  return (
                    <tr key={session.id} className="hover:bg-gray-50">
                      <td className="px-6 py-4">
                        <div className="flex items-start space-x-3">
                          <div className="flex-shrink-0">
                            <div className="h-10 w-10 rounded-lg bg-primary-100 flex items-center justify-center">
                              <FileText className="h-5 w-5 text-primary-600" />
                            </div>
                          </div>
                          <div className="min-w-0 flex-1">
                            <div className="text-sm font-medium text-gray-900 truncate">
                              {session.title || `Call ${session.interview_id}`}
                            </div>
                            <div className="text-sm text-gray-500 truncate">
                              {session.description || 'No description available'}
                            </div>
                            <div className="text-xs text-gray-400 flex items-center mt-1">
                              <Bot className="h-3 w-3 mr-1" />
                              ID: {session.interview_id}
                            </div>
                          </div>
                        </div>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap">
                        <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${getStatusColor(session.status)}`}>
                          {session.status?.replace('_', ' ') || 'Unknown'}
                        </span>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                        <div className="flex items-center">
                          <Calendar className="w-4 h-4 mr-1 text-gray-400" />
                          {startTime ? format(new Date(startTime), 'MMM d, yyyy HH:mm') : 'Not scheduled'}
                        </div>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                        <div className="flex items-center">
                          <Clock className="w-4 h-4 mr-1 text-gray-400" />
                          {duration ? `${duration} min` : 'N/A'}
                        </div>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                        <div className="flex items-center justify-end space-x-2">
                          {/* AI Insights Button */}
                          <button
                            onClick={() => handleViewInsights(session.id)}
                            className="bg-purple-600 hover:bg-purple-700 text-white px-3 py-1 rounded text-sm font-medium border border-purple-700 flex items-center"
                            title="View AI Insights"
                          >
                            <Brain className="w-3 h-3 mr-1" />
                            Insights
                          </button>

                          {/* Main Action Button */}
                          {session.status === 'completed' ? (
                            <button
                              onClick={() => setSelectedSession(session)}
                              className="bg-green-600 hover:bg-green-700 text-white px-3 py-1 rounded text-sm font-medium border border-green-700"
                            >
                              View Report
                            </button>
                          ) : session.status === 'error' ? (
                            <span className="bg-red-100 text-red-800 px-3 py-1 rounded text-sm font-medium border border-red-300">
                              Error
                            </span>
                          ) : session.status === 'active' ? (
                            <span className="bg-blue-100 text-blue-800 px-3 py-1 rounded text-sm font-medium border border-blue-300">
                              In Progress
                            </span>
                          ) : session.status === 'scheduled' ? (
                            <span className="bg-yellow-100 text-yellow-800 px-3 py-1 rounded text-sm font-medium border border-yellow-300">
                              Scheduled
                            </span>
                          ) : (
                            <span className="text-gray-400 text-sm">
                              Pending
                            </span>
                          )}
                        </div>
                      </td>
                    </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>

            {/* Pagination Controls */}
            {totalPages > 1 && (
              <div className="flex items-center justify-between border-t border-gray-200 bg-white px-4 py-3 sm:px-6">
                <div className="flex flex-1 justify-between sm:hidden">
                  <button
                    onClick={() => setCurrentPage(Math.max(1, currentPage - 1))}
                    disabled={currentPage === 1}
                    className="relative inline-flex items-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:bg-gray-100 disabled:text-gray-400"
                  >
                    Previous
                  </button>
                  <button
                    onClick={() => setCurrentPage(Math.min(totalPages, currentPage + 1))}
                    disabled={currentPage === totalPages}
                    className="relative ml-3 inline-flex items-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:bg-gray-100 disabled:text-gray-400"
                  >
                    Next
                  </button>
                </div>
                <div className="hidden sm:flex sm:flex-1 sm:items-center sm:justify-between">
                  <div>
                    <p className="text-sm text-gray-700">
                      Page <span className="font-medium">{currentPage}</span> of{' '}
                      <span className="font-medium">{totalPages}</span>
                    </p>
                  </div>
                  <div>
                    <nav className="isolate inline-flex -space-x-px rounded-md shadow-sm" aria-label="Pagination">
                      <button
                        onClick={() => setCurrentPage(Math.max(1, currentPage - 1))}
                        disabled={currentPage === 1}
                        className="relative inline-flex items-center rounded-l-md px-2 py-2 text-gray-400 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus:z-20 focus:outline-offset-0 disabled:bg-gray-100"
                      >
                        Previous
                      </button>
                      {Array.from({ length: totalPages }, (_, i) => i + 1).map((page) => (
                        <button
                          key={page}
                          onClick={() => setCurrentPage(page)}
                          className={`relative inline-flex items-center px-4 py-2 text-sm font-semibold ${
                            page === currentPage
                              ? 'z-10 bg-primary-600 text-white focus:z-20 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600'
                              : 'text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus:z-20 focus:outline-offset-0'
                          }`}
                        >
                          {page}
                        </button>
                      ))}
                      <button
                        onClick={() => setCurrentPage(Math.min(totalPages, currentPage + 1))}
                        disabled={currentPage === totalPages}
                        className="relative inline-flex items-center rounded-r-md px-2 py-2 text-gray-400 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus:z-20 focus:outline-offset-0 disabled:bg-gray-100"
                      >
                        Next
                      </button>
                    </nav>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}
      </div>

      {/* Insights Modal */}
      <InsightsModal
        isOpen={insightsModalOpen}
        onClose={handleCloseInsights}
        insights={(insightsData as any)?.insights || []}
        sessionId={selectedSessionForInsights || ''}
      />
    </div>
  );
};export default ReportsPage;
