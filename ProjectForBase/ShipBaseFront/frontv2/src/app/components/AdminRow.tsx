import type { QueueItem } from '../types';
import { statusLabel } from '../utils/queue';
import { Icon } from './Icon';

type AdminRowProps = {
  item: QueueItem;
  number: number;
  showActions: boolean;
  onComplete: () => void;
  onDetails: () => void;
};

export function AdminRow({
  item,
  number,
  showActions,
  onComplete,
  onDetails,
}: AdminRowProps) {
  return (
    <article className="adminRow">
      <strong>{number}</strong>
      <b>{item.state_number || 'A1B23C'}</b>
      <span>{item.trailer_number || 'Владелец'}</span>
      <em><Icon name="clock" />{item.return_time || '-'}</em>
      <small>{statusLabel(item.status)}</small>
      {showActions && (
        <div className="adminRowActions">
          <button type="button" onClick={onComplete}>ВЫПОЛНЕНО</button>
          <button type="button" onClick={onDetails}>ПОДРОБНЕЕ</button>
        </div>
      )}
    </article>
  );
}
