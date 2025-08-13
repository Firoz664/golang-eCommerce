export interface APIResponse<T = any> {
  data?: T;
  message: string;
  success: boolean;
}

export interface APIError {
  error: string;
  message: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}