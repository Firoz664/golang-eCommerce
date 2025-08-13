export interface SendOTPRequest {
  email: string;
  type: 'email_verification' | 'password_reset' | '2fa';
}

export interface VerifyOTPRequest {
  email: string;
  code: string;
  type: 'email_verification' | 'password_reset' | '2fa';
}

export interface OTP {
  id: string;
  user_id?: string;
  email: string;
  code: string;
  type: 'email_verification' | 'password_reset' | '2fa';
  expires_at: string;
  is_verified: boolean;
  created_at: string;
}

export interface OTPResponse {
  message: string;
  expires_at: string;
}