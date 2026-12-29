import type { QueueItem } from '../types';
import { statusKind, statusLabel } from '../utils/queue';

export function QueueRibbon({ items }: { items: QueueItem[] }) {
  const active = items.filter((item) => statusKind(item.status) !== 'base');
  if (!active.length) return null;

  return (
    <aside className="queueRibbon">
      {active.slice(0, 5).map((item) => (
        <span key={item.id}>
          {item.state_number} · {statusLabel(item.status)}
        </span>
      ))}
    </aside>
  );
}
