import { useState } from 'react';
import type { Workspace } from '../api/types';
import { useApi } from '../api/client';

const addFolder = -1;

/** A project select whose last option registers a folder as a new workspace. */
export function ProjectPicker({ label, projects, value, onChange, onAdded }: { label: string; projects: Workspace[]; value: number; onChange: (id: number) => void; onAdded: (w: Workspace) => void }) {
  const api = useApi();
  const [adding, setAdding] = useState(false);
  const [path, setPath] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [added, setAdded] = useState<Workspace[]>([]);
  const options = [...projects, ...added.filter(a => !projects.some(p => p.ID === a.ID))].sort((a, b) => a.Name.localeCompare(b.Name) || a.ID - b.ID);
  const pick = (id: number) => { if (id === addFolder) { setAdding(true); setError(''); } else onChange(id); };
  const submit = async () => {
    setBusy(true);
    try {
      const w = await api.addWorkspace({ Path: path.trim() });
      setAdded(current => [...current, w]); setAdding(false); setPath(''); setError('');
      onChange(w.ID); onAdded(w);
    } catch (e) { setError(String(e instanceof Error ? e.message : e)); } finally { setBusy(false); }
  };
  return <>
    <label>{label}<select value={adding ? addFolder : value} onChange={e => pick(Number(e.target.value))}>{options.map(w => <option key={w.ID} value={w.ID}>{w.Name}</option>)}<option value={addFolder}>Add a folder…</option></select></label>
    {adding && <span className="add-folder"><label>Folder path<input type="text" value={path} placeholder="/path/to/project" onChange={e => setPath(e.target.value)} onKeyDown={e => { if (e.key === 'Enter' && path.trim()) void submit(); }} autoFocus /></label>
      <button disabled={busy || !path.trim()} onClick={() => void submit()}>Add folder</button><button onClick={() => { setAdding(false); setError(''); }}>Cancel</button>
      {error && <span role="alert">{error}</span>}</span>}
  </>;
}
