import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { Session } from '../types';

const SESSION_KEY = 'shipbase-session';
const TOKEN_KEY = 'shipbase-token';

export function readSession(): Session | null {
  const raw = localStorage.getItem(SESSION_KEY);
  if (!raw) return null;

  try {
    return JSON.parse(raw) as Session;
  } catch {
    return null;
  }
}

const authSlice = createSlice({
  name: 'auth',
  initialState: { session: readSession() } as { session: Session | null },
  reducers: {
    setSession(state, action: PayloadAction<Session>) {
      state.session = action.payload;
      localStorage.setItem(SESSION_KEY, JSON.stringify(action.payload));
      localStorage.setItem(TOKEN_KEY, action.payload.token);
    },
    clearSession(state) {
      state.session = null;
      localStorage.removeItem(SESSION_KEY);
      localStorage.removeItem(TOKEN_KEY);
    },
  },
});

export const { setSession, clearSession } = authSlice.actions;
export default authSlice.reducer;
