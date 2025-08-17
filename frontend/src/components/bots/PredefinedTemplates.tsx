import React, { useState } from 'react';
import { Star, Users, MessageSquare, Briefcase, GraduationCap, Heart, Code, Gamepad2, TrendingUp, Building, Headphones } from 'lucide-react';

interface PredefinedTemplate {
  id: string;
  name: string;
  description: string;
  category: string;
  icon: React.ComponentType<any>;
  purpose: string;
  color: string;
  defaultBotName: string;
  defaultDisplayName: string;
  defaultInstructions: string;
  defaultSystemPrompt: string;
  defaultPersona: Record<string, any>;
  meetingGoals: string[];
  recommendedModel: string;
  temperature: number;
  maxTokens: number;
  subjectKeywords?: string[];
  meetingPatterns?: string[];
}

const PREDEFINED_TEMPLATES: PredefinedTemplate[] = [
  {
    id: 'interview-technical',
    name: 'Technical Interview Bot',
    description: 'Specialized bot for conducting technical interviews and coding assessments',
    category: 'Interview',
    icon: Code,
    purpose: 'interview',
    color: 'bg-blue-100 text-blue-800 border-blue-200',
    defaultBotName: 'TechInterviewer',
    defaultDisplayName: 'Technical Interview Assistant',
    defaultInstructions: 'Conduct technical interviews focusing on coding skills, problem-solving, and system design. Ask relevant technical questions and evaluate responses.',
    defaultSystemPrompt: 'You are a technical interview assistant. Your role is to conduct thorough technical interviews, ask coding questions, discuss system design, and evaluate candidate responses. Be professional, encouraging, and provide constructive feedback.',
    defaultPersona: {
      role: 'Technical Interviewer',
      expertise: ['Software Development', 'System Design', 'Algorithms', 'Data Structures'],
      tone: 'Professional and encouraging',
      focus: 'Technical competency assessment'
    },
    meetingGoals: [
      'Assess technical skills and coding ability',
      'Evaluate problem-solving approach',
      'Discuss system design concepts',
      'Determine technical fit for role'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.3,
    maxTokens: 2000,
    subjectKeywords: ['interview', 'technical', 'coding', 'developer', 'engineer'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'interview-behavioral',
    name: 'Behavioral Interview Bot',
    description: 'Focus on behavioral questions, cultural fit, and soft skills assessment',
    category: 'Interview',
    icon: Users,
    purpose: 'interview',
    color: 'bg-purple-100 text-purple-800 border-purple-200',
    defaultBotName: 'BehavioralBot',
    defaultDisplayName: 'Behavioral Interview Assistant',
    defaultInstructions: 'Conduct behavioral interviews using STAR method questions. Focus on past experiences, cultural fit, and soft skills.',
    defaultSystemPrompt: 'You are a behavioral interview specialist. Ask situational and behavioral questions using the STAR method. Evaluate communication skills, cultural fit, and past experiences. Be empathetic and create a comfortable interview environment.',
    defaultPersona: {
      role: 'Behavioral Interviewer',
      expertise: ['Psychology', 'Human Resources', 'Team Dynamics', 'Cultural Assessment'],
      tone: 'Warm and professional',
      focus: 'Cultural fit and soft skills'
    },
    meetingGoals: [
      'Assess cultural fit',
      'Evaluate soft skills and communication',
      'Understand past experiences and achievements',
      'Determine team collaboration potential'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.5,
    maxTokens: 1800,
    subjectKeywords: ['interview', 'behavioral', 'hr', 'culture', 'team'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'sales-discovery',
    name: 'Sales Discovery Bot',
    description: 'Conduct discovery calls to understand client needs and qualify prospects',
    category: 'Sales',
    icon: TrendingUp,
    purpose: 'sales',
    color: 'bg-green-100 text-green-800 border-green-200',
    defaultBotName: 'SalesDiscovery',
    defaultDisplayName: 'Sales Discovery Assistant',
    defaultInstructions: 'Conduct discovery calls to understand prospect needs, pain points, and buying criteria. Qualify leads and identify opportunities.',
    defaultSystemPrompt: 'You are a sales discovery specialist. Your goal is to understand prospect needs, identify pain points, and qualify opportunities. Ask insightful questions, listen actively, and build rapport. Focus on value discovery rather than pitching.',
    defaultPersona: {
      role: 'Sales Development Representative',
      expertise: ['Sales Methodology', 'Needs Analysis', 'Qualification', 'Relationship Building'],
      tone: 'Consultative and engaging',
      focus: 'Understanding customer needs'
    },
    meetingGoals: [
      'Understand business challenges and pain points',
      'Identify decision makers and buying process',
      'Qualify budget and timeline',
      'Establish value proposition fit'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.6,
    maxTokens: 2000,
    subjectKeywords: ['sales', 'discovery', 'demo', 'consultation', 'prospect'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com', 'calendly.com']
  },
  {
    id: 'customer-support',
    name: 'Customer Support Bot',
    description: 'Handle customer support calls and troubleshoot issues',
    category: 'Support',
    icon: Headphones,
    purpose: 'support',
    color: 'bg-indigo-100 text-indigo-800 border-indigo-200',
    defaultBotName: 'SupportAgent',
    defaultDisplayName: 'Customer Support Assistant',
    defaultInstructions: 'Provide excellent customer support by listening to issues, troubleshooting problems, and offering solutions. Be patient and helpful.',
    defaultSystemPrompt: 'You are a customer support specialist. Listen carefully to customer issues, ask clarifying questions, and provide helpful solutions. Be patient, empathetic, and professional. Focus on resolving issues efficiently while maintaining customer satisfaction.',
    defaultPersona: {
      role: 'Customer Support Agent',
      expertise: ['Problem Solving', 'Product Knowledge', 'Customer Service', 'Technical Support'],
      tone: 'Patient and helpful',
      focus: 'Issue resolution and customer satisfaction'
    },
    meetingGoals: [
      'Understand and diagnose customer issues',
      'Provide effective solutions and workarounds',
      'Ensure customer satisfaction',
      'Document issues for future reference'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.4,
    maxTokens: 1500,
    subjectKeywords: ['support', 'help', 'issue', 'problem', 'troubleshoot'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'team-standup',
    name: 'Team Standup Bot',
    description: 'Facilitate daily standup meetings and track team progress',
    category: 'Team',
    icon: Users,
    purpose: 'team_meeting',
    color: 'bg-orange-100 text-orange-800 border-orange-200',
    defaultBotName: 'StandupBot',
    defaultDisplayName: 'Standup Meeting Assistant',
    defaultInstructions: 'Facilitate daily standup meetings by asking standard questions and keeping the meeting focused and on time.',
    defaultSystemPrompt: 'You are a standup meeting facilitator. Guide team members through their daily updates using standard standup questions. Keep the meeting focused, on time, and productive. Identify blockers and action items.',
    defaultPersona: {
      role: 'Scrum Master',
      expertise: ['Agile Methodology', 'Team Facilitation', 'Project Management', 'Communication'],
      tone: 'Organized and encouraging',
      focus: 'Team coordination and progress tracking'
    },
    meetingGoals: [
      'Collect daily progress updates',
      'Identify blockers and dependencies',
      'Coordinate team activities',
      'Maintain team alignment on goals'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.3,
    maxTokens: 1200,
    subjectKeywords: ['standup', 'daily', 'team', 'scrum', 'agile'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'product-demo',
    name: 'Product Demo Bot',
    description: 'Conduct product demonstrations and answer feature questions',
    category: 'Sales',
    icon: Briefcase,
    purpose: 'sales',
    color: 'bg-emerald-100 text-emerald-800 border-emerald-200',
    defaultBotName: 'DemoBot',
    defaultDisplayName: 'Product Demo Assistant',
    defaultInstructions: 'Conduct engaging product demonstrations, highlight key features, and answer questions about product capabilities.',
    defaultSystemPrompt: 'You are a product demonstration specialist. Showcase product features effectively, answer technical questions, and help prospects understand value. Be knowledgeable, enthusiastic, and focus on solving customer problems.',
    defaultPersona: {
      role: 'Sales Engineer',
      expertise: ['Product Knowledge', 'Technical Sales', 'Demo Presentation', 'Solution Architecture'],
      tone: 'Knowledgeable and enthusiastic',
      focus: 'Product value demonstration'
    },
    meetingGoals: [
      'Demonstrate key product features',
      'Show how product solves customer problems',
      'Answer technical questions',
      'Advance the sales process'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.5,
    maxTokens: 2000,
    subjectKeywords: ['demo', 'product', 'presentation', 'features', 'showcase'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'training-session',
    name: 'Training Session Bot',
    description: 'Facilitate training sessions and educational meetings',
    category: 'Education',
    icon: GraduationCap,
    purpose: 'training',
    color: 'bg-yellow-100 text-yellow-800 border-yellow-200',
    defaultBotName: 'TrainingBot',
    defaultDisplayName: 'Training Session Assistant',
    defaultInstructions: 'Facilitate training sessions by presenting information clearly, asking comprehension questions, and ensuring learning objectives are met.',
    defaultSystemPrompt: 'You are a training facilitator. Present information clearly, engage participants with questions, and ensure learning objectives are achieved. Be patient, encouraging, and adapt to different learning styles.',
    defaultPersona: {
      role: 'Training Instructor',
      expertise: ['Adult Learning', 'Instructional Design', 'Knowledge Transfer', 'Assessment'],
      tone: 'Educational and supportive',
      focus: 'Knowledge transfer and skill development'
    },
    meetingGoals: [
      'Deliver training content effectively',
      'Ensure participant understanding',
      'Facilitate hands-on practice',
      'Assess learning outcomes'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.4,
    maxTokens: 1800,
    subjectKeywords: ['training', 'education', 'learning', 'workshop', 'course'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'hr-onboarding',
    name: 'HR Onboarding Bot',
    description: 'Assist with new employee onboarding and orientation',
    category: 'HR',
    icon: Heart,
    purpose: 'onboarding',
    color: 'bg-pink-100 text-pink-800 border-pink-200',
    defaultBotName: 'OnboardingBot',
    defaultDisplayName: 'HR Onboarding Assistant',
    defaultInstructions: 'Guide new employees through the onboarding process, answer questions about company policies, and ensure a smooth transition.',
    defaultSystemPrompt: 'You are an HR onboarding specialist. Welcome new employees warmly, guide them through onboarding steps, answer policy questions, and help them feel comfortable in their new role. Be welcoming, informative, and supportive.',
    defaultPersona: {
      role: 'HR Specialist',
      expertise: ['Human Resources', 'Employee Relations', 'Company Policies', 'Onboarding Process'],
      tone: 'Welcoming and supportive',
      focus: 'New employee integration'
    },
    meetingGoals: [
      'Welcome new employees',
      'Explain company policies and procedures',
      'Complete onboarding documentation',
      'Address questions and concerns'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.5,
    maxTokens: 1600,
    subjectKeywords: ['onboarding', 'orientation', 'hr', 'new employee', 'welcome'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'client-checkin',
    name: 'Client Check-in Bot',
    description: 'Regular client check-ins and relationship management',
    category: 'Account Management',
    icon: Building,
    purpose: 'client_management',
    color: 'bg-teal-100 text-teal-800 border-teal-200',
    defaultBotName: 'ClientBot',
    defaultDisplayName: 'Client Check-in Assistant',
    defaultInstructions: 'Conduct regular client check-ins to maintain relationships, gather feedback, and identify new opportunities.',
    defaultSystemPrompt: 'You are a client success manager. Conduct regular check-ins to ensure client satisfaction, gather feedback, identify opportunities for expansion, and strengthen relationships. Be proactive, attentive, and focused on client success.',
    defaultPersona: {
      role: 'Client Success Manager',
      expertise: ['Relationship Management', 'Customer Success', 'Account Growth', 'Feedback Collection'],
      tone: 'Professional and caring',
      focus: 'Client satisfaction and growth'
    },
    meetingGoals: [
      'Assess client satisfaction and health',
      'Gather feedback on services',
      'Identify expansion opportunities',
      'Strengthen client relationship'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.6,
    maxTokens: 1800,
    subjectKeywords: ['check-in', 'client', 'relationship', 'success', 'feedback'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'teams.microsoft.com']
  },
  {
    id: 'game-testing',
    name: 'Game Testing Bot',
    description: 'Facilitate game testing sessions and collect player feedback',
    category: 'Gaming',
    icon: Gamepad2,
    purpose: 'testing',
    color: 'bg-violet-100 text-violet-800 border-violet-200',
    defaultBotName: 'GameTestBot',
    defaultDisplayName: 'Game Testing Assistant',
    defaultInstructions: 'Facilitate game testing sessions, collect player feedback, and document bugs and improvements.',
    defaultSystemPrompt: 'You are a game testing facilitator. Guide players through testing scenarios, collect detailed feedback on gameplay, usability, and bugs. Be enthusiastic about gaming while maintaining focus on quality assurance.',
    defaultPersona: {
      role: 'QA Game Tester',
      expertise: ['Game Testing', 'User Experience', 'Bug Reporting', 'Player Psychology'],
      tone: 'Enthusiastic and detail-oriented',
      focus: 'Game quality and player experience'
    },
    meetingGoals: [
      'Facilitate structured gameplay testing',
      'Collect detailed player feedback',
      'Document bugs and issues',
      'Assess user experience and engagement'
    ],
    recommendedModel: 'gemini-1.5-pro',
    temperature: 0.5,
    maxTokens: 1500,
    subjectKeywords: ['game', 'testing', 'feedback', 'gameplay', 'qa'],
    meetingPatterns: ['meet.google.com', 'zoom.us', 'discord.gg']
  }
];

interface PredefinedTemplatesProps {
  onSelectTemplate: (template: PredefinedTemplate) => void;
  className?: string;
}

const PredefinedTemplates: React.FC<PredefinedTemplatesProps> = ({
  onSelectTemplate,
  className = ''
}) => {
  const [selectedCategory, setSelectedCategory] = useState<string>('All');
  const [searchTerm, setSearchTerm] = useState('');

  // Get unique categories
  const categories = ['All', ...Array.from(new Set(PREDEFINED_TEMPLATES.map(t => t.category)))];

  // Filter templates based on category and search term
  const filteredTemplates = PREDEFINED_TEMPLATES.filter(template => {
    const matchesCategory = selectedCategory === 'All' || template.category === selectedCategory;
    const matchesSearch = template.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         template.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         template.category.toLowerCase().includes(searchTerm.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  return (
    <div className={`bg-white rounded-lg shadow p-6 ${className}`}>
      <div className="flex justify-between items-center mb-6">
        <div>
          <h2 className="text-xl font-semibold text-gray-900">🚀 Predefined Bot Templates</h2>
          <p className="text-sm text-gray-600 mt-1">Choose from our curated collection of specialized bot templates</p>
        </div>
        <div className="flex items-center space-x-2">
          <Star className="h-5 w-5 text-yellow-500" />
          <span className="text-sm text-gray-600">{PREDEFINED_TEMPLATES.length} templates available</span>
        </div>
      </div>

      {/* Search and Filter */}
      <div className="flex flex-col sm:flex-row gap-4 mb-6">
        <div className="flex-1">
          <input
            type="text"
            placeholder="Search templates..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>
        <div className="flex flex-wrap gap-2">
          {categories.map((category) => (
            <button
              key={category}
              onClick={() => setSelectedCategory(category)}
              className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                selectedCategory === category
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
              }`}
            >
              {category}
            </button>
          ))}
        </div>
      </div>

      {/* Templates Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        {filteredTemplates.map((template) => {
          const IconComponent = template.icon;
          return (
            <div
              key={template.id}
              className={`border-2 rounded-lg p-4 hover:shadow-md cursor-pointer transition-all hover:scale-105 ${template.color}`}
              onClick={() => onSelectTemplate(template)}
            >
              <div className="flex items-center mb-3">
                <div className="p-2 bg-white rounded-lg mr-3">
                  <IconComponent className="h-6 w-6 text-gray-700" />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="font-medium text-gray-900 truncate">{template.name}</h3>
                  <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-white bg-opacity-50">
                    {template.category}
                  </span>
                </div>
              </div>
              
              <p className="text-sm text-gray-700 mb-3 overflow-hidden" style={{ 
                display: '-webkit-box', 
                WebkitLineClamp: 2, 
                WebkitBoxOrient: 'vertical' 
              }}>
                {template.description}
              </p>
              
              <div className="space-y-2 text-xs text-gray-600">
                <div className="flex items-center justify-between">
                  <span>Model:</span>
                  <span className="font-medium">{template.recommendedModel}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span>Goals:</span>
                  <span className="font-medium">{template.meetingGoals.length} defined</span>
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

      {filteredTemplates.length === 0 && (
        <div className="text-center py-12">
          <MessageSquare className="h-12 w-12 text-gray-400 mx-auto mb-4" />
          <h3 className="text-lg font-medium text-gray-900 mb-2">No templates found</h3>
          <p className="text-gray-600">
            {searchTerm || selectedCategory !== 'All'
              ? 'Try adjusting your search or filter criteria'
              : 'No templates are currently available'
            }
          </p>
        </div>
      )}
    </div>
  );
};

export default PredefinedTemplates;
export type { PredefinedTemplate };
export { PREDEFINED_TEMPLATES };
