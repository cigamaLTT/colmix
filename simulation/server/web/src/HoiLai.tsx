// Hộp hỏi lại trước khi làm việc khó hoàn tác. Dùng <dialog> của trình duyệt: Esc để đóng, phím Tab không chạy ra ngoài.
import { useEffect, useRef } from 'react';

export function HoiLai({ question, action, onYes, onNo }: { question: string; action: string; onYes(): void; onNo(): void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => dialog.current!.showModal(), []);
  return (
    <dialog ref={dialog} onClose={onNo}>
      <p>{question}</p>
      <div className="actions">
        <button type="button" onClick={onNo} autoFocus>Thôi</button>
        <button type="button" className="danger" onClick={onYes}>{action}</button>
      </div>
    </dialog>
  );
}
