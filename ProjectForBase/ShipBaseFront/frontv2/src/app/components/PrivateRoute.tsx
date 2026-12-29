import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';
import { useSession } from '../store/hooks';
import type { Role } from '../types';

export function PrivateRoute({ role, children }: { role: Role; children: ReactNode }) {
  const session = useSession();
  if (!session) return <Navigate to="/login" replace />;

  const sessionRole = session.role ?? 'client';
  if (sessionRole !== role) {
    return <Navigate to={sessionRole === 'admin' ? '/admin' : '/client'} replace />;
  }

  return children;
}
