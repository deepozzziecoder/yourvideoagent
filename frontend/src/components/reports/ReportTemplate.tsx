import React from 'react';
import { format } from 'date-fns';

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

interface TranscriptSegment {
  id: string;
  speaker_id?: string;
  speaker_name?: string;
  speaker_email?: string;
  is_host?: boolean;
  content: string;
  start_time_ms?: number;
  end_time_ms?: number;
  sequence_number: number;
  created_at: string;
}

interface AIInsight {
  id: string;
  session_id: string;
  type: string;
  category: string;
  title: string;
  description: string;
  confidence: number;
  severity: string;
  timestamp: string;
  context?: any;
  suggestions?: any[];
}

interface ReportTemplateProps {
  session: Session;
  transcripts: any;
  insights: any;
  generatedAt: string;
}

export const ReportTemplate: React.FC<ReportTemplateProps> = ({ 
  session, 
  transcripts, 
  insights, 
  generatedAt 
}) => {
  const parseInsightDescription = (description: string) => {
    try {
      let cleanedDescription = description;
      cleanedDescription = cleanedDescription.replace(/```json\s*/g, '');
      cleanedDescription = cleanedDescription.replace(/```\s*/g, '');
      cleanedDescription = cleanedDescription.replace(/`/g, '');
      cleanedDescription = cleanedDescription.trim();
      
      const parsed = JSON.parse(cleanedDescription);
      return parsed;
    } catch (error) {
      const cleanedText = description.replace(/```json\s*/g, '').replace(/```\s*/g, '').replace(/`/g, '').trim();
      return { content: cleanedText };
    }
  };

  const getInsightIcon = (type: string) => {
    switch (type) {
      case 'summary':
        return '📋';
      case 'key_point':
        return '✅';
      case 'concern':
        return '⚠️';
      case 'action_item':
        return '❌';
      default:
        return '🧠';
    }
  };

  const formatDuration = (ms: number) => {
    const minutes = Math.floor(ms / 60000);
    const seconds = Math.floor((ms % 60000) / 1000);
    return `${minutes}:${seconds.toString().padStart(2, '0')}`;
  };

  const startTime = session.started_at || session.scheduled_at;
  const endTime = session.ended_at;
  const duration = startTime && endTime 
    ? Math.round((new Date(endTime).getTime() - new Date(startTime).getTime()) / (1000 * 60))
    : null;

  const sortedTranscripts = transcripts?.transcripts 
    ? [...transcripts.transcripts].sort((a: TranscriptSegment, b: TranscriptSegment) => a.sequence_number - b.sequence_number)
    : [];

  const sortedInsights = insights?.insights || [];

  return (
    <div className="report-template" style={{
      fontFamily: 'system-ui, -apple-system, sans-serif',
      lineHeight: '1.6',
      color: '#1f2937',
      maxWidth: '8.5in',
      margin: '0 auto',
      padding: '40px',
      backgroundColor: 'white'
    }}>
      {/* Header */}
      <div style={{
        borderBottom: '3px solid #2563eb',
        paddingBottom: '20px',
        marginBottom: '30px'
      }}>
        <h1 style={{
          fontSize: '28px',
          fontWeight: 'bold',
          color: '#1e40af',
          margin: '0 0 10px 0'
        }}>
          Video Session Report
        </h1>
        <p style={{
          fontSize: '16px',
          color: '#6b7280',
          margin: '0'
        }}>
          Generated on {format(new Date(generatedAt), 'PPPP')} at {format(new Date(generatedAt), 'p')}
        </p>
      </div>

      {/* Session Information */}
      <div style={{
        backgroundColor: '#f8fafc',
        border: '1px solid #e5e7eb',
        borderRadius: '8px',
        padding: '24px',
        marginBottom: '30px'
      }}>
        <h2 style={{
          fontSize: '20px',
          fontWeight: '600',
          color: '#1f2937',
          margin: '0 0 16px 0',
          display: 'flex',
          alignItems: 'center'
        }}>
          📹 Session Information
        </h2>
        
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '16px' }}>
          <div>
            <strong>Session ID:</strong> {session.interview_id}
          </div>
          <div>
            <strong>Status:</strong> 
            <span style={{
              backgroundColor: session.status === 'completed' ? '#dcfce7' : '#fef3c7',
              color: session.status === 'completed' ? '#166534' : '#92400e',
              padding: '2px 8px',
              borderRadius: '4px',
              fontSize: '12px',
              marginLeft: '8px'
            }}>
              {session.status}
            </span>
          </div>
          <div>
            <strong>Title:</strong> {session.title || 'Untitled Session'}
          </div>
          <div>
            <strong>Duration:</strong> {duration ? `${duration} minutes` : 'N/A'}
          </div>
          <div style={{ gridColumn: 'span 2' }}>
            <strong>Date:</strong> {startTime ? format(new Date(startTime), 'PPP p') : 'Not scheduled'}
          </div>
          {session.description && (
            <div style={{ gridColumn: 'span 2' }}>
              <strong>Description:</strong> {session.description}
            </div>
          )}
        </div>
      </div>

      {/* AI Insights Summary */}
      {sortedInsights.length > 0 && (
        <div style={{ marginBottom: '30px' }}>
          <h2 style={{
            fontSize: '20px',
            fontWeight: '600',
            color: '#1f2937',
            margin: '0 0 16px 0',
            display: 'flex',
            alignItems: 'center'
          }}>
            🧠 AI Analysis & Insights
          </h2>

          {sortedInsights.map((insight: AIInsight) => {
            const parsed = parseInsightDescription(insight.description);
            const isStructured = typeof parsed === 'object' && parsed.overall_assessment;

            return (
              <div key={insight.id} style={{
                backgroundColor: 'white',
                border: '1px solid #e5e7eb',
                borderRadius: '8px',
                padding: '20px',
                marginBottom: '16px',
                boxShadow: '0 1px 3px rgba(0, 0, 0, 0.1)'
              }}>
                <div style={{
                  display: 'flex',
                  alignItems: 'center',
                  marginBottom: '12px'
                }}>
                  <span style={{ fontSize: '20px', marginRight: '8px' }}>
                    {getInsightIcon(insight.type)}
                  </span>
                  <h3 style={{
                    fontSize: '16px',
                    fontWeight: '600',
                    margin: '0',
                    flex: '1'
                  }}>
                    {insight.title}
                  </h3>
                  <span style={{
                    fontSize: '12px',
                    color: '#6b7280',
                    backgroundColor: '#f3f4f6',
                    padding: '2px 8px',
                    borderRadius: '4px'
                  }}>
                    {Math.round(insight.confidence * 100)}% confidence
                  </span>
                </div>

                {isStructured ? (
                  <div style={{ lineHeight: '1.6' }}>
                    <div style={{ marginBottom: '12px' }}>
                      <strong>Overall Assessment: </strong>
                      <span style={{
                        backgroundColor: parsed.overall_assessment === 'poor' ? '#fee2e2' : 
                                       parsed.overall_assessment === 'good' ? '#dcfce7' : '#fef3c7',
                        color: parsed.overall_assessment === 'poor' ? '#dc2626' :
                               parsed.overall_assessment === 'good' ? '#16a34a' : '#d97706',
                        padding: '2px 8px',
                        borderRadius: '4px',
                        fontSize: '14px'
                      }}>
                        {parsed.overall_assessment}
                      </span>
                    </div>

                    {parsed.key_highlights && parsed.key_highlights.length > 0 && (
                      <div style={{ marginBottom: '12px' }}>
                        <strong>Key Highlights:</strong>
                        <ul style={{ margin: '4px 0 0 20px', padding: '0' }}>
                          {parsed.key_highlights.map((highlight: string, idx: number) => (
                            <li key={idx} style={{ marginBottom: '4px' }}>{highlight}</li>
                          ))}
                        </ul>
                      </div>
                    )}

                    {parsed.areas_of_concern && parsed.areas_of_concern.length > 0 && (
                      <div style={{ marginBottom: '12px' }}>
                        <strong>Areas of Concern:</strong>
                        <ul style={{ margin: '4px 0 0 20px', padding: '0' }}>
                          {parsed.areas_of_concern.map((concern: string, idx: number) => (
                            <li key={idx} style={{ marginBottom: '4px' }}>{concern}</li>
                          ))}
                        </ul>
                      </div>
                    )}

                    {parsed.recommendations && parsed.recommendations.length > 0 && (
                      <div style={{ marginBottom: '12px' }}>
                        <strong>Recommendations:</strong>
                        <ul style={{ margin: '4px 0 0 20px', padding: '0' }}>
                          {parsed.recommendations.map((rec: string, idx: number) => (
                            <li key={idx} style={{ marginBottom: '4px' }}>{rec}</li>
                          ))}
                        </ul>
                      </div>
                    )}

                    {parsed.communication_quality && (
                      <div style={{ marginBottom: '8px' }}>
                        <strong>Communication Quality: </strong>
                        <span>{parsed.communication_quality}</span>
                      </div>
                    )}

                    {parsed.engagement_level && (
                      <div style={{ marginBottom: '8px' }}>
                        <strong>Engagement Level: </strong>
                        <span>{parsed.engagement_level}</span>
                      </div>
                    )}
                  </div>
                ) : (
                  <p style={{ margin: '0', color: '#4b5563' }}>
                    {parsed.content || insight.description}
                  </p>
                )}

                <div style={{
                  marginTop: '12px',
                  fontSize: '12px',
                  color: '#9ca3af',
                  borderTop: '1px solid #f3f4f6',
                  paddingTop: '8px'
                }}>
                  Generated: {format(new Date(insight.timestamp), 'MMM d, yyyy HH:mm')}
                  {insight.category && (
                    <span style={{ marginLeft: '16px' }}>
                      Category: {insight.category.replace('_', ' ')}
                    </span>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Transcript */}
      {sortedTranscripts.length > 0 && (
        <div style={{ marginBottom: '30px' }}>
          <h2 style={{
            fontSize: '20px',
            fontWeight: '600',
            color: '#1f2937',
            margin: '0 0 16px 0',
            display: 'flex',
            alignItems: 'center'
          }}>
            💬 Full Transcript
          </h2>

          <div style={{
            backgroundColor: '#f8fafc',
            border: '1px solid #e5e7eb',
            borderRadius: '8px',
            padding: '20px'
          }}>
            {sortedTranscripts.map((segment: TranscriptSegment, index: number) => {
              const timestamp = segment.start_time_ms 
                ? formatDuration(segment.start_time_ms)
                : format(new Date(segment.created_at), 'HH:mm:ss');
              
              const speaker = segment.speaker_name || segment.speaker_email || 'Unknown Speaker';

              return (
                <div key={segment.id} style={{
                  marginBottom: '16px',
                  paddingBottom: '16px',
                  borderBottom: index < sortedTranscripts.length - 1 ? '1px solid #e5e7eb' : 'none'
                }}>
                  <div style={{
                    display: 'flex',
                    alignItems: 'center',
                    marginBottom: '4px'
                  }}>
                    <span style={{
                      backgroundColor: '#2563eb',
                      color: 'white',
                      padding: '2px 8px',
                      borderRadius: '12px',
                      fontSize: '12px',
                      fontWeight: '500',
                      marginRight: '12px'
                    }}>
                      {speaker}
                    </span>
                    <span style={{
                      fontSize: '12px',
                      color: '#6b7280',
                      backgroundColor: '#f3f4f6',
                      padding: '2px 6px',
                      borderRadius: '4px'
                    }}>
                      {timestamp}
                    </span>
                  </div>
                  <p style={{
                    margin: '0',
                    paddingLeft: '12px',
                    color: '#374151',
                    lineHeight: '1.5'
                  }}>
                    {segment.content}
                  </p>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* Footer */}
      <div style={{
        borderTop: '1px solid #e5e7eb',
        paddingTop: '20px',
        marginTop: '40px',
        textAlign: 'center',
        fontSize: '12px',
        color: '#9ca3af'
      }}>
        <p style={{ margin: '0' }}>
          This report was automatically generated from video session data.
        </p>
        <p style={{ margin: '4px 0 0 0' }}>
          Report ID: {session.interview_id} | Generated: {format(new Date(generatedAt), 'PPP p')}
        </p>
      </div>
    </div>
  );
};

export default ReportTemplate;
