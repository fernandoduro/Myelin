import { useEffect, useRef, useState } from 'react';
import type { ItemRefs } from '../api/types';
import { useApi } from '../api/client';
import { request } from './actions';

export function DependencyDialog({ itemId, name, workspaceId, tools, onPlain, onClose }: { itemId: number; name: string; workspaceId: number; tools: string[]; onPlain: () => void; onClose: (applied: boolean) => void }) {
  const api = useApi();
  const [refs, setRefs] = useState<ItemRefs | null>(null);
  const [chosen, setChosen] = useState<Set<number>>(new Set());
  const [results, setResults] = useState<string[] | null>(null);
  const [busy, setBusy] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const plain = useRef(onPlain);
  plain.current = onPlain;
  useEffect(() => {
    let live = true;
    void api.refs(itemId, workspaceId).then(r => {
      if (!live) return;
      const open = r.Uses.filter(e => !e.Placed);
      if (open.length === 0 && !r.External.some(e => e.Present === false)) { plain.current(); return; }
      setRefs(r); setChosen(new Set(open.map(e => e.ItemID)));
    }).catch(() => { if (live) plain.current(); });
    return () => { live = false; };
  }, [api, itemId, workspaceId]);
  useEffect(() => {
    const dialog = dialogRef.current;
    if (!refs || !dialog) return;
    if (dialog.showModal) dialog.showModal(); else dialog.setAttribute('open', '');
    return () => { if (dialog.open && dialog.close) dialog.close(); };
  }, [refs]);
  if (!refs) return null;
  const toggle = (id: number) => setChosen(prev => { const next = new Set(prev); if (next.has(id)) next.delete(id); else next.add(id); return next; });
  const picked = refs.Uses.filter(e => !e.Placed && chosen.has(e.ItemID));
  const add = async () => {
    setBusy(true);
    const lines: string[] = [];
    const place = async (ItemID: number, label: string, use: string[]) => {
      try {
        const r = await api.action(request('add_to_project', { ItemID, WorkspaceID: workspaceId, Tools: use }));
        lines.push(r.Refused ? `Kept ${label}: ${r.Refused}` : `Added ${label}`);
      } catch (e) { lines.push(`Failed ${label}: ${String(e)}`); }
    };
    await place(itemId, name, tools);
    for (const e of picked) {
      const use = tools.filter(t => e.Tools.includes(t));
      if (use.length === 0) lines.push(`Kept ${e.Name}: supports none of ${tools.join(', ')}`);
      else await place(e.ItemID, e.Name, use);
    }
    setResults(lines); setBusy(false);
  };
  const missing = refs.External.filter(e => e.Present === false);
  const label = picked.length === 0 ? `Add ${name}` : `Add ${name} and ${picked.length} ${picked.length === 1 ? 'dependency' : 'dependencies'}`;
  const body = results
    ? <><ul aria-label="Results">{results.map((l, i) => <li key={i}>{l}</li>)}</ul><button onClick={() => onClose(true)}>Close</button></>
    : <>
      <h4>Also uses</h4>
      <ul aria-label="Also uses">{refs.Uses.map(e => <li key={e.ItemID}><label>
        <input type="checkbox" disabled={e.Placed} checked={!e.Placed && chosen.has(e.ItemID)} onChange={() => toggle(e.ItemID)} />
        <strong>{e.Name}</strong> <span className="muted">{e.Kind} · {e.Evidence}</span>{e.Placed && <span className="badge">placed</span>}</label></li>)}</ul>
      {missing.length > 0 && <><h4>Not in the catalog</h4><ul aria-label="Not in the catalog">{missing.map(e => <li key={e.Kind + e.Text}>mentions <code>{e.Text}</code> ({e.Kind}), not in this project <span className="muted">{e.Evidence}</span></li>)}</ul></>}
      <div className="dialog-buttons"><button disabled={busy} onClick={() => void add()}>{label}</button><button disabled={busy} onClick={() => onClose(false)}>Cancel</button></div>
    </>;
  return <dialog ref={dialogRef} aria-modal="true" aria-label={`Add ${name} to project`} className="action-dialog" onCancel={e => { e.preventDefault(); if (!busy) onClose(Boolean(results)); }}><h3>Add {name} to project</h3>{body}</dialog>;
}
