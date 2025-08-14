import React from 'react';
import { AlertTriangle } from 'lucide-react';

interface ErrorMessageProps {
  title: string;
  message: string;
  action?: React.ReactNode;
}

const ErrorMessage: React.FC<ErrorMessageProps> = ({ title, message, action }) => {
  return (
    <div className="card text-center py-12">
      <AlertTriangle className="mx-auto h-12 w-12 text-error-500" />
      <h3 className="mt-4 text-lg font-medium text-gray-900">{title}</h3>
      <p className="mt-2 text-sm text-gray-500">{message}</p>
      {action && (
        <div className="mt-6">
          {action}
        </div>
      )}
    </div>
  );
};

export default ErrorMessage;
