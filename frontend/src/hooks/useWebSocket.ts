import { useEffect, useRef } from 'react';
import { WebSocketService } from '../services/websocket';
import type { TranscriptData, AIInsightData } from '../services/websocket';
import { useInterviewStore } from '../stores/interviewStore';

export function useWebSocket(sessionId: string, token?: string) {
  const wsRef = useRef<WebSocketService | null>(null);
  const {
    addTranscript,
    addInsight,
    setConnectionStatus,
    setRecording
  } = useInterviewStore();

  useEffect(() => {
    if (!sessionId) return;

    // Create WebSocket service
    wsRef.current = new WebSocketService(sessionId, token);

    // Set up event handlers
    wsRef.current.on('connection_established', (data) => {
      console.log('[WebSocket Hook] Connected:', data);
      setConnectionStatus('connected', true);
    });

    wsRef.current.on('connection_closed', (data) => {
      console.log('[WebSocket Hook] Disconnected:', data);
      setConnectionStatus('disconnected', false);
    });

    wsRef.current.on('connection_error', (data) => {
      console.error('[WebSocket Hook] Error:', data);
      setConnectionStatus('error', false);
    });

    wsRef.current.on('transcript_partial', (data: TranscriptData) => {
      console.log('[WebSocket Hook] Partial transcript:', data);
      addTranscript(data);
    });

    wsRef.current.on('transcript_final', (data: TranscriptData) => {
      console.log('[WebSocket Hook] Final transcript:', data);
      addTranscript(data);
    });

    wsRef.current.on('ai_insight', (data: AIInsightData) => {
      console.log('[WebSocket Hook] AI insight:', data);
      addInsight(data);
    });

    wsRef.current.on('bot_status', (data) => {
      console.log('[WebSocket Hook] Bot status:', data);
      setRecording(data.status === 'in_meeting');
    });

    wsRef.current.on('session_update', (data) => {
      console.log('[WebSocket Hook] Session update:', data);
    });

    // Connect
    wsRef.current.connect().catch(error => {
      console.error('[WebSocket Hook] Connection failed:', error);
      setConnectionStatus('error', false);
    });

    // Cleanup on unmount
    return () => {
      if (wsRef.current) {
        wsRef.current.disconnect();
        wsRef.current = null;
      }
    };
  }, [sessionId, token, addTranscript, addInsight, setConnectionStatus, setRecording]);

  return {
    ws: wsRef.current,
    send: (type: string, data: any) => wsRef.current?.send(type, data),
    isConnected: wsRef.current?.isConnected() || false,
    connectionState: wsRef.current?.getConnectionState() || 'disconnected'
  };
}
