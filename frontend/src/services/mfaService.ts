import api from './api';
import type {
  MFASetupRequest,
  MFASetupResponse,
  MFAVerifySetupRequest,
  MFAStatus,
  RegenerateBackupCodesResponse,
} from '../types';

export const mfaService = {
  async setupMFA(data: MFASetupRequest): Promise<MFASetupResponse> {
    const response = await api.post('/mfa/setup', data);
    return response.data.data;
  },

  async verifySetup(data: MFAVerifySetupRequest): Promise<{ message: string }> {
    const response = await api.post('/mfa/verify-setup', data);
    return response.data.data;
  },

  async getStatus(): Promise<MFAStatus> {
    const response = await api.get('/mfa/status');
    return response.data.data;
  },

  async disable(): Promise<{ message: string }> {
    const response = await api.delete('/mfa/disable');
    return response.data.data;
  },

  async regenerateBackupCodes(): Promise<RegenerateBackupCodesResponse> {
    const response = await api.post('/mfa/backup-codes/regenerate');
    return response.data.data;
  },

  async getBackupCodes(): Promise<{ backup_codes: string[] }> {
    const response = await api.get('/mfa/backup-codes');
    return response.data.data;
  },
};