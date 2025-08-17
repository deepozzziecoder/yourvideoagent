import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiService } from '../services/api';

export function useInterviewSession(sessionId: string) {
  return useQuery({
    queryKey: ['interview', sessionId],
    queryFn: () => apiService.getInterviewSession(sessionId),
    enabled: !!sessionId,
    staleTime: 30000, // 30 seconds
  });
}

export function useInterviewSessions(limit = 20, offset = 0) {
  return useQuery({
    queryKey: ['interviews', limit, offset],
    queryFn: () => apiService.getInterviewSessions(limit, offset),
    staleTime: 60000, // 1 minute
  });
}

export function useCreateInterviewSession() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: apiService.createInterviewSession,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['interviews'] });
    },
  });
}

export function useSessionInsights(sessionId: string) {
  return useQuery({
    queryKey: ['insights', sessionId],
    queryFn: () => apiService.getSessionInsights(sessionId),
    enabled: !!sessionId,
    refetchInterval: 30000, // Refresh every 30 seconds
  });
}

export function useGenerateInterviewSummary(sessionId: string) {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: () => apiService.generateInterviewSummary(sessionId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['insights', sessionId] });
    },
  });
}

export function useStartRecallBot() {
  return useMutation({
    mutationFn: ({ sessionId, meetingUrl }: { sessionId: string; meetingUrl: string }) =>
      apiService.startRecallBot(sessionId, meetingUrl),
  });
}

export function useStopRecallBot() {
  return useMutation({
    mutationFn: (sessionId: string) => apiService.stopRecallBot(sessionId),
  });
}

export function useBotStatus(sessionId: string) {
  return useQuery({
    queryKey: ['bot-status', sessionId],
    queryFn: () => apiService.getBotStatus(sessionId),
    enabled: !!sessionId,
    refetchInterval: 10000, // Check every 10 seconds
  });
}

export function useSessionTranscripts(sessionId: string) {
  return useQuery({
    queryKey: ['transcripts', sessionId],
    queryFn: () => apiService.getSessionTranscripts(sessionId),
    enabled: !!sessionId,
    staleTime: 30000, // 30 seconds
  });
}

export function useInsightsByType(sessionId: string, type: string) {
  return useQuery({
    queryKey: ['insights', sessionId, type],
    queryFn: () => apiService.getInsightsByType(sessionId, type),
    enabled: !!sessionId && !!type,
    staleTime: 30000, // 30 seconds
  });
}
