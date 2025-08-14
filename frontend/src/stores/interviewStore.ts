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
    // Check if this is an update to existing partial transcript
    const existingIndex = state.transcripts.findIndex(
      t => t.speaker === transcript.speaker && 
           !t.is_final && 
           Math.abs(new Date(t.timestamp).getTime() - new Date(transcript.timestamp).getTime()) < 5000
    );

    if (existingIndex !== -1 && !transcript.is_final) {
      // Update existing partial transcript
      const newTranscripts = [...state.transcripts];
      newTranscripts[existingIndex] = transcript;
      return { transcripts: newTranscripts };
    } else {
      // Add new transcript
      return { transcripts: [...state.transcripts, transcript] };
    }
  }),

  updateTranscript: (transcriptId, updates) => set((state) => ({
    transcripts: state.transcripts.map(t => 
      t.id === transcriptId ? { ...t, ...updates } : t
    )
  })),

  addInsight: (insight) => set((state) => ({
    insights: [insight, ...state.insights]
  })),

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
