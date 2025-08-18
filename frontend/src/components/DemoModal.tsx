import React, { useEffect } from 'react';

interface DemoModalProps {
  isOpen: boolean;
  onClose: () => void;
  botType: 'interview' | 'sales' | 'support' | 'meeting';
}

const DemoModal: React.FC<DemoModalProps> = ({ isOpen, onClose, botType }) => {
  // Close modal on escape key
  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        onClose();
      }
    };

    if (isOpen) {
      document.addEventListener('keydown', handleEscape);
      document.body.style.overflow = 'hidden';
    }

    return () => {
      document.removeEventListener('keydown', handleEscape);
      document.body.style.overflow = 'unset';
    };
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  const getBotTitle = () => {
    switch (botType) {
      case 'interview':
        return 'Interview Bot Demo - Live AI Analysis';
      case 'sales':
        return 'Sales Bot Demo - Deal Intelligence';
      case 'support':
        return 'Support Bot Demo - Customer Success';
      case 'meeting':
        return 'Meeting Bot Demo - Team Collaboration';
      default:
        return 'AI Bot Demo - Live Intelligence';
    }
  };

  const getBotDescription = () => {
    switch (botType) {
      case 'interview':
        return 'Watch how our Interview Bot analyzes candidate responses, tracks skills assessment, and provides real-time coaching insights.';
      case 'sales':
        return 'See how our Sales Bot detects buying signals, identifies objections, and suggests closing opportunities in real-time.';
      case 'support':
        return 'Experience how our Support Bot categorizes issues, tracks resolution effectiveness, and monitors customer satisfaction.';
      case 'meeting':
        return 'Observe how our Meeting Bot extracts action items, tracks decision points, and analyzes participation balance.';
      default:
        return 'Experience the power of real-time AI meeting intelligence.';
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      {/* Backdrop */}
      <div 
        className="fixed inset-0 bg-black bg-opacity-75 transition-opacity"
        onClick={onClose}
      />
      
      {/* Modal */}
      <div className="flex min-h-full items-center justify-center p-4">
        <div className="relative bg-white rounded-xl shadow-2xl w-full max-w-6xl max-h-[90vh] overflow-hidden">
          {/* Header */}
          <div className="flex items-center justify-between p-6 border-b border-gray-200 bg-gradient-to-r from-blue-50 to-indigo-50">
            <div>
              <h3 className="text-2xl font-bold text-gray-900">{getBotTitle()}</h3>
              <p className="text-gray-600 mt-1">{getBotDescription()}</p>
            </div>
            <button
              onClick={onClose}
              className="text-gray-400 hover:text-gray-600 transition-colors p-2 hover:bg-white rounded-full"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          {/* Demo Controls */}
          <div className="px-6 py-3 bg-gray-50 border-b border-gray-200">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-3">
                <div className="flex items-center space-x-2">
                  <div className="w-3 h-3 bg-red-500 rounded-full"></div>
                  <div className="w-3 h-3 bg-yellow-500 rounded-full"></div>
                  <div className="w-3 h-3 bg-green-500 rounded-full"></div>
                </div>
                <span className="text-sm font-medium text-gray-700">Live Demo Session</span>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800">
                  <span className="w-2 h-2 bg-green-400 rounded-full mr-1 animate-pulse"></span>
                  Recording
                </span>
              </div>
              <div className="text-sm text-gray-500">
                This is a simulated demo showing real AI capabilities
              </div>
            </div>
          </div>

          {/* Demo Content */}
          <div className="relative bg-black" style={{ height: '70vh', minHeight: '500px' }}>
            <iframe
              src={`/demo/index.html?mode=${botType}`}
              className="w-full h-full border-0"
              title={`${botType} bot demo`}
              allow="microphone; camera"
            />
            
            {/* Video-like overlay controls */}
            <div className="absolute bottom-4 left-4 right-4">
              <div className="bg-black bg-opacity-50 rounded-lg p-3">
                <div className="flex items-center justify-between text-white">
                  <div className="flex items-center space-x-3">
                    <button className="hover:text-blue-400 transition-colors">
                      <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24">
                        <path d="M8 5v14l11-7z"/>
                      </svg>
                    </button>
                    <span className="text-sm">Live Demo</span>
                  </div>
                  <div className="flex items-center space-x-3 text-sm">
                    <span>🎯 AI Insights Active</span>
                    <span>📝 Live Transcription</span>
                    <span>⚡ Real-time Analysis</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Footer */}
          <div className="px-6 py-4 bg-gradient-to-r from-blue-50 to-indigo-50 border-t border-gray-200">
            <div className="flex items-center justify-between">
              <div className="text-sm text-gray-600">
                <span className="font-medium">💡 Pro Tip:</span> This demo shows real AI capabilities. Your actual sessions will have even more customization options.
              </div>
              <div className="flex space-x-3">
                <button
                  onClick={onClose}
                  className="px-4 py-2 text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
                >
                  Close Demo
                </button>
                <button
                  onClick={() => {
                    onClose();
                    // Scroll to pricing or redirect to signup
                    setTimeout(() => {
                      const pricingSection = document.getElementById('pricing');
                      if (pricingSection) {
                        pricingSection.scrollIntoView({ behavior: 'smooth' });
                      }
                    }, 300);
                  }}
                  className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
                >
                  Get Started →
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default DemoModal;
