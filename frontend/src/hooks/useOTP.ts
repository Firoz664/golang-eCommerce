import { useState } from 'react';
import { useMutation } from 'react-query';
import { otpService } from '../services';
import toast from 'react-hot-toast';

export const useOTP = () => {
  const [otpSent, setOtpSent] = useState(false);
  const [otpExpiry, setOtpExpiry] = useState<string | null>(null);

  const sendOTPMutation = useMutation(otpService.sendOTP, {
    onSuccess: (data) => {
      setOtpSent(true);
      setOtpExpiry(data.expires_at);
      toast.success('OTP sent successfully');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'Failed to send OTP');
    },
  });

  const verifyOTPMutation = useMutation(otpService.verifyOTP, {
    onSuccess: () => {
      toast.success('OTP verified successfully');
      setOtpSent(false);
      setOtpExpiry(null);
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'OTP verification failed');
    },
  });

  const resendOTPMutation = useMutation(otpService.resendOTP, {
    onSuccess: (data) => {
      setOtpExpiry(data.expires_at);
      toast.success('OTP resent successfully');
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.message || 'Failed to resend OTP');
    },
  });

  const resetOTPState = () => {
    setOtpSent(false);
    setOtpExpiry(null);
  };

  return {
    sendOTP: sendOTPMutation.mutate,
    verifyOTP: verifyOTPMutation.mutate,
    resendOTP: resendOTPMutation.mutate,
    resetOTPState,
    otpSent,
    otpExpiry,
    isSending: sendOTPMutation.isLoading,
    isVerifying: verifyOTPMutation.isLoading,
    isResending: resendOTPMutation.isLoading,
  };
};