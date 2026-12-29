import { gatewayUrl, queueUrl } from './constants';
import { readSession } from './store/authSlice';
import type { LaunchForm, QueueItem, RawSession, StatusResponse } from './types';

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const session = readSession();
  const response = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: session?.token ? `Bearer ${session.token}` : '',
      'X-State-Number': session?.state_number ?? '',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const body = await response.json().catch(() => ({ error: 'Ошибка запроса' }));
    throw new Error(body.error ?? 'Ошибка запроса');
  }

  return response.json() as Promise<T>;
}

export const api = {
  login: (body: { state_number: string; trailer_number: string }) =>
    request<RawSession>(`${gatewayUrl}/api/auth/login`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  queue: () => request<QueueItem[]>(`${queueUrl}/api/queue`),
  status: (stateNumber: string) =>
    request<StatusResponse>(`${queueUrl}/api/queue/status/${stateNumber}`),
  launch: (body: LaunchForm) =>
    request<{ message: string }>(`${queueUrl}/api/queue/launch`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  lift: (stateNumber: string) =>
    request<{ message: string }>(`${queueUrl}/api/queue/lift`, {
      method: 'POST',
      body: JSON.stringify({ state_number: stateNumber }),
    }),
  updateStatus: (id: number, status: string) =>
    request<{ message: string }>(`${queueUrl}/api/queue/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ status }),
    }),
  lookupBoat: (stateNumber: string) =>
    request<{ state_number: string; trailer_number: string; owner_full_name: string }>(
      `${gatewayUrl}/api/admin/boat/lookup`,
      {
        method: 'POST',
        body: JSON.stringify({ state_number: stateNumber }),
      },
    ),
};
