import { Icon } from './Icon';

export function Notifications({ message }: { message: string }) {
  return (
    <aside className="notificationPanel">
      <Icon name="bell" />
      <span>{message}</span>
    </aside>
  );
}
