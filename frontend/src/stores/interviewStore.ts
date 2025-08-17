import { create } from 'zustand';
import type { TranscriptData, AIInsightData } from '../services/websocket';

export interface InterviewSession {
  id: string;
  candidate_name: string;
  candidate_email: string;
  position: string;
  status: string;
  meeting_url: string;
  scheduled_at: string;
  created_at: string;
  bot_id?: string;
  bot_status?: string;
}

export interface InterviewState {
  // Current session
  currentSession: InterviewSession | null;
  
  // Real-time data
  transcripts: TranscriptData[];
  insights: AIInsightData[];
  
  // Connection status
  isConnected: boolean;
  connectionStatus: string;
  
  // UI state
  isRecording: boolean;
  showInsights: boolean;
  activeTab: string;
  
  // Actions
  setCurrentSession: (session: InterviewSession | null) => void;
  addTranscript: (transcript: TranscriptData) => void;
  updateTranscript: (transcriptId: string, updates: Partial<TranscriptData>) => void;
  addInsight: (insight: AIInsightData) => void;
  setInsights: (insights: AIInsightData[]) => void;
  setConnectionStatus: (status: string, connected: boolean) => void;
  setRecording: (recording: boolean) => void;
  setShowInsights: (show: boolean) => void;
  setActiveTab: (tab: string) => void;
  clearSession: () => void;
}

export const useInterviewStore = create<InterviewState>((set) => ({
  currentSession: null,
  transcripts: [],
  insights: [],
  isConnected: false,
  connectionStatus: 'disconnected',
  isRecording: false,
  showInsights: true,
  activeTab: 'live',

  setCurrentSession: (session) => set({ currentSession: session }),

  addTranscript: (transcript) => set((state) => {
    console.log('[Store] Adding transcript:', {
      speaker: transcript.speaker,
      text: (transcript.text || transcript.content || '').substring(0, 50) + '...',
      is_final: transcript.is_final,
      transcript_id: transcript.transcript_id,
      id: transcript.id,
      sequence_number: transcript.sequence_number
    });

    // Check for exact duplicates first (same content and speaker)
    const exactDuplicateIndex = state.transcripts.findIndex(
      t => t.speaker === transcript.speaker && 
           (t.text || t.content) === (transcript.text || transcript.content) &&
           t.is_final === transcript.is_final
    );

    if (exactDuplicateIndex !== -1) {
      console.log('[Store] Ignoring exact duplicate transcript');
      return state; // Don't add duplicates
    }

    // For final transcripts, check if we need to replace a partial one
    if (transcript.is_final) {
      // Look for partial transcripts from the same speaker that should be replaced
      // Use more sophisticated matching: similar content OR recent timing
      const partialIndex = state.transcripts.findIndex(t => {
        if (t.is_final || t.speaker !== transcript.speaker) return false;
        
        const transcriptText = (transcript.text || transcript.content || '').toLowerCase().trim();
        const existingText = (t.text || t.content || '').toLowerCase().trim();
        
        // Check if texts are similar (final might be longer/refined version of partial)
        const isSimilarContent = transcriptText.includes(existingText) || 
                                existingText.includes(transcriptText) ||
                                (transcriptText.length > 10 && existingText.length > 10 && 
                                 transcriptText.substring(0, 20) === existingText.substring(0, 20));
        
        // Check timing (within 15 seconds)
        const isRecentTiming = Math.abs(new Date(t.timestamp).getTime() - new Date(transcript.timestamp).getTime()) < 15000;
        
        return isSimilarContent || isRecentTiming;
      });

      if (partialIndex !== -1) {
        console.log('[Store] Replacing partial transcript with final version');
        const newTranscripts = [...state.transcripts];
        newTranscripts[partialIndex] = transcript;
        return { transcripts: newTranscripts };
      }

      // Also check if there's already a final transcript that's very similar
      const similarFinalIndex = state.transcripts.findIndex(t => {
        if (!t.is_final || t.speaker !== transcript.speaker) return false;
        
        const transcriptText = (transcript.text || transcript.content || '').toLowerCase().trim();
        const existingText = (t.text || t.content || '').toLowerCase().trim();
        
        // Check for high similarity in content
        return transcriptText === existingText || 
               (transcriptText.length > 10 && existingText.length > 10 && 
                transcriptText.includes(existingText.substring(0, Math.min(existingText.length, 30))));
      });

      if (similarFinalIndex !== -1) {
        console.log('[Store] Ignoring duplicate final transcript');
        return state; // Don't add duplicate finals
      }
    }

    // For partial transcripts, check if we should update an existing partial
    if (!transcript.is_final) {
      const existingPartialIndex = state.transcripts.findIndex(t => {
        if (t.is_final || t.speaker !== transcript.speaker) return false;
        
        // For partials, use tighter timing window and check if it's an update
        const timeDiff = Math.abs(new Date(t.timestamp).getTime() - new Date(transcript.timestamp).getTime());
        return timeDiff < 5000; // Within 5 seconds for partial updates
      });

      if (existingPartialIndex !== -1) {
        const existingText = (state.transcripts[existingPartialIndex].text || state.transcripts[existingPartialIndex].content || '');
        const newText = (transcript.text || transcript.content || '');
        
        // Only update if the new text is longer (more complete)
        if (newText.length > existingText.length) {
          console.log('[Store] Updating existing partial transcript with more complete version');
          const newTranscripts = [...state.transcripts];
          newTranscripts[existingPartialIndex] = transcript;
          return { transcripts: newTranscripts };
        } else {
          console.log('[Store] Ignoring partial transcript - existing is more complete');
          return state;
        }
      }
    }

    // Add as new transcript
    console.log('[Store] Adding new transcript');
    return { transcripts: [...state.transcripts, transcript] };
  }),

  updateTranscript: (transcriptId, updates) => set((state) => ({
    transcripts: state.transcripts.map(t => 
      t.id === transcriptId ? { ...t, ...updates } : t
    )
  })),

  addInsight: (insight) => set((state) => {
    // Check for duplicates based on title and type
    const isDuplicate = state.insights.some(existing => {
      const titleMatch = existing.title.toLowerCase() === insight.title.toLowerCase();
      const typeMatch = existing.type === insight.type;
      const timeMatch = Math.abs(new Date(existing.timestamp).getTime() - new Date(insight.timestamp).getTime()) < 30000; // Within 30 seconds
      
      return titleMatch && typeMatch && timeMatch;
    });

    if (isDuplicate) {
      console.log('[Store] Ignoring duplicate insight:', insight.title);
      return state;
    }

    console.log('[Store] Adding new insight:', insight.title);
    return { insights: [insight, ...state.insights] };
  }),

  setInsights: (insights) => set({ insights }),

  setConnectionStatus: (status, connected) => set({ 
    connectionStatus: status, 
    isConnected: connected 
  }),

  setRecording: (recording) => set({ isRecording: recording }),

  setShowInsights: (show) => set({ showInsights: show }),

  setActiveTab: (tab) => set({ activeTab: tab }),

  clearSession: () => set({
    currentSession: null,
    transcripts: [],
    insights: [],
    isConnected: false,
    connectionStatus: 'disconnected',
    isRecording: false,
    activeTab: 'live'
  })
}));
