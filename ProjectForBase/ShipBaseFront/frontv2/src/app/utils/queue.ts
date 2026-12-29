import { statuses } from '../constants';
import type { QueueItem } from '../types';

export type StatusKind = 'launch' | 'lift' | 'water' | 'base';

export function statusKind(status?: string | null): StatusKind {
  const value = String(status ?? '').toLowerCase();

  if (value === statuses.water || value.includes('water') || value.includes('вод')) return 'water';
  if (value === statuses.lift || value.includes('lift') || value.includes('под')) return 'lift';
  if (value === statuses.base || value.includes('base') || value.includes('баз')) return 'base';
  return 'launch';
}

export function statusLabel(status?: string | null) {
  const kind = statusKind(status);
  if (kind === 'water') return 'На воде';
  if (kind === 'lift') return 'Ожидает подъем';
  if (kind === 'base') return 'На базе';
  return 'Ожидает спуск';
}

export function asQueue(data: unknown, fallback: QueueItem[] = []) {
  return Array.isArray(data) ? (data as QueueItem[]) : fallback;
}
