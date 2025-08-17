import React, { useState } from 'react';
import { Download, FileText, Brain, Users, Clock, Calendar, Bot, Loader, AlertCircle, CheckCircle, XCircle } from 'lucide-react';
import { useQuery } from '@tanstack/react-query';
import { apiService } from '../../services/api';
import { format } from 'date-fns';
import LoadingSpinner from '../common/LoadingSpinner';
import ErrorMessage from '../common/ErrorMessage';
import InsightsModal from '../common/InsightsModal';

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

interface SessionReportProps {
  session: Session;
}

export const InterviewReport: React.FC<SessionReportProps> = ({ session }) => {
  const [activeTab, setActiveTab] = useState<'overview' | 'transcript' | 'insights' | 'download'>('overview');
  const [isGeneratingSummary, setIsGeneratingSummary] = useState(false);
  const [isInsightsModalOpen, setIsInsightsModalOpen] = useState(false);

  // Fetch transcripts
  const { data: transcripts, isLoading: transcriptsLoading, error: transcriptsError } = useQuery({
    queryKey: ['transcripts', session.id],
    queryFn: () => apiService.getSessionTranscripts(session.id),
    enabled: !!session.id,
  });

  // Fetch AI insights
  const { data: insights, isLoading: insightsLoading, error: insightsError } = useQuery({
    queryKey: ['insights', session.id],
    queryFn: () => apiService.getSessionInsights(session.id),
    enabled: !!session.id,
  });

  // Generate AI summary
  const generateSummary = async () => {
    setIsGeneratingSummary(true);
    try {
      await apiService.generateInterviewSummary(session.id);
      // Refetch insights to get the updated summary
      window.location.reload();
    } catch (error) {
      console.error('Failed to generate summary:', error);
    } finally {
      setIsGeneratingSummary(false);
    }
  };

  // Generate and download PDF report
  const downloadReportPDF = async () => {
    try {
      console.log('Starting PDF generation...');
      
      // Create HTML content
      const htmlContent = generateCompletePDFHTML();
      
      // Create a new window/tab
      const newWindow = window.open('', '_blank');
      if (!newWindow) {
        alert('Please allow popups for this site to download the PDF.');
        return;
      }

      // Write the HTML content to the new window
      newWindow.document.write(htmlContent);
      newWindow.document.close();

      // Wait for the content to load
      newWindow.onload = async () => {
        try {
          // Wait a moment for any fonts/styles to load
          await new Promise(resolve => setTimeout(resolve, 1000));

          // Configure PDF options
          const opt = {
            margin: 0.5,
            filename: `session-report-${session.interview_id}-${format(new Date(), 'yyyy-MM-dd')}.pdf`,
            image: { type: 'jpeg', quality: 0.98 },
            html2canvas: { 
              scale: 2,
              useCORS: true,
              letterRendering: true,
              backgroundColor: 'white',
              logging: false
            },
            jsPDF: { 
              unit: 'in', 
              format: 'letter', 
              orientation: 'portrait' 
            }
          };

          console.log('Generating PDF from new window...');
          
          // Generate PDF from the new window's document body
          await (newWindow as any).html2pdf().set(opt).from(newWindow.document.body).save();
          
          console.log('PDF generation completed');
          
          // Close the temporary window
          newWindow.close();
        } catch (error) {
          console.error('PDF generation failed:', error);
          alert(`PDF generation failed: ${(error as Error).message || 'Unknown error'}`);
          newWindow.close();
        }
      };

    } catch (error) {
      console.error('Failed to generate PDF:', error);
      alert(`PDF generation failed: ${(error as Error).message || 'Unknown error'}. Please try the HTML download option instead.`);
    }
  };

  const generateCompletePDFHTML = () => {
    const startTime = session.started_at || session.scheduled_at;
    const endTime = session.ended_at;
    const duration = startTime && endTime 
      ? Math.round((new Date(endTime).getTime() - new Date(startTime).getTime()) / (1000 * 60))
      : null;

    const sortedTranscripts = (transcripts as any)?.transcripts 
      ? [...(transcripts as any).transcripts].sort((a: TranscriptSegment, b: TranscriptSegment) => a.sequence_number - b.sequence_number)
      : [];

    const sortedInsights = (insights as any)?.insights || [];

    const formatDurationForPDF = (ms: number) => {
      const minutes = Math.floor(ms / 60000);
      const seconds = Math.floor((ms % 60000) / 1000);
      return `${minutes}:${seconds.toString().padStart(2, '0')}`;
    };

    // Helper function to parse insights
    const parsePDFInsightDescription = (description: string) => {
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

    // Generate insights HTML
    const insightsHTML = sortedInsights.map((insight: AIInsight) => {
      const parsed = parsePDFInsightDescription(insight.description);
      const isStructured = typeof parsed === 'object' && parsed.overall_assessment;

      return `
      <div style="background-color: white; border: 1px solid #e5e7eb; border-radius: 8px; padding: 20px; margin-bottom: 16px; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
        <div style="display: flex; align-items: center; margin-bottom: 12px;">
          <span style="font-size: 20px; margin-right: 8px;">🧠</span>
          <h3 style="font-size: 16px; font-weight: 600; margin: 0; flex: 1;">
            ${insight.title}
          </h3>
          <span style="font-size: 12px; color: #6b7280; background-color: #f3f4f6; padding: 2px 8px; border-radius: 4px;">
            ${Math.round(insight.confidence * 100)}% confidence
          </span>
        </div>

        ${isStructured ? `
          <div style="line-height: 1.6;">
            <div style="margin-bottom: 12px;">
              <strong>Overall Assessment: </strong>
              <span style="background-color: ${parsed.overall_assessment === 'poor' ? '#fee2e2' : parsed.overall_assessment === 'good' ? '#dcfce7' : '#fef3c7'}; color: ${parsed.overall_assessment === 'poor' ? '#dc2626' : parsed.overall_assessment === 'good' ? '#16a34a' : '#d97706'}; padding: 2px 8px; border-radius: 4px; font-size: 14px;">
                ${parsed.overall_assessment}
              </span>
            </div>

            ${parsed.key_highlights && parsed.key_highlights.length > 0 ? `
            <div style="margin-bottom: 12px;">
              <strong>Key Highlights:</strong>
              <ul style="margin: 4px 0 0 20px; padding: 0;">
                ${parsed.key_highlights.map((highlight: string) => `<li style="margin-bottom: 4px;">${highlight}</li>`).join('')}
              </ul>
            </div>` : ''}

            ${parsed.areas_of_concern && parsed.areas_of_concern.length > 0 ? `
            <div style="margin-bottom: 12px;">
              <strong>Areas of Concern:</strong>
              <ul style="margin: 4px 0 0 20px; padding: 0;">
                ${parsed.areas_of_concern.map((concern: string) => `<li style="margin-bottom: 4px;">${concern}</li>`).join('')}
              </ul>
            </div>` : ''}

            ${parsed.recommendations && parsed.recommendations.length > 0 ? `
            <div style="margin-bottom: 12px;">
              <strong>Recommendations:</strong>
              <ul style="margin: 4px 0 0 20px; padding: 0;">
                ${parsed.recommendations.map((rec: string) => `<li style="margin-bottom: 4px;">${rec}</li>`).join('')}
              </ul>
            </div>` : ''}

            ${parsed.communication_quality ? `
            <div style="margin-bottom: 8px;">
              <strong>Communication Quality: </strong>
              <span>${parsed.communication_quality}</span>
            </div>` : ''}

            ${parsed.engagement_level ? `
            <div style="margin-bottom: 8px;">
              <strong>Engagement Level: </strong>
              <span>${parsed.engagement_level}</span>
            </div>` : ''}
          </div>
        ` : `
          <p style="margin: 0; color: #4b5563;">
            ${parsed.content || insight.description}
          </p>
        `}

        <div style="margin-top: 12px; font-size: 12px; color: #9ca3af; border-top: 1px solid #f3f4f6; padding-top: 8px;">
          Generated: ${format(new Date(insight.timestamp), 'MMM d, yyyy HH:mm')}
          ${insight.category ? ` | Category: ${insight.category.replace('_', ' ')}` : ''}
        </div>
      </div>`;
    }).join('');

    // Generate transcript HTML
    const transcriptHTML = sortedTranscripts.map((segment: TranscriptSegment, index: number) => {
      const timestamp = segment.start_time_ms 
        ? formatDurationForPDF(segment.start_time_ms)
        : format(new Date(segment.created_at), 'HH:mm:ss');
      
      const speaker = segment.speaker_name || segment.speaker_email || 'Unknown Speaker';

      return `
      <div style="margin-bottom: 16px; padding-bottom: 16px; ${index < sortedTranscripts.length - 1 ? 'border-bottom: 1px solid #e5e7eb;' : ''}">
        <div style="margin-bottom: 4px;">
          <span style="background-color: #2563eb; color: white; padding: 2px 8px; border-radius: 12px; font-size: 12px; font-weight: 500; margin-right: 12px;">
            ${speaker}
          </span>
          <span style="font-size: 12px; color: #6b7280; background-color: #f3f4f6; padding: 2px 6px; border-radius: 4px;">
            ${timestamp}
          </span>
        </div>
        <p style="margin: 0; padding-left: 12px; color: #374151; line-height: 1.5;">
          ${segment.content}
        </p>
      </div>`;
    }).join('');

    return `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Session Report - ${session.interview_id}</title>
    <script src="https://cdn.jsdelivr.net/npm/html2pdf.js@0.10.1/dist/html2pdf.bundle.min.js"></script>
    <style>
        body {
            font-family: system-ui, -apple-system, sans-serif;
            line-height: 1.6;
            color: #1f2937;
            max-width: 8.5in;
            margin: 0 auto;
            padding: 40px;
            background-color: white;
        }
        .no-print {
            display: none;
        }
        @media print {
            body { margin: 0; padding: 20px; }
            .no-print { display: none !important; }
        }
    </style>
</head>
<body>
    <div style="font-family: system-ui, -apple-system, sans-serif; line-height: 1.6; color: #1f2937; max-width: 100%; margin: 0 auto; background-color: white;">
        <!-- Header -->
        <div style="border-bottom: 3px solid #2563eb; padding-bottom: 20px; margin-bottom: 30px;">
          <h1 style="font-size: 28px; font-weight: bold; color: #1e40af; margin: 0 0 10px 0;">
            📹 Video Session Report
          </h1>
          <p style="font-size: 16px; color: #6b7280; margin: 0;">
            Generated on ${format(new Date(), 'PPPP')} at ${format(new Date(), 'p')}
          </p>
        </div>

        <!-- Session Information -->
        <div style="background-color: #f8fafc; border: 1px solid #e5e7eb; border-radius: 8px; padding: 24px; margin-bottom: 30px;">
          <h2 style="font-size: 20px; font-weight: 600; color: #1f2937; margin: 0 0 16px 0;">
            📋 Session Information
          </h2>
          
          <table style="width: 100%; border-collapse: collapse;">
            <tr>
              <td style="padding: 8px 16px 8px 0; font-weight: bold; width: 30%;">Session ID:</td>
              <td style="padding: 8px 0;">${session.interview_id}</td>
            </tr>
            <tr>
              <td style="padding: 8px 16px 8px 0; font-weight: bold;">Status:</td>
              <td style="padding: 8px 0;">
                <span style="background-color: ${session.status === 'completed' ? '#dcfce7' : '#fef3c7'}; color: ${session.status === 'completed' ? '#166534' : '#92400e'}; padding: 2px 8px; border-radius: 4px; font-size: 12px;">
                  ${session.status}
                </span>
              </td>
            </tr>
            <tr>
              <td style="padding: 8px 16px 8px 0; font-weight: bold;">Title:</td>
              <td style="padding: 8px 0;">${session.title || 'Untitled Session'}</td>
            </tr>
            <tr>
              <td style="padding: 8px 16px 8px 0; font-weight: bold;">Duration:</td>
              <td style="padding: 8px 0;">${duration ? `${duration} minutes` : 'N/A'}</td>
            </tr>
            <tr>
              <td style="padding: 8px 16px 8px 0; font-weight: bold;">Date:</td>
              <td style="padding: 8px 0;">${startTime ? format(new Date(startTime), 'PPP p') : 'Not scheduled'}</td>
            </tr>
            ${session.description ? `
            <tr>
              <td style="padding: 8px 16px 8px 0; font-weight: bold; vertical-align: top;">Description:</td>
              <td style="padding: 8px 0;">${session.description}</td>
            </tr>` : ''}
          </table>
        </div>

        ${sortedInsights.length > 0 ? `
        <!-- AI Insights -->
        <div style="margin-bottom: 30px;">
          <h2 style="font-size: 20px; font-weight: 600; color: #1f2937; margin: 0 0 16px 0;">
            🧠 AI Analysis & Insights
          </h2>
          ${insightsHTML}
        </div>` : ''}

        ${sortedTranscripts.length > 0 ? `
        <!-- Transcript -->
        <div style="margin-bottom: 30px; page-break-inside: avoid;">
          <h2 style="font-size: 20px; font-weight: 600; color: #1f2937; margin: 0 0 16px 0;">
            💬 Full Transcript
          </h2>
          <div style="background-color: #f8fafc; border: 1px solid #e5e7eb; border-radius: 8px; padding: 20px;">
            ${transcriptHTML}
          </div>
        </div>` : ''}

        <!-- Footer -->
        <div style="border-top: 1px solid #e5e7eb; padding-top: 20px; margin-top: 40px; text-align: center; font-size: 12px; color: #9ca3af;">
          <p style="margin: 0;">
            This report was automatically generated from video session data.
          </p>
          <p style="margin: 4px 0 0 0;">
            Report ID: ${session.interview_id} | Generated: ${format(new Date(), 'PPP p')}
          </p>
        </div>
    </div>
</body>
</html>`;
  };

  // Download HTML report (for preview or alternative)
  const downloadReportHTML = () => {
    // Create a complete HTML document
    const reportHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Session Report - ${session.interview_id}</title>
    <style>
        body {
            font-family: system-ui, -apple-system, sans-serif;
            line-height: 1.6;
            color: #1f2937;
            max-width: 8.5in;
            margin: 0 auto;
            padding: 40px;
            background-color: white;
        }
        .header {
            border-bottom: 3px solid #2563eb;
            padding-bottom: 20px;
            margin-bottom: 30px;
        }
        .title {
            font-size: 28px;
            font-weight: bold;
            color: #1e40af;
            margin: 0 0 10px 0;
        }
        .info-box {
            background-color: #f8fafc;
            border: 1px solid #e5e7eb;
            border-radius: 8px;
            padding: 24px;
            margin-bottom: 30px;
        }
        .section-title {
            font-size: 20px;
            font-weight: 600;
            color: #1f2937;
            margin: 0 0 16px 0;
        }
        .insight-card {
            background-color: white;
            border: 1px solid #e5e7eb;
            border-radius: 8px;
            padding: 20px;
            margin-bottom: 16px;
            box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        }
        .status-badge {
            padding: 2px 8px;
            border-radius: 4px;
            font-size: 12px;
            margin-left: 8px;
        }
        .status-completed {
            background-color: #dcfce7;
            color: #166534;
        }
        .status-pending {
            background-color: #fef3c7;
            color: #92400e;
        }
        .grid {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 16px;
        }
        .transcript-section {
            background-color: #f8fafc;
            border: 1px solid #e5e7eb;
            border-radius: 8px;
            padding: 20px;
        }
        .speaker-line {
            margin-bottom: 16px;
            padding-bottom: 16px;
            border-bottom: 1px solid #e5e7eb;
        }
        .speaker-name {
            background-color: #2563eb;
            color: white;
            padding: 2px 8px;
            border-radius: 12px;
            font-size: 12px;
            font-weight: 500;
            margin-right: 12px;
        }
        .footer {
            border-top: 1px solid #e5e7eb;
            padding-top: 20px;
            margin-top: 40px;
            text-align: center;
            font-size: 12px;
            color: #9ca3af;
        }
    </style>
</head>
<body>
    ${generateHTMLContent()}
</body>
</html>`;

    const blob = new Blob([reportHTML], { type: 'text/html' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `session-report-${session.interview_id}-${format(new Date(), 'yyyy-MM-dd')}.html`;
    link.click();
    URL.revokeObjectURL(url);
  };

  const generateHTMLContent = () => {
    const startTime = session.started_at || session.scheduled_at;
    const endTime = session.ended_at;
    const duration = startTime && endTime 
      ? Math.round((new Date(endTime).getTime() - new Date(startTime).getTime()) / (1000 * 60))
      : null;

    const sortedTranscripts = (transcripts as any)?.transcripts 
      ? [...(transcripts as any).transcripts].sort((a: TranscriptSegment, b: TranscriptSegment) => a.sequence_number - b.sequence_number)
      : [];

    const sortedInsights = (insights as any)?.insights || [];

    return `
      <div class="header">
        <h1 class="title">📹 Video Session Report</h1>
        <p style="font-size: 16px; color: #6b7280; margin: 0;">
          Generated on ${format(new Date(), 'PPPP')} at ${format(new Date(), 'p')}
        </p>
      </div>

      <div class="info-box">
        <h2 class="section-title">📋 Session Information</h2>
        <div class="grid">
          <div><strong>Session ID:</strong> ${session.interview_id}</div>
          <div>
            <strong>Status:</strong>
            <span class="status-badge ${session.status === 'completed' ? 'status-completed' : 'status-pending'}">
              ${session.status}
            </span>
          </div>
          <div><strong>Title:</strong> ${session.title || 'Untitled Session'}</div>
          <div><strong>Duration:</strong> ${duration ? `${duration} minutes` : 'N/A'}</div>
          <div style="grid-column: span 2;">
            <strong>Date:</strong> ${startTime ? format(new Date(startTime), 'PPP p') : 'Not scheduled'}
          </div>
          ${session.description ? `
          <div style="grid-column: span 2;">
            <strong>Description:</strong> ${session.description}
          </div>` : ''}
        </div>
      </div>

      ${sortedInsights.length > 0 ? `
      <div style="margin-bottom: 30px;">
        <h2 class="section-title">🧠 AI Analysis & Insights</h2>
        ${sortedInsights.map((insight: AIInsight) => {
          const parsed = parseInsightDescription(insight.description);
          const isStructured = typeof parsed === 'object' && parsed.overall_assessment;
          
          return `
          <div class="insight-card">
            <div style="display: flex; align-items: center; margin-bottom: 12px;">
              <span style="font-size: 20px; margin-right: 8px;">🧠</span>
              <h3 style="font-size: 16px; font-weight: 600; margin: 0; flex: 1;">
                ${insight.title}
              </h3>
              <span style="font-size: 12px; color: #6b7280; background-color: #f3f4f6; padding: 2px 8px; border-radius: 4px;">
                ${Math.round(insight.confidence * 100)}% confidence
              </span>
            </div>
            ${isStructured ? `
              <div style="line-height: 1.6;">
                <div style="margin-bottom: 12px;">
                  <strong>Overall Assessment: </strong>
                  <span style="background-color: ${parsed.overall_assessment === 'poor' ? '#fee2e2' : parsed.overall_assessment === 'good' ? '#dcfce7' : '#fef3c7'}; color: ${parsed.overall_assessment === 'poor' ? '#dc2626' : parsed.overall_assessment === 'good' ? '#16a34a' : '#d97706'}; padding: 2px 8px; border-radius: 4px; font-size: 14px;">
                    ${parsed.overall_assessment}
                  </span>
                </div>
                ${parsed.key_highlights && parsed.key_highlights.length > 0 ? `
                <div style="margin-bottom: 12px;">
                  <strong>Key Highlights:</strong>
                  <ul style="margin: 4px 0 0 20px; padding: 0;">
                    ${parsed.key_highlights.map((highlight: string) => `<li style="margin-bottom: 4px;">${highlight}</li>`).join('')}
                  </ul>
                </div>` : ''}
                ${parsed.areas_of_concern && parsed.areas_of_concern.length > 0 ? `
                <div style="margin-bottom: 12px;">
                  <strong>Areas of Concern:</strong>
                  <ul style="margin: 4px 0 0 20px; padding: 0;">
                    ${parsed.areas_of_concern.map((concern: string) => `<li style="margin-bottom: 4px;">${concern}</li>`).join('')}
                  </ul>
                </div>` : ''}
                ${parsed.recommendations && parsed.recommendations.length > 0 ? `
                <div style="margin-bottom: 12px;">
                  <strong>Recommendations:</strong>
                  <ul style="margin: 4px 0 0 20px; padding: 0;">
                    ${parsed.recommendations.map((rec: string) => `<li style="margin-bottom: 4px;">${rec}</li>`).join('')}
                  </ul>
                </div>` : ''}
              </div>
            ` : `
              <p style="margin: 0; color: #4b5563;">
                ${parsed.content || insight.description}
              </p>
            `}
          </div>`;
        }).join('')}
      </div>` : ''}

      ${sortedTranscripts.length > 0 ? `
      <div style="margin-bottom: 30px;">
        <h2 class="section-title">💬 Full Transcript</h2>
        <div class="transcript-section">
          ${sortedTranscripts.map((segment: TranscriptSegment, index: number) => {
            const timestamp = segment.start_time_ms 
              ? `${Math.floor(segment.start_time_ms / 60000)}:${Math.floor((segment.start_time_ms % 60000) / 1000).toString().padStart(2, '0')}`
              : format(new Date(segment.created_at), 'HH:mm:ss');
            
            const speaker = segment.speaker_name || segment.speaker_email || 'Unknown Speaker';

            return `
            <div class="speaker-line" style="${index === sortedTranscripts.length - 1 ? 'border-bottom: none;' : ''}">
              <div style="display: flex; align-items: center; margin-bottom: 4px;">
                <span class="speaker-name">${speaker}</span>
                <span style="font-size: 12px; color: #6b7280; background-color: #f3f4f6; padding: 2px 6px; border-radius: 4px;">
                  ${timestamp}
                </span>
              </div>
              <p style="margin: 0; padding-left: 12px; color: #374151; line-height: 1.5;">
                ${segment.content}
              </p>
            </div>`;
          }).join('')}
        </div>
      </div>` : ''}

      <div class="footer">
        <p style="margin: 0;">
          This report was automatically generated from video session data.
        </p>
        <p style="margin: 4px 0 0 0;">
          Report ID: ${session.interview_id} | Generated: ${format(new Date(), 'PPP p')}
        </p>
      </div>
    `;
  };

  // Download report as JSON
  const downloadReportJSON = () => {
    const reportData = {
      session,
      transcripts: transcripts || [],
      insights: insights || [],
      generated_at: new Date().toISOString(),
    };
    const blob = new Blob([JSON.stringify(reportData, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `session-data-${session.interview_id}-${format(new Date(), 'yyyy-MM-dd')}.json`;
    link.click();
    URL.revokeObjectURL(url);
  };

  const formatDuration = (ms: number) => {
    const minutes = Math.floor(ms / 60000);
    const seconds = Math.floor((ms % 60000) / 1000);
    return `${minutes}:${seconds.toString().padStart(2, '0')}`;
  };

  const parseInsightDescription = (description: string) => {
    try {
      // Clean up markdown code blocks and backticks
      let cleanedDescription = description;
      
      // Remove markdown code blocks (```json and ```)
      cleanedDescription = cleanedDescription.replace(/```json\s*/g, '');
      cleanedDescription = cleanedDescription.replace(/```\s*/g, '');
      
      // Remove any remaining backticks
      cleanedDescription = cleanedDescription.replace(/`/g, '');
      
      // Trim whitespace
      cleanedDescription = cleanedDescription.trim();
      
      // Try to parse as JSON
      const parsed = JSON.parse(cleanedDescription);
      return parsed;
    } catch (error) {
      console.warn('Failed to parse insight description as JSON:', error);
      // If not JSON, return as plain text (also clean backticks)
      const cleanedText = description.replace(/```json\s*/g, '').replace(/```\s*/g, '').replace(/`/g, '').trim();
      return { content: cleanedText };
    }
  };

  const renderInsightContent = (insight: AIInsight) => {
    const parsed = parseInsightDescription(insight.description);
    
    if (typeof parsed === 'object' && parsed.overall_assessment) {
      // This is a structured meeting summary
      return (
        <div className="space-y-3">
          <div>
            <span className="font-medium text-gray-900">Overall Assessment: </span>
            <span className={`inline-block px-2 py-1 rounded text-xs font-medium ${
              parsed.overall_assessment === 'poor' ? 'bg-red-100 text-red-800' :
              parsed.overall_assessment === 'good' ? 'bg-green-100 text-green-800' :
              'bg-yellow-100 text-yellow-800'
            }`}>
              {parsed.overall_assessment}
            </span>
          </div>
          
          {parsed.key_highlights && parsed.key_highlights.length > 0 && (
            <div>
              <span className="font-medium text-gray-900">Key Highlights:</span>
              <ul className="mt-1 list-disc list-inside text-sm text-gray-600 space-y-1">
                {parsed.key_highlights.map((highlight: string, index: number) => (
                  <li key={index}>{highlight}</li>
                ))}
              </ul>
            </div>
          )}
          
          {parsed.areas_of_concern && parsed.areas_of_concern.length > 0 && (
            <div>
              <span className="font-medium text-gray-900">Areas of Concern:</span>
              <ul className="mt-1 list-disc list-inside text-sm text-gray-600 space-y-1">
                {parsed.areas_of_concern.map((concern: string, index: number) => (
                  <li key={index}>{concern}</li>
                ))}
              </ul>
            </div>
          )}
          
          {parsed.recommendations && parsed.recommendations.length > 0 && (
            <div>
              <span className="font-medium text-gray-900">Recommendations:</span>
              <ul className="mt-1 list-disc list-inside text-sm text-gray-600 space-y-1">
                {parsed.recommendations.map((rec: string, index: number) => (
                  <li key={index}>{rec}</li>
                ))}
              </ul>
            </div>
          )}
          
          {parsed.communication_quality && (
            <div>
              <span className="font-medium text-gray-900">Communication Quality: </span>
              <span className="text-sm text-gray-600">{parsed.communication_quality}</span>
            </div>
          )}
          
          {parsed.engagement_level && (
            <div>
              <span className="font-medium text-gray-900">Engagement Level: </span>
              <span className="text-sm text-gray-600">{parsed.engagement_level}</span>
            </div>
          )}
        </div>
      );
    } else {
      // Plain text or simple content
      return (
        <p className="text-sm text-gray-600">
          {parsed.content || insight.description}
        </p>
      );
    }
  };

  const getInsightIcon = (type: string) => {
    switch (type) {
      case 'summary':
        return <FileText className="h-4 w-4" />;
      case 'key_point':
        return <CheckCircle className="h-4 w-4" />;
      case 'concern':
        return <AlertCircle className="h-4 w-4" />;
      case 'action_item':
        return <XCircle className="h-4 w-4" />;
      default:
        return <Brain className="h-4 w-4" />;
    }
  };

  const getInsightColor = (type: string) => {
    switch (type) {
      case 'summary':
        return 'bg-blue-100 text-blue-800';
      case 'key_point':
        return 'bg-green-100 text-green-800';
      case 'concern':
        return 'bg-yellow-100 text-yellow-800';
      case 'action_item':
        return 'bg-red-100 text-red-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  const tabs = [
    { id: 'overview', label: 'Overview', icon: FileText },
    { id: 'transcript', label: 'Transcript', icon: Users },
    { id: 'insights', label: 'AI Insights', icon: Brain },
    { id: 'download', label: 'Download', icon: Download },
  ];

  return (
    <div className="space-y-6">
      {/* Session Header */}
      <div className="card">
        <div className="flex justify-between items-start">
          <div className="flex-1">
            <h3 className="text-xl font-semibold text-gray-900">
              {session.title || `Session ${session.interview_id}`}
            </h3>
            <p className="text-gray-600 mt-1">
              {session.description || 'No description available'}
            </p>
            <div className="flex items-center space-x-4 mt-3 text-sm text-gray-500">
              <span className="flex items-center">
                <Calendar className="h-4 w-4 mr-1" />
                {session.started_at 
                  ? format(new Date(session.started_at), 'PPP p')
                  : 'Not started'
                }
              </span>
              {session.started_at && session.ended_at && (
                <span className="flex items-center">
                  <Clock className="h-4 w-4 mr-1" />
                  {Math.round((new Date(session.ended_at).getTime() - new Date(session.started_at).getTime()) / (1000 * 60))} minutes
                </span>
              )}
              <span className="flex items-center">
                <Bot className="h-4 w-4 mr-1" />
                {session.interview_id}
              </span>
            </div>
          </div>
          <div className="flex space-x-2">
            <button
              onClick={downloadReportPDF}
              className="btn-secondary flex items-center"
            >
              <Download className="h-4 w-4 mr-2" />
              Download PDF Report
            </button>
            <button
              onClick={generateSummary}
              disabled={isGeneratingSummary}
              className="btn-primary flex items-center"
            >
              {isGeneratingSummary ? (
                <Loader className="h-4 w-4 mr-2 animate-spin" />
              ) : (
                <Brain className="h-4 w-4 mr-2" />
              )}
              {isGeneratingSummary ? 'Generating...' : 'Generate AI Summary'}
            </button>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="border-b border-gray-200">
        <nav className="-mb-px flex space-x-8">
          {tabs.map((tab) => {
            const Icon = tab.icon;
            const isActive = activeTab === tab.id;
            return (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id as any)}
                className={`
                  flex items-center py-2 px-1 border-b-2 font-medium text-sm transition-colors
                  ${isActive
                    ? 'border-primary-500 text-primary-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                  }
                `}
              >
                <Icon className="h-4 w-4 mr-2" />
                {tab.label}
              </button>
            );
          })}
        </nav>
      </div>

      {/* Tab Content */}
      <div className="space-y-6">
        {activeTab === 'overview' && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Session Stats */}
            <div className="card">
              <h4 className="text-lg font-semibold text-gray-900 mb-4">Session Statistics</h4>
              <div className="space-y-3">
                <div className="flex justify-between">
                  <span className="text-gray-600">Status:</span>
                  <span className={`px-2 py-1 rounded text-xs font-medium ${session.status === 'completed' ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800'}`}>
                    {session.status}
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">Transcript Segments:</span>
                  <span className="font-medium">{(transcripts as any)?.transcripts?.length || 0}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">AI Insights:</span>
                  <span className="font-medium">{(insights as any)?.insights?.length || 0}</span>
                </div>
              </div>
            </div>

            {/* Recent Insights Preview */}
            <div className="card">
              <h4 className="text-lg font-semibold text-gray-900 mb-4">Key Insights Preview</h4>
              {insightsLoading ? (
                <LoadingSpinner size="sm" />
              ) : insightsError ? (
                <p className="text-red-600 text-sm">Failed to load insights</p>
              ) : (insights as any)?.insights?.length > 0 ? (
                <div className="space-y-3">
                  {(insights as any).insights.slice(0, 3).map((insight: AIInsight) => {
                    const parsedInsight = parseInsightDescription(insight.description);
                    const isStructured = typeof parsedInsight === 'object' && parsedInsight.overall_assessment;
                    
                    return (
                      <div key={insight.id} className="flex items-start space-x-3">
                        <div className={`p-1 rounded ${getInsightColor(insight.type)}`}>
                          {getInsightIcon(insight.type)}
                        </div>
                        <div className="flex-1 min-w-0">
                          <p className="text-sm font-medium text-gray-900 truncate">
                            {insight.title}
                          </p>
                          <p className="text-sm text-gray-600 truncate">
                            {isStructured 
                              ? `Assessment: ${parsedInsight.overall_assessment} - ${parsedInsight.key_highlights?.[0] || 'Analysis available'}`
                              : (parsedInsight.content || insight.description).substring(0, 100)
                            }...
                          </p>
                          <div className="mt-1 text-xs text-gray-500">
                            {insight.category && (
                              <span className="mr-2">
                                {insight.category.replace('_', ' ')}
                              </span>
                            )}
                            <span>
                              {Math.round(insight.confidence * 100)}% confidence
                            </span>
                          </div>
                        </div>
                      </div>
                    );
                  })}
                  <button
                    onClick={() => setActiveTab('insights')}
                    className="text-primary-600 hover:text-primary-700 text-sm font-medium"
                  >
                    View all insights →
                  </button>
                </div>
              ) : (
                <p className="text-gray-500 text-sm">No insights generated yet</p>
              )}
            </div>
          </div>
        )}

        {activeTab === 'transcript' && (
          <div className="card">
            <h4 className="text-lg font-semibold text-gray-900 mb-4">Full Transcript</h4>
            {transcriptsLoading ? (
              <LoadingSpinner size="lg" />
            ) : transcriptsError ? (
              <ErrorMessage
                title="Failed to load transcript"
                message="There was an error loading the transcript data."
              />
            ) : (transcripts as any)?.transcripts?.length > 0 ? (
              <div className="space-y-4 max-h-96 overflow-y-auto">
                {[...(transcripts as any).transcripts]
                  .sort((a: TranscriptSegment, b: TranscriptSegment) => a.sequence_number - b.sequence_number)
                  .map((segment: TranscriptSegment) => (
                    <div key={segment.id} className="flex space-x-4 p-3 bg-gray-50 rounded-lg">
                      <div className="flex-shrink-0">
                        <div className="w-8 h-8 bg-primary-100 rounded-full flex items-center justify-center">
                          <span className="text-xs font-medium text-primary-700">
                            {segment.speaker_name?.charAt(0) || segment.speaker_email?.charAt(0) || '?'}
                          </span>
                        </div>
                      </div>
                      <div className="flex-1">
                        <div className="flex items-center space-x-2 mb-1">
                          <span className="text-sm font-medium text-gray-900">
                            {segment.speaker_name || segment.speaker_email || 'Unknown Speaker'}
                          </span>
                          <span className="text-xs text-gray-500">
                            {segment.start_time_ms 
                              ? formatDuration(segment.start_time_ms)
                              : format(new Date(segment.created_at), 'HH:mm:ss')
                            }
                          </span>
                        </div>
                        <p className="text-sm text-gray-700">{segment.content}</p>
                      </div>
                    </div>
                  ))}
              </div>
            ) : (
              <div className="text-center py-8">
                <Users className="mx-auto h-12 w-12 text-gray-400" />
                <h3 className="mt-4 text-lg font-medium text-gray-900">No transcript available</h3>
                <p className="mt-2 text-sm text-gray-500">
                  The transcript will appear here once the session has been recorded.
                </p>
              </div>
            )}
          </div>
        )}

        {activeTab === 'insights' && (
          <div className="card">
            <div className="flex items-center justify-between mb-4">
              <h4 className="text-lg font-semibold text-gray-900">AI Insights & Analysis</h4>
              {(insights as any)?.insights?.length > 0 && (
                <button
                  onClick={() => setIsInsightsModalOpen(true)}
                  className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                >
                  View All Insights
                </button>
              )}
            </div>
            {insightsLoading ? (
              <LoadingSpinner size="lg" />
            ) : insightsError ? (
              <ErrorMessage
                title="Failed to load insights"
                message="There was an error loading the AI insights data."
              />
            ) : (insights as any)?.insights?.length > 0 ? (
              <div className="space-y-4">
                {(insights as any).insights.slice(0, 3).map((insight: AIInsight) => (
                  <div key={insight.id} className="border border-gray-200 rounded-lg p-4 cursor-pointer hover:bg-gray-50" onClick={() => setIsInsightsModalOpen(true)}>
                    <div className="flex items-start justify-between">
                      <div className="flex items-start space-x-3">
                        <div className={`p-2 rounded-lg ${getInsightColor(insight.type)}`}>
                          {getInsightIcon(insight.type)}
                        </div>
                        <div className="flex-1">
                          <h5 className="text-base font-medium text-gray-900">
                            {insight.title}
                          </h5>
                          <div className="mt-2">
                            {renderInsightContent(insight)}
                          </div>
                          <div className="mt-3 flex items-center space-x-4 text-xs text-gray-500">
                            <span>Confidence: {Math.round(insight.confidence * 100)}%</span>
                            <span>{format(new Date(insight.timestamp), 'MMM d, yyyy HH:mm')}</span>
                            {insight.category && (
                              <span className="px-2 py-1 bg-gray-100 rounded text-gray-700">
                                {insight.category.replace('_', ' ')}
                              </span>
                            )}
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                ))}
                {(insights as any).insights.length > 3 && (
                  <div className="text-center">
                    <button
                      onClick={() => setIsInsightsModalOpen(true)}
                      className="text-sm text-blue-600 hover:text-blue-800 font-medium"
                    >
                      View all {(insights as any).insights.length} insights
                    </button>
                  </div>
                )}
              </div>
            ) : (
              <div className="text-center py-8">
                <Brain className="mx-auto h-12 w-12 text-gray-400" />
                <h3 className="mt-4 text-lg font-medium text-gray-900">No insights available</h3>
                <p className="mt-2 text-sm text-gray-500">
                  AI insights will be generated once the session has sufficient content.
                </p>
                <button
                  onClick={generateSummary}
                  disabled={isGeneratingSummary}
                  className="btn-primary mt-4 inline-flex items-center"
                >
                  {isGeneratingSummary ? (
                    <Loader className="h-4 w-4 mr-2 animate-spin" />
                  ) : (
                    <Brain className="h-4 w-4 mr-2" />
                  )}
                  {isGeneratingSummary ? 'Generating...' : 'Generate Insights'}
                </button>
              </div>
            )}
          </div>
        )}

        {activeTab === 'download' && (
          <div className="card">
            <h4 className="text-lg font-semibold text-gray-900 mb-4">Download Options</h4>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              <div className="border border-gray-200 rounded-lg p-4">
                <div className="flex items-center space-x-3 mb-3">
                  <FileText className="h-8 w-8 text-red-600" />
                  <div>
                    <h5 className="font-medium text-gray-900">PDF Report</h5>
                    <p className="text-sm text-gray-600">Professional formatted PDF report</p>
                  </div>
                </div>
                <button
                  onClick={downloadReportPDF}
                  className="btn-primary w-full"
                >
                  Download as PDF
                </button>
              </div>

              <div className="border border-gray-200 rounded-lg p-4">
                <div className="flex items-center space-x-3 mb-3">
                  <FileText className="h-8 w-8 text-blue-600" />
                  <div>
                    <h5 className="font-medium text-gray-900">HTML Report</h5>
                    <p className="text-sm text-gray-600">Web page format for viewing in browser</p>
                  </div>
                </div>
                <button
                  onClick={downloadReportHTML}
                  className="btn-secondary w-full"
                >
                  Download as HTML
                </button>
              </div>

              <div className="border border-gray-200 rounded-lg p-4">
                <div className="flex items-center space-x-3 mb-3">
                  <Download className="h-8 w-8 text-green-600" />
                  <div>
                    <h5 className="font-medium text-gray-900">Raw Data</h5>
                    <p className="text-sm text-gray-600">Structured data in JSON format</p>
                  </div>
                </div>
                <button
                  onClick={downloadReportJSON}
                  className="btn-secondary w-full"
                >
                  Download as JSON
                </button>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Insights Modal */}
      <InsightsModal
        isOpen={isInsightsModalOpen}
        onClose={() => setIsInsightsModalOpen(false)}
        insights={(insights as any)?.insights || []}
        sessionId={session.id}
      />
    </div>
  );
};
