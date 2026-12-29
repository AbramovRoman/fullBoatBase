import { useCallback, useEffect, useState } from 'react';
import { api } from '../api';
import { ChoiceCard } from '../components/ChoiceCard';
import { Header } from '../components/Header';
import { Icon } from '../components/Icon';
import { Notifications } from '../components/Notifications';
import { QueueRibbon } from '../components/QueueRibbon';
import { ScreenFrame } from '../components/ScreenFrame';
import { LaunchModal } from '../components/modals/LaunchModal';
import { OrangeModal } from '../components/modals/OrangeModal';
import { useRealtimeNotification } from '../hooks/useRealtimeNotification';
import { useSession } from '../store/hooks';
import type { QueueItem, StatusResponse } from '../types';
import { asQueue, statusKind, statusLabel } from '../utils/queue';

type ClientModal = 'launch' | 'success' | 'error' | null;

export function ClientPage() {
  const session = useSession()!;
  const [queue, setQueue] = useState<QueueItem[]>([]);
  const [status, setStatus] = useState<StatusResponse | null>(null);
  const [modal, setModal] = useState<ClientModal>(null);
  const [message, setMessage] = useState('');
  const liveMessage = useRealtimeNotification(session.state_number);

  const activeQueue = queue.filter((item) => statusKind(item.status) !== 'base');
  const commonQueue = activeQueue.filter((item) =>
    ['launch', 'lift'].includes(statusKind(item.status)),
  );
  const ownAnyQueueItem = queue.find((item) => item.state_number === session.state_number);
  const ownQueueItem =
    activeQueue.find((item) => item.state_number === session.state_number) ??
    ownAnyQueueItem;
  const ownKind = ownQueueItem
    ? statusKind(ownQueueItem.status)
    : status
      ? statusKind(status.status)
      : 'base';
  const ownCommonIndex = commonQueue.findIndex(
    (item) => item.state_number === session.state_number,
  );
  const queueNotice =
    ownCommonIndex === 0
      ? `Вы следующий на ${ownKind === 'lift' ? 'подъем' : 'спуск'}`
      : ownCommonIndex > 0
        ? `Вы в общей очереди, номер ${ownCommonIndex + 1}`
        : '';
  const profileNotice =
    liveMessage ||
    queueNotice ||
    message ||
    status?.notification ||
    'Выберите доступное действие для создания заявки';
  const canLaunch = ownKind === 'base';
  const canLift = ownKind === 'water';
  const isWaiting = ownKind === 'launch' || ownKind === 'lift';

  const refresh = useCallback(async () => {
    setQueue(asQueue(await api.queue().catch(() => [])));
    setStatus(await api.status(session.state_number).catch(() => null));
  }, [session.state_number]);

  useEffect(() => {
    void refresh();
    const intervalId = window.setInterval(refresh, 6000);
    return () => window.clearInterval(intervalId);
  }, [refresh]);

  const createLiftRequest = async () => {
    try {
      const response = await api.lift(session.state_number);
      setMessage(response.message || 'Заявка на подъем создана');
      setModal('success');
      void refresh();
    } catch {
      setModal('error');
    }
  };

  const finishLaunchRequest = () => {
    setMessage('Заявка на спуск создана');
    setModal('success');
    void refresh();
  };

  return (
    <ScreenFrame>
      <Header />
      <section className="clientBox">
        <h1>
          ДОБРО ПОЖАЛОВАТЬ, {session.owner_full_name?.split(' ')[0]?.toUpperCase() || 'АЛЕКСЕЙ'}!
        </h1>
        <div className="boatStatus">
          <Icon name="boat" />
          <div>
            <b>СТАТУС ЛОДКИ</b>
            <span>
              {ownQueueItem
                ? statusLabel(ownQueueItem.status)
                : status
                  ? statusLabel(status.status)
                  : 'На базе'}
            </span>
            <small>{profileNotice}</small>
          </div>
          <img className="statusImage" src="/boat-cutout.png" alt="" />
        </div>

        <div className="choiceGlass">
          <h2>{isWaiting ? 'Заявка уже создана' : 'Доступное действие'}</h2>
          <div className="choiceGrid">
            <ChoiceCard
              title="Очередь на спуск"
              text={
                canLaunch
                  ? 'Нужно заполнить данные выхода'
                  : isWaiting
                    ? 'Дождитесь обработки текущей заявки'
                    : 'Доступно, когда лодка на базе'
              }
              color="blue"
              disabled={!canLaunch}
              onClick={() => setModal('launch')}
            />
            <ChoiceCard
              title="Очередь на подъем"
              text={
                canLift
                  ? 'Заявка создается сразу, без формы'
                  : isWaiting
                    ? 'Дождитесь обработки текущей заявки'
                    : 'Доступно, когда лодка на воде'
              }
              color="green"
              disabled={!canLift}
              onClick={createLiftRequest}
            />
          </div>
        </div>
      </section>

      <Notifications message={profileNotice} />
      <QueueRibbon items={queue} />

      {modal === 'launch' && (
        <LaunchModal
          session={session}
          onClose={() => setModal(null)}
          onDone={finishLaunchRequest}
        />
      )}
      {modal === 'success' && (
        <OrangeModal
          onClose={() => setModal(null)}
          text={message || 'ЗАЯВКА УСПЕШНО СОЗДАНА, ОЖИДАЙТЕ!'}
        />
      )}
      {modal === 'error' && (
        <OrangeModal onClose={() => setModal(null)} text="ВЫ УЖЕ СОЗДАЛИ ЗАЯВКУ" />
      )}
    </ScreenFrame>
  );
}
