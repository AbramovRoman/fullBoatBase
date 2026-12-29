type ChoiceCardProps = {
  title: string;
  text: string;
  color: 'blue' | 'green';
  disabled?: boolean;
  onClick: () => void;
};

export function ChoiceCard({
  title,
  text,
  color,
  disabled = false,
  onClick,
}: ChoiceCardProps) {
  return (
    <button type="button" className="choiceCard" disabled={disabled} onClick={onClick}>
      <b>{title}</b>
      <small>{text}</small>
      <em className={color}>{color === 'blue' ? 'НА СПУСК' : 'НА ПОДЪЕМ'}</em>
    </button>
  );
}
