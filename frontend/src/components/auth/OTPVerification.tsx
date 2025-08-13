import React, { useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useOTP } from '../../hooks';
import { Button, Input, Card, CardContent } from '../ui';

const otpSchema = z.object({
  code: z.string().length(6, 'OTP must be 6 digits').regex(/^\d+$/, 'OTP must contain only numbers'),
});

type OTPFormData = z.infer<typeof otpSchema>;

interface OTPVerificationProps {
  email: string;
  type: 'email_verification' | 'password_reset' | '2fa';
  onVerified: () => void;
  title?: string;
  description?: string;
}

export const OTPVerification: React.FC<OTPVerificationProps> = ({
  email,
  type,
  onVerified,
  title = 'Enter verification code',
  description = 'Please enter the verification code sent to your email.',
}) => {
  const { sendOTP, verifyOTP, resendOTP, otpSent, otpExpiry, isSending, isVerifying, isResending } = useOTP();
  const [timeLeft, setTimeLeft] = useState<number>(0);
  
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<OTPFormData>({
    resolver: zodResolver(otpSchema),
  });

  useEffect(() => {
    if (!otpSent) {
      sendOTP({ email, type });
    }
  }, [sendOTP, email, type, otpSent]);

  useEffect(() => {
    if (otpExpiry) {
      const updateTimeLeft = () => {
        const now = new Date().getTime();
        const expiryTime = new Date(otpExpiry).getTime();
        const difference = Math.max(0, Math.floor((expiryTime - now) / 1000));
        setTimeLeft(difference);
      };

      updateTimeLeft();
      const interval = setInterval(updateTimeLeft, 1000);

      return () => clearInterval(interval);
    }
  }, [otpExpiry]);

  const onSubmit = async (data: OTPFormData) => {
    try {
      await verifyOTP({ email, code: data.code, type });
      onVerified();
    } catch (error) {
      console.error('OTP verification error:', error);
    }
  };

  const handleResendOTP = () => {
    resendOTP({ email, type });
  };

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div>
          <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
            {title}
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            {description}
          </p>
          <p className="mt-1 text-center text-sm text-gray-600">
            Code sent to: <span className="font-medium">{email}</span>
          </p>
        </div>
        
        <Card>
          <CardContent className="py-8">
            <form className="space-y-6" onSubmit={handleSubmit(onSubmit)}>
              <Input
                label="Verification Code"
                type="text"
                placeholder="Enter 6-digit code"
                maxLength={6}
                className="text-center text-2xl tracking-widest"
                {...register('code')}
                error={errors.code?.message}
              />

              {timeLeft > 0 && (
                <p className="text-center text-sm text-gray-600">
                  Code expires in: <span className="font-medium">{formatTime(timeLeft)}</span>
                </p>
              )}

              <Button
                type="submit"
                className="w-full"
                loading={isVerifying}
              >
                Verify Code
              </Button>

              <div className="text-center">
                <Button
                  type="button"
                  variant="outline"
                  onClick={handleResendOTP}
                  loading={isResending || isSending}
                  disabled={timeLeft > 0}
                >
                  Resend Code
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};