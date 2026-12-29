import { type FormEvent, useCallback, useEffect, useState } from 'react';
import { api } from '../api';
import { AdminRow } from '../components/AdminRow';
import { Header } from '../components/Header';
import { Icon } from '../components/Icon';
import { Notifications } from '../components/Notifications';
import { ScreenFrame } from '../components/ScreenFrame';
import { DetailsModal } from '../components/modals/DetailsModal';
import { sampleQueue, statuses } from '../constants';
import type { QueueItem } from '../types';
import { asQueue, statusKind } from '../utils/queue';

export function AdminPage() {
  const [queue, setQueue] = useState<QueueItem[]>([]);
  const [lookup, setLookup] = useState('');
  const [details, setDetails] = useState<QueueItem | null>(null);

  const refresh = useCallback(async () => {
    setQueue(asQueue(await api.queue().catch(() => [])));
  }, []);

  useEffect(() => {
    void refresh();
    const intervalId = window.setInterval(refresh, 5000);
    return () => window.clearInterval(intervalId);
  }, [refresh]);

  const complete = async (item: QueueItem) => {
    const nextStatus = statusKind(item.status) === 'launch' ? statuses.water : statuses.base;
    await api.updateStatus(item.id, nextStatus).catch(() => undefined);
    void refresh();
  };

  const findBoat = async (event: FormEvent) => {
    event.preventDefault();
    if (lookup) await api.lookupBoat(lookup).catch(() => undefined);
  };

  const activeQueue = (queue.length ? queue : sampleQueue).filter(
    (item) => statusKind(item.status) !== 'base',
  );
  const commonQueue = activeQueue.filter((item) =>
    ['launch', 'lift'].includes(statusKind(item.status)),
  );
  const waterQueue = activeQueue.filter((item) => statusKind(item.status) === 'water');
  const commonNumbers = new Map(commonQueue.map((item, index) => [item.id, index + 1]));
  const columns = [
    {
      title: 'ОЧЕРЕДЬ НА СПУСК',
      items: commonQueue.filter((item) => statusKind(item.status) === 'launch'),
      water: false,
    },
    {
      title: 'ОЧЕРЕДЬ НА ПОДЪЕМ',
      items: commonQueue.filter((item) => statusKind(item.status) === 'lift'),
      water: false,
    },
    {
      title: 'СЕЙЧАС ХОДЯТ',
      items: waterQueue,
      water: true,
    },
  ];

  return (
    <ScreenFrame>
      <Header />
      <section className="adminTitle">
        <h1>АДМИН ПАНЕЛЬ</h1>
      </section>
      <form className="adminSearch" onSubmit={findBoat}>
        <input
          value={lookup}
          onChange={(event) => setLookup(event.target.value)}
          placeholder="ГОСНОМЕР"
        />
        <button type="submit" aria-label="Найти лодку">
          <Icon name="search" />
        </button>
      </form>

      <section className="adminColumns">
        {columns.map((column) => (
          <div className="adminColumn" key={column.title}>
            <h2>
              <Icon name={column.water ? 'boat' : 'clock'} />
              {column.title}
              <small>{column.items.length}</small>
            </h2>
            <div className="adminList">
              {column.items.map((item, index) => (
                <AdminRow
                  key={item.id}
                  item={item}
                  number={column.water ? index + 1 : commonNumbers.get(item.id) ?? index + 1}
                  showActions={!column.water}
                  onComplete={() => complete(item)}
                  onDetails={() => setDetails(item)}
                />
              ))}
              {!column.items.length && <p className="emptyColumn">Пусто</p>}
            </div>
          </div>
        ))}
      </section>

      <Notifications message="Администратор получает новые заявки и меняет статус кнопкой «Выполнено»" />
      {details && <DetailsModal item={details} onClose={() => setDetails(null)} />}
    </ScreenFrame>
  );
}
