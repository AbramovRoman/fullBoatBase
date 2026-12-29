import { useEffect, useState } from 'react';
import { wsUrl } from '../constants';

export function useRealtimeNotification(stateNumber: string) {
  const [message, setMessage] = useState('');

  useEffect(() => {
    const socket = new WebSocket(`${wsUrl}?state_number=${encodeURIComponent(stateNumber)}`);
    socket.onmessage = (event) => setMessage(event.data);
    socket.onerror = () => setMessage('');

    return () => socket.close();
  }, [stateNumber]);

  return message;
}
