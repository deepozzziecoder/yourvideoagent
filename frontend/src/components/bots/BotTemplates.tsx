import React from 'react';
import { Star, AlertCircle } from 'lucide-react';
import type { BotTemplate } from '../../services/botTemplateService';
import botTemplateService from '../../services/botTemplateService';

interface BotTemplatesProps {
  templates: BotTemplate[];
  onSelectTemplate: (template: BotTemplate) => void;
}

const BotTemplates: React.FC<BotTemplatesProps> = ({ templates, onSelectTemplate }) => {
  return (
    <div className="bg-white rounded-lg shadow p-6 mb-6">
      <div className="flex justify-between items-center mb-6">
        <div>
          <h2 className="text-xl font-semibold text-gray-900">🚀 Bot Templates</h2>
          <p className="text-sm text-gray-600 mt-1">Choose from our curated collection of specialized bot templates</p>
        </div>
        <div className="flex items-center space-x-2">
          <Star className="h-5 w-5 text-yellow-500" />
          <span className="text-sm text-gray-600">{templates.length} templates available</span>
        </div>
      </div>
      
      {templates.length > 0 ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          {templates.map((template) => {
            const purposeIcon = botTemplateService.getTemplatePurposeIcon(template.bot_purpose);
            const purposeColor = botTemplateService.getTemplatePurposeColor(template.bot_purpose);
            
            return (
              <div
                key={template.id}
                className={`border-2 rounded-lg p-4 hover:shadow-md cursor-pointer transition-all hover:scale-105 ${purposeColor}`}
                onClick={() => onSelectTemplate(template)}
              >
                <div className="flex items-center mb-3">
                  <div className="p-2 bg-white rounded-lg mr-3">
                    <span className="text-xl">{purposeIcon}</span>
                  </div>
                  <div className="flex-1 min-w-0">
                    <h3 className="font-medium text-gray-900 truncate">{template.template_name}</h3>
                    <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-white bg-opacity-50">
                      {template.bot_purpose.replace('_', ' ')}
                    </span>
                  </div>
                </div>
                
                <p className="text-sm text-gray-700 mb-3 overflow-hidden" style={{ 
                  display: '-webkit-box', 
                  WebkitLineClamp: 2, 
                  WebkitBoxOrient: 'vertical' 
                }}>
                  {template.template_description}
                </p>
                
                <div className="space-y-2 text-xs text-gray-600">
                  <div className="flex items-center justify-between">
                    <span>Model:</span>
                    <span className="font-medium">{template.recommended_ai_model}</span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span>Goals:</span>
                    <span className="font-medium">{template.default_meeting_goals.length} defined</span>
                  </div>
                </div>
                
                <div className="mt-3 pt-3 border-t border-white border-opacity-50">
                  <div className="flex items-center justify-between text-sm">
                    <span className="text-gray-700">Ready to use</span>
                    <div className="flex items-center text-blue-700">
                      <Star className="h-4 w-4 mr-1" />
                      <span>Select</span>
                    </div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      ) : (
        <div className="text-center py-12">
          <AlertCircle className="h-12 w-12 text-gray-400 mx-auto mb-4" />
          <h3 className="text-lg font-medium text-gray-900 mb-2">No templates found</h3>
          <p className="text-gray-600">
            No templates are currently available
          </p>
        </div>
      )}
    </div>
  );
};

export default BotTemplates;
