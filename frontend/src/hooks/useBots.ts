import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import botConfigurationService from '../services/botConfigurationService';
import type { BotConfiguration } from '../services/botConfigurationService';

export type { BotConfiguration } from '../services/botConfigurationService';

export function useBotConfigurations() {
  return useQuery({
    queryKey: ['bot-configurations'],
    queryFn: () => botConfigurationService.getBotConfigurations(),
    staleTime: 30000, // 30 seconds
  });
}

export function useBotConfiguration() {
  return useQuery({
    queryKey: ['bot-configuration'],
    queryFn: () => botConfigurationService.getBotConfiguration(),
    staleTime: 30000,
  });
}

export function useCreateBotConfiguration() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: BotConfiguration) => botConfigurationService.createBotConfiguration(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bot-configurations'] });
      queryClient.invalidateQueries({ queryKey: ['bot-configuration'] });
    },
  });
}

export function useUpdateBotConfiguration() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: BotConfiguration) => botConfigurationService.updateBotConfiguration(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bot-configurations'] });
      queryClient.invalidateQueries({ queryKey: ['bot-configuration'] });
    },
  });
}

export function useDeleteBotConfiguration() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (botId: string) => botConfigurationService.deleteBotConfiguration(botId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bot-configurations'] });
      queryClient.invalidateQueries({ queryKey: ['bot-configuration'] });
    },
  });
}

export function useTestBotConnection() {
  return useMutation({
    mutationFn: () => botConfigurationService.testConnection(),
  });
}

export function useBotEmailStats(days = 7) {
  return useQuery({
    queryKey: ['bot-email-stats', days],
    queryFn: () => botConfigurationService.getEmailStats(days),
    staleTime: 60000, // 1 minute
  });
}

export function useBotEmailLogs(limit = 50, offset = 0) {
  return useQuery({
    queryKey: ['bot-email-logs', limit, offset],
    queryFn: () => botConfigurationService.getEmailLogs(limit, offset),
    staleTime: 30000,
  });
}
