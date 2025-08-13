import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useNavigate } from 'react-router-dom';
import { authService } from '../../services';
import { Button, Input, Card, CardContent } from '../ui';
import toast from 'react-hot-toast';

const mfaSchema = z.object({
  code: z.string().min(1, 'Code is required'),
});

type MFAFormData = z.infer<typeof mfaSchema>;

interface MFAVerificationProps {
  mfaToken: string;
  email: string;
}

export const MFAVerification: React.FC<MFAVerificationProps> = ({
  mfaToken,
  email,
}) => {
  const navigate = useNavigate();
  const [useBackupCode, setUseBackupCode] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  
  const {
    register,
    handleSubmit,
    formState: { errors },
    setValue,
  } = useForm<MFAFormData>({
    resolver: zodResolver(mfaSchema),
  });


  const onSubmit = async (data: MFAFormData) => {
    setIsSubmitting(true);
    try {
      const response = await authService.mfaLogin({
        mfa_token: mfaToken,
        code: useBackupCode ? '' : data.code,
        backup_code: useBackupCode ? data.code : '',
      });

      localStorage.setItem('access_token', response.access_token);
      localStorage.setItem('refresh_token', response.refresh_token);
      localStorage.setItem('user', JSON.stringify(response.user));
      
      toast.success('Login successful');
      navigate('/dashboard');
    } catch (error: any) {
      console.error('MFA verification error:', error);
      toast.error(error.response?.data?.message || 'Verification failed');
    } finally {
      setIsSubmitting(false);
    }
  };

  const toggleBackupCode = () => {
    setUseBackupCode(!useBackupCode);
    setValue('code', '');
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div>
          <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
            Two-Factor Authentication
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            {useBackupCode 
              ? 'Enter one of your backup codes'
              : 'Enter the 6-digit code from your authenticator app'
            }
          </p>
          <p className="mt-1 text-center text-sm text-gray-600">
            Account: <span className="font-medium">{email}</span>
          </p>
        </div>
        
        <Card>
          <CardContent className="py-8">
            <form className="space-y-6" onSubmit={handleSubmit(onSubmit)}>
              <Input
                label={useBackupCode ? 'Backup Code' : 'Authenticator Code'}
                type="text"
                placeholder={useBackupCode ? 'Enter backup code' : 'Enter 6-digit code'}
                maxLength={useBackupCode ? 10 : 6}
                className={useBackupCode ? 'text-center' : 'text-center text-2xl tracking-widest'}
                {...register('code')}
                error={errors.code?.message}
              />

              <Button
                type="submit"
                className="w-full"
                loading={isSubmitting}
              >
                Verify
              </Button>

              <div className="text-center">
                <button
                  type="button"
                  onClick={toggleBackupCode}
                  className="text-sm text-blue-600 hover:text-blue-500"
                >
                  {useBackupCode 
                    ? 'Use authenticator code instead' 
                    : 'Use backup code instead'
                  }
                </button>
              </div>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};