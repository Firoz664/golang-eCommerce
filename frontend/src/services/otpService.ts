import api from './api';
import type {
  SendOTPRequest,
  VerifyOTPRequest,
  OTPResponse,
} from '../types';

export const otpService = {
  async sendOTP(data: SendOTPRequest): Promise<OTPResponse> {
    const response = await api.post('/otp/send', data);
    return response.data.data;
  },

  async verifyOTP(data: VerifyOTPRequest): Promise<{ message: string; verified: boolean }> {
    const response = await api.post('/otp/verify', data);
    return response.data.data;
  },

  async resendOTP(data: { email: string; type: string }): Promise<OTPResponse> {
    const response = await api.post('/otp/resend', data);
    return response.data.data;
  },
};