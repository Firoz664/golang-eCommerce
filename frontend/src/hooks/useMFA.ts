import { useMutation, useQuery, useQueryClient } from 'react-query';
import { mfaService } from '../services';
import toast from 'react-hot-toast';

export const useMFA = () => {
  const queryClient = useQueryClient();
  
  const statusQuery = useQuery('mfa-status', mfaService.getStatus, {
    retry: false,
    refetchOnWindowFocus: false,
  });

  const setupMutation = useMutation(mfaService.setupMFA, {
    onSuccess: () => {
      toast.success('MFA setup initiated');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'MFA setup failed');
    },
  });

  const verifySetupMutation = useMutation(mfaService.verifySetup, {
    onSuccess: () => {
      toast.success('MFA setup completed successfully');
      queryClient.invalidateQueries('mfa-status');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'MFA verification failed');
    },
  });

  const disableMutation = useMutation(mfaService.disable, {
    onSuccess: () => {
      toast.success('MFA disabled successfully');
      queryClient.invalidateQueries('mfa-status');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'Failed to disable MFA');
    },
  });

  const regenerateBackupCodesMutation = useMutation(mfaService.regenerateBackupCodes, {
    onSuccess: () => {
      toast.success('Backup codes regenerated successfully');
      queryClient.invalidateQueries('mfa-status');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'Failed to regenerate backup codes');
    },
  });

  return {
    status: statusQuery.data,
    isLoading: statusQuery.isLoading,
    setupMFA: setupMutation.mutate,
    verifySetup: verifySetupMutation.mutate,
    disableMFA: disableMutation.mutate,
    regenerateBackupCodes: regenerateBackupCodesMutation.mutate,
    isSettingUp: setupMutation.isLoading,
    isVerifying: verifySetupMutation.isLoading,
    isDisabling: disableMutation.isLoading,
    isRegenerating: regenerateBackupCodesMutation.isLoading,
  };
};