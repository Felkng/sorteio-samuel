import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import {
  getMe,
  getStoredToken,
  loginUser,
  registerUser,
  setStoredToken,
} from '../services/api';

const USER_STORAGE_KEY = 'sorteio_samuel_user';

const AuthContext = createContext({
  user: null,
  token: '',
  loading: false,
  isAuthenticated: false,
  login: async () => {},
  register: async () => {},
  logout: () => {},
  setUser: () => {},
  refreshUser: async () => {},
});

function getInitialUser() {
  if (typeof window === 'undefined') return null;
  try {
    const raw = window.localStorage.getItem(USER_STORAGE_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function saveUser(u) {
  if (typeof window === 'undefined') return;
  try {
    if (u) {
      window.localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(u));
    } else {
      window.localStorage.removeItem(USER_STORAGE_KEY);
    }
  } catch {
    // ignore storage errors
  }
}

export function AuthProvider({ children, initialUser = undefined }) {
  const [token, setToken] = useState(() => (initialUser !== undefined ? (initialUser ? 'mock-token' : '') : getStoredToken()));
  const [user, setUserState] = useState(() => (initialUser !== undefined ? initialUser : getInitialUser()));
  const [loading, setLoading] = useState(false);

  const setUser = useCallback((nextUser) => {
    setUserState(nextUser);
    saveUser(nextUser);
  }, []);

  const logout = useCallback(() => {
    setToken('');
    setStoredToken('');
    setUser(null);
  }, [setUser]);

  const refreshUser = useCallback(async () => {
    if (!getStoredToken()) return null;
    setLoading(true);
    try {
      const data = await getMe();
      setUser(data.user);
      return data;
    } catch {
      logout();
      return null;
    } finally {
      setLoading(false);
    }
  }, [logout, setUser]);

  useEffect(() => {
    if (initialUser !== undefined) return;
    if (token && !user) {
      refreshUser();
    }
  }, [initialUser, token, user, refreshUser]);

  const login = useCallback(async ({ identifier, password }) => {
    const data = await loginUser({ identifier, password });
    setStoredToken(data.token);
    setToken(data.token);
    setUser(data.user);
    return data;
  }, [setUser]);

  const register = useCallback(async (payload) => {
    const data = await registerUser(payload);
    setStoredToken(data.token);
    setToken(data.token);
    setUser(data.user);
    return data;
  }, [setUser]);

  const value = useMemo(
    () => ({
      user,
      token,
      loading,
      isAuthenticated: Boolean(token && user),
      login,
      register,
      logout,
      setUser,
      refreshUser,
    }),
    [user, token, loading, login, register, logout, setUser, refreshUser]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  return useContext(AuthContext);
}
