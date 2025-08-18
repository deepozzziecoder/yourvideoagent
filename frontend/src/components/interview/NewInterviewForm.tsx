import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Calendar, User, Briefcase, Link as LinkIcon, Save } from 'lucide-react';
import { useCreateInterviewSession } from '../../hooks/useInterview';
import LoadingSpinner from '../common/LoadingSpinner';

const NewInterviewForm: React.FC = () => {
  const navigate = useNavigate();
  const { mutate: createInterview, isPending, error } = useCreateInterviewSession();

  const [formData, setFormData] = useState({
    candidate_name: '',
    candidate_email: '',
    position: '',
    meeting_url: '',
    scheduled_at: '',
  });

  const [formErrors, setFormErrors] = useState<Record<string, string>>({});

  const validateForm = () => {
    const errors: Record<string, string> = {};

    if (!formData.candidate_name.trim()) {
      errors.candidate_name = 'Candidate name is required';
    }

    if (!formData.candidate_email.trim()) {
      errors.candidate_email = 'Candidate email is required';
    } else if (!/\S+@\S+\.\S+/.test(formData.candidate_email)) {
      errors.candidate_email = 'Please enter a valid email address';
    }

    if (!formData.position.trim()) {
      errors.position = 'Position is required';
    }

    if (!formData.meeting_url.trim()) {
      errors.meeting_url = 'Meeting URL is required';
    } else if (!isValidUrl(formData.meeting_url)) {
      errors.meeting_url = 'Please enter a valid URL';
    }

    if (!formData.scheduled_at) {
      errors.scheduled_at = 'Scheduled date and time is required';
    } else {
      const scheduledDate = new Date(formData.scheduled_at);
      if (scheduledDate <= new Date()) {
        errors.scheduled_at = 'Scheduled time must be in the future';
      }
    }

    setFormErrors(errors);
    return Object.keys(errors).length === 0;
  };

  const isValidUrl = (string: string) => {
    try {
      new URL(string);
      return true;
    } catch (_) {
      return false;
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    createInterview(formData, {
      onSuccess: (data: any) => {
        navigate(`/interview/${data.id}`);
      },
      onError: (err) => {
        console.error('Failed to create interview:', err);
      }
    });
  };

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear error when user starts typing
    if (formErrors[name]) {
      setFormErrors(prev => ({ ...prev, [name]: '' }));
    }
  };

  // Set default datetime to 1 hour from now
  React.useEffect(() => {
    const now = new Date();
    now.setHours(now.getHours() + 1);
    const defaultDateTime = now.toISOString().slice(0, 16);
    setFormData(prev => ({ ...prev, scheduled_at: defaultDateTime }));
  }, []);

  return (
    <div className="w-full max-w-2xl mx-auto px-2 md:px-4">
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
        <div className="bg-gray-50 px-3 py-3 md:px-6 md:py-4 border-b border-gray-200">
          <h2 className="text-xl md:text-2xl font-bold text-gray-900 mb-1">Schedule New Interview</h2>
          <p className="text-sm md:text-base text-gray-600">Create a new interview session and configure the meeting details.</p>
        </div>

        <div className="p-3 md:p-6">
          <form onSubmit={handleSubmit} className="space-y-4 md:space-y-6">
          {/* Candidate Information */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3 md:gap-6">
            <div>
              <label htmlFor="candidate_name" className="block text-sm font-medium text-gray-700 mb-2">
                <User className="w-4 h-4 inline mr-1" />
                Candidate Name
              </label>
              <input
                type="text"
                id="candidate_name"
                name="candidate_name"
                value={formData.candidate_name}
                onChange={handleInputChange}
                className={`w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 transition-colors ${formErrors.candidate_name ? 'border-red-500' : 'border-gray-300'}`}
                placeholder="John Doe"
              />
              {formErrors.candidate_name && (
                <p className="mt-1 text-sm text-red-600">{formErrors.candidate_name}</p>
              )}
            </div>

            <div>
              <label htmlFor="candidate_email" className="block text-sm font-medium text-gray-700 mb-2">
                <User className="w-4 h-4 inline mr-1" />
                Candidate Email
              </label>
              <input
                type="email"
                id="candidate_email"
                name="candidate_email"
                value={formData.candidate_email}
                onChange={handleInputChange}
                className={`w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 transition-colors ${formErrors.candidate_email ? 'border-red-500' : 'border-gray-300'}`}
                placeholder="john.doe@example.com"
              />
              {formErrors.candidate_email && (
                <p className="mt-1 text-sm text-red-600">{formErrors.candidate_email}</p>
              )}
            </div>
          </div>

          {/* Position */}
          <div>
            <label htmlFor="position" className="block text-sm font-medium text-gray-700 mb-2">
              <Briefcase className="w-4 h-4 inline mr-1" />
              Position
            </label>
            <input
              type="text"
              id="position"
              name="position"
              value={formData.position}
              onChange={handleInputChange}
              className={`w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 transition-colors ${formErrors.position ? 'border-red-500' : 'border-gray-300'}`}
              placeholder="Senior Software Engineer"
            />
            {formErrors.position && (
              <p className="mt-1 text-sm text-red-600">{formErrors.position}</p>
            )}
          </div>

          {/* Meeting URL */}
          <div>
            <label htmlFor="meeting_url" className="block text-sm font-medium text-gray-700 mb-2">
              <LinkIcon className="w-4 h-4 inline mr-1" />
              Meeting URL
            </label>
            <input
              type="url"
              id="meeting_url"
              name="meeting_url"
              value={formData.meeting_url}
              onChange={handleInputChange}
              className={`w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 transition-colors ${formErrors.meeting_url ? 'border-red-500' : 'border-gray-300'}`}
              placeholder="https://zoom.us/j/123456789 or https://meet.google.com/abc-def-ghi"
            />
            {formErrors.meeting_url && (
              <p className="mt-1 text-sm text-red-600">{formErrors.meeting_url}</p>
            )}
            <p className="mt-1 text-sm text-gray-500">
              Supports Zoom, Google Meet, Microsoft Teams, and other video conferencing platforms
            </p>
          </div>

          {/* Scheduled Date/Time */}
          <div>
            <label htmlFor="scheduled_at" className="block text-sm font-medium text-gray-700 mb-2">
              <Calendar className="w-4 h-4 inline mr-1" />
              Scheduled Date & Time
            </label>
            <input
              type="datetime-local"
              id="scheduled_at"
              name="scheduled_at"
              value={formData.scheduled_at}
              onChange={handleInputChange}
              className={`w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 transition-colors ${formErrors.scheduled_at ? 'border-red-500' : 'border-gray-300'}`}
            />
            {formErrors.scheduled_at && (
              <p className="mt-1 text-sm text-red-600">{formErrors.scheduled_at}</p>
            )}
          </div>

          {/* Error Display */}
          {error && (
            <div className="bg-red-50 border border-red-200 rounded-lg p-4">
              <p className="text-sm text-red-600">
                Failed to create interview session. Please try again.
              </p>
            </div>
          )}

          {/* Submit Button */}
          <div className="flex justify-end space-x-3 md:space-x-4">
            <button
              type="button"
              onClick={() => navigate('/')}
              className="inline-flex align-items-center justify-center px-3 py-2 md:px-4 border border-transparent rounded-lg text-sm font-medium text-white bg-gray-600 hover:bg-gray-700 transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={isPending}
              className="inline-flex items-center justify-center px-3 py-2 md:px-4 border border-transparent rounded-lg text-sm font-medium text-white bg-indigo-600 hover:bg-purple-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed space-x-2"
            >
              {isPending ? (
                <>
                  <LoadingSpinner size="sm" />
                  <span>Creating...</span>
                </>
              ) : (
                <>
                  <Save className="w-4 h-4" />
                  <span>Create Interview</span>
                </>
              )}
            </button>
          </div>
          </form>
        </div>
      </div>
    </div>
  );
};

export default NewInterviewForm;
