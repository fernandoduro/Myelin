import { useEffect, useRef, useState } from 'react';
import type { DeleteSession, Session } from '../api/types';

type Props = { session: Session; onDelete: (req: DeleteSession) => Promise<void>; onClose: () => void };
export function DeleteSessionDialog({ session, onDelete, onClose }: Props) {
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const dialogRef = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = dialogRef.current;
    if (dialog?.showModal) dialog.showModal();
    else dialog?.setAttribute('open', '');
    return () => { if (dialog?.open && dialog.close) dialog.close(); };
  }, []);
  const run = async (DeleteTranscript: boolean) => {
    setBusy(true);
    setError('');
    try { await onDelete({ ID: session.ID, DeleteTranscript }); onClose(); } catch (err) { setError(err instanceof Error ? err.message : String(err)); setBusy(false); }
  };
  const name = session.Title || session.ID;
  return <dialog ref={dialogRef} className="action-dialog" aria-label="Delete session" onCancel={event => { event.preventDefault(); if (!busy) onClose(); }}>
    <h3>Delete session</h3>
    <p>{name}</p>
    <p className="muted">Source: <code>{session.SourcePath}</code></p>
    {confirming
      ? <><p role="alert">This permanently deletes the transcript{session.Provider === 'hermes' ? ' through Hermes, which may also delete its delegated child sessions' : ' file'}. It cannot be undone.</p>
        <div className="dialog-buttons"><button disabled={busy} onClick={() => void run(true)}>Delete permanently</button><button disabled={busy} onClick={() => setConfirming(false)}>Back</button></div></>
      : <><p className="muted">Removing keeps the transcript; the session stays out of later sweeps.</p>
        <div className="dialog-buttons"><button disabled={busy} onClick={() => void run(false)}>Remove from myelin</button>{session.CanDeleteTranscript && <button disabled={busy} onClick={() => setConfirming(true)}>Delete transcript…</button>}<button disabled={busy} onClick={onClose}>Cancel</button></div></>}
    {error && <p role="alert">{error}</p>}
  </dialog>;
}
