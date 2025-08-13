import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Link } from 'react-router-dom';
import { useAuth } from '../../hooks';
import { Button, Input, Card, CardContent } from '../ui';
import { MFAVerification } from './MFAVerification';

const loginSchema = z.object({
  email: z.string().email('Invalid email address'),
  password: z.string().min(1, 'Password is required'),
});

type LoginFormData = z.infer<typeof loginSchema>;

export const LoginForm: React.FC = () => {
  const { login } = useAuth();
  const [mfaToken, setMfaToken] = useState<string | null>(null);
  const [userEmail, setUserEmail] = useState<string>('');
  
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (data: LoginFormData) => {
    try {
      const response = await login(data);
      
      if (response.requires_mfa && response.mfa_token) {
        setMfaToken(response.mfa_token);
        setUserEmail(data.email);
      }
    } catch (error) {
      console.error('Login error:', error);
    }
  };

  if (mfaToken) {
    return <MFAVerification mfaToken={mfaToken} email={userEmail} />;
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div>
          <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
            Sign in to your account
          </h2>
        </div>
        
        <Card>
          <CardContent className="py-8">
            <form className="space-y-6" onSubmit={handleSubmit(onSubmit)}>
              <Input
                label="Email address"
                type="email"
                autoComplete="email"
                {...register('email')}
                error={errors.email?.message}
              />

              <Input
                label="Password"
                type="password"
                autoComplete="current-password"
                {...register('password')}
                error={errors.password?.message}
              />

              <Button
                type="submit"
                className="w-full"
                loading={isSubmitting}
              >
                Sign in
              </Button>

              <div className="flex items-center justify-between text-sm">
                <Link
                  to="/register"
                  className="text-blue-600 hover:text-blue-500"
                >
                  Don't have an account? Sign up
                </Link>
                <Link
                  to="/forgot-password"
                  className="text-blue-600 hover:text-blue-500"
                >
                  Forgot password?
                </Link>
              </div>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};