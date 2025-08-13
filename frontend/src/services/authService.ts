import api from './api';
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  MFALoginRequest,
  RefreshTokenRequest,
  User,
} from '../types';

export const authService = {
  async login(credentials: LoginRequest): Promise<LoginResponse> {
    const response = await api.post('/auth/login', credentials);
    return response.data.data;
  },

  async register(data: RegisterRequest): Promise<User> {
    const response = await api.post('/auth/register', data);
    return response.data.data;
  },

  async mfaLogin(data: MFALoginRequest): Promise<LoginResponse> {
    const response = await api.post('/auth/mfa-login', data);
    return response.data.data;
  },

  async refreshToken(data: RefreshTokenRequest): Promise<{ access_token: string }> {
    const response = await api.post('/auth/refresh', data);
    return response.data.data;
  },

  async logout(): Promise<void> {
    await api.post('/auth/logout');
  },

  async getProfile(): Promise<User> {
    const response = await api.get('/auth/profile');
    return response.data.data;
  },

  async forgotPassword(data: { email: string }): Promise<void> {
    await api.post('/auth/forgot-password', data);
  },

  async resetPassword(data: { token: string; password: string }): Promise<void> {
    await api.post('/auth/reset-password', data);
  },

  async verifyEmail(data: { token: string }): Promise<void> {
    await api.post('/auth/verify-email', data);
  },
};