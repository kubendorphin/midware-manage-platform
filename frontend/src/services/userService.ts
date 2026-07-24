import apiClient from './api';
import type {
  User,
  CreateUserRequest,
  UpdateUserRequest,
  ApiResponse,
} from '../types/api';
import { API_ENDPOINTS } from '../utils/constants';

export const userService = {
  list: async (): Promise<User[]> => {
    const response = await apiClient.get<ApiResponse<User[]>>(
      API_ENDPOINTS.USERS.LIST
    );
    return response.data.data;
  },

  create: async (data: CreateUserRequest): Promise<User> => {
    const response = await apiClient.post<ApiResponse<User>>(
      API_ENDPOINTS.USERS.CREATE,
      data
    );
    return response.data.data;
  },

  get: async (id: number): Promise<User> => {
    const response = await apiClient.get<ApiResponse<User>>(
      API_ENDPOINTS.USERS.GET(id)
    );
    return response.data.data;
  },

  update: async (id: number, data: UpdateUserRequest): Promise<User> => {
    const response = await apiClient.put<ApiResponse<User>>(
      API_ENDPOINTS.USERS.UPDATE(id),
      data
    );
    return response.data.data;
  },

  delete: async (id: number): Promise<void> => {
    await apiClient.delete(API_ENDPOINTS.USERS.DELETE(id));
  },

  getPermissions: async (id: number): Promise<string[]> => {
    const response = await apiClient.get<ApiResponse<string[]>>(
      API_ENDPOINTS.USERS.PERMISSIONS(id)
    );
    return response.data.data;
  },

  setPermissions: async (id: number, permissions: string[]): Promise<void> => {
    await apiClient.put(API_ENDPOINTS.USERS.PERMISSIONS(id), { permissions });
  },
};
