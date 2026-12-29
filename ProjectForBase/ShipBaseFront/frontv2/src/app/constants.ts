import type { QueueItem } from './types';

export const gatewayUrl = import.meta.env.VITE_GATEWAY_URL ?? 'http://localhost:8080';
export const queueUrl = import.meta.env.VITE_QUEUE_URL ?? 'http://localhost:8081';
export const wsUrl = import.meta.env.VITE_WS_URL ?? 'ws://localhost:8081/ws/notifications';

export const statuses = {
  launch: 'waiting_launch',
  lift: 'waiting_lift',
  water: 'on_water',
  base: 'on_base',
} as const;

export const sampleQueue: QueueItem[] = [
  {
    id: 1,
    state_number: 'A1B23C',
    trailer_number: 'АЛЕКСЕЙ',
    return_time: '9:30',
    return_date: '12.06.2026',
    swimming_area: 'Казанский',
    status: statuses.launch,
    created_at: '',
  },
  {
    id: 2,
    state_number: 'B1V25F',
    trailer_number: 'ЕГОР',
    return_time: '9:45',
    return_date: '12.06.2026',
    swimming_area: 'Казанский',
    status: statuses.lift,
    created_at: '',
  },
  {
    id: 3,
    state_number: 'GK129L',
    trailer_number: 'ВАЛЕРИЙ',
    return_time: '9ч',
    return_date: '12.06.2026',
    swimming_area: 'Казанский',
    status: statuses.water,
    created_at: '',
  },
];
