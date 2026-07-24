import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User } from '../types/api';
import { TOKEN_KEY } from '../utils/constants';

interface AuthState {
  user: User | null;
  token: string | null;
  permissions: string[];
  setAuth: (user: User, token: string, permissions: string[]) => void;
  logout: () => void;
  hasPermission: (permission: string) => boolean;
  isAdmin: () => boolean;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      permissions: [],

      setAuth: (user, token, permissions) => {
        localStorage.setItem(TOKEN_KEY, token);
        set({ user, token, permissions });
      },

      logout: () => {
        localStorage.removeItem(TOKEN_KEY);
        set({ user: null, token: null, permissions: [] });
      },

      hasPermission: (permission) => {
        const state = get();
        if (state.user?.role === 'admin') return true;
        return state.permissions.includes(permission);
      },

      isAdmin: () => {
        const state = get();
        return state.user?.role === 'admin';
      },
    }),
    {
      name: 'auth-storage',
    }
  )
);
