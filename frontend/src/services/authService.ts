import apiClient from './api';
import type { LoginRequest, LoginResponse, ApiResponse } from '../types/api';
import { API_ENDPOINTS } from '../utils/constants';

export const authService = {
  login: async (credentials: LoginRequest): Promise<LoginResponse> => {
    const response = await apiClient.post<ApiResponse<LoginResponse>>(
      API_ENDPOINTS.AUTH.LOGIN,
      credentials
    );
    return response.data.data;
  },
};
