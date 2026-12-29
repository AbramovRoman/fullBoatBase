export function OrangeModal({ text, onClose }: { text: string; onClose: () => void }) {
  return (
    <div className="modalOverlay" onMouseDown={onClose}>
      <div className="orangeModal noticeModal" onMouseDown={(event) => event.stopPropagation()}>
        <button type="button" className="close" aria-label="Закрыть" onClick={onClose}>
          x
        </button>
        <b>{text}</b>
      </div>
    </div>
  );
}
