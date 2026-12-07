import { useEffect, useState, type ReactNode } from 'react';
import type { CatalogItem, ItemRefs, RefEdge } from '../api/types';
import { useApi } from '../api/client';

export function RefsSection({ itemId, onSelect, onOpen }: { itemId: number; onSelect: (id: number) => void; onOpen: (file: string) => void }) {
  const api = useApi();
  const [refs, setRefs] = useState<ItemRefs | null>(null);
  const [error, setError] = useState('');
  const [catalog, setCatalog] = useState<CatalogItem[]>([]);
  const [target, setTarget] = useState('');
  useEffect(() => {
    let live = true;
    setRefs(null); setError('');
    void api.refs(itemId, 0).then(r => { if (live) setRefs(r); }).catch(e => { if (live) setError(String(e)); });
    void api.catalogItems({ kind: '', tool: '', origin: 0 }).then(items => { if (live) setCatalog(items.filter(i => i.ID !== itemId && ['skill', 'plugin', 'rule'].includes(i.Kind))); }).catch(() => {});
    return () => { live = false; };
  }, [api, itemId]);
  const override = async (TargetKey: string, Verdict: string) => {
    try { setRefs(await api.refOverride(itemId, 0, { TargetKey, Verdict })); setError(''); } catch (e) { setError(String(e)); }
  };
  const evidence = (e: { Evidence: string }) => e.Evidence && <button className="text-button" onClick={() => onOpen(e.Evidence.slice(0, e.Evidence.lastIndexOf(':')))}>{e.Evidence}</button>;
  const row = (e: RefEdge, action?: ReactNode) => <li key={e.ItemID}><button className="text-button" onClick={() => onSelect(e.ItemID)}>{e.Name}</button> <span className="muted">{e.Kind} · {e.Forms.join(', ')}</span> {evidence(e)} {action}</li>;
  if (error && !refs) return <section className="refs"><h3>Uses</h3><p role="alert">{error}</p></section>;
  if (!refs) return null;
  return <section className="refs">
    {error && <p role="alert">{error}</p>}
    <h3>Uses</h3>
    {refs.Uses.length === 0 ? <p className="muted">No references found.</p>
      : <ul aria-label="Uses">{refs.Uses.map(e => row(e, <button onClick={() => void override(e.Key, 'drop')} aria-label={`Not a dependency: ${e.Name}`}>Not a dependency</button>))}</ul>}
    <label>Add dependency<select value={target} onChange={e => setTarget(e.target.value)}><option value="">—</option>{catalog.map(i => <option key={i.ID} value={i.Key}>{i.Name} ({i.Kind})</option>)}</select></label>
    <button disabled={!target} onClick={() => { void override(target, 'add'); setTarget(''); }}>Add</button>
    {refs.UsedBy.length > 0 && <><h3>Used by</h3><ul aria-label="Used by">{refs.UsedBy.map(e => row(e))}</ul></>}
    {refs.External.length > 0 && <><h3>Not in the catalog</h3><ul aria-label="External">{refs.External.map(e => <li key={e.Kind + e.Text}><code>{e.Text}</code> <span className="muted">{e.Kind}</span> {evidence(e)}</li>)}</ul></>}
    {refs.Dropped.length > 0 && <><h3>Dismissed</h3><ul aria-label="Dropped">{refs.Dropped.map(e => row(e, <button onClick={() => void override(e.Key, '')} aria-label={`Restore: ${e.Name}`}>Restore</button>))}</ul></>}
  </section>;
}
