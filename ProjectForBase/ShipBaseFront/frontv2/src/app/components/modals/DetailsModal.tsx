import type { QueueItem } from '../../types';
import { statusLabel } from '../../utils/queue';

export function DetailsModal({ item, onClose }: { item: QueueItem; onClose: () => void }) {
  return (
    <div className="modalOverlay" onMouseDown={onClose}>
      <div className="orangeModal detailsModal" onMouseDown={(event) => event.stopPropagation()}>
        <button type="button" className="close" aria-label="Закрыть" onClick={onClose}>
          x
        </button>
        <h3>ПОДРОБНЕЕ</h3>
        <p><b>Госномер:</b> {item.state_number || '-'}</p>
        <p><b>Прицеп:</b> {item.trailer_number || '-'}</p>
        <p><b>Статус:</b> {statusLabel(item.status)}</p>
        <p><b>Возврат:</b> {item.return_date || '-'} {item.return_time || ''}</p>
        <p><b>Район:</b> {item.swimming_area || '-'}</p>
      </div>
    </div>
  );
}
