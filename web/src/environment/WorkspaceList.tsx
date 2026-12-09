import { useEffect, useState } from 'react';
import type { Workspace, WorkspaceUsage } from '../api/types';
import { fmtTokens } from '../format';
import { Tip } from '../usage/Tip';
import { tips } from '../usage/usage';
import type { Selection } from './state';
import { sortByActivity, type ActivitySort } from './sort';

const total = (w: Workspace) => Object.values(w.Counts).reduce((a, b) => a + b, 0);

export function WorkspaceList({ workspaces, selected, onSelect, tokens = [] }: { workspaces: Workspace[]; selected: Selection | null; onSelect: (s: Selection) => void; tokens?: WorkspaceUsage[] }) {
  const [sort, setSort] = useState<ActivitySort>('recent');
  const rows = sortByActivity(workspaces, sort).sort((a, b) => Number(b.Global) - Number(a.Global));
  const filled = rows.filter(w => w.Global || total(w) > 0);
  const empty = rows.filter(w => !w.Global && total(w) === 0);
  const selectedEmpty = selected?.kind === 'workspace' && empty.some(w => w.ID === selected.id);
  const [open, setOpen] = useState(selectedEmpty);
  useEffect(() => { if (selectedEmpty) setOpen(true); }, [selectedEmpty]);
  const spent = (id: number) => tokens.find(t => t.WorkspaceID === id);
  const row = (w: Workspace) => {
    const t = spent(w.ID);
    return <button key={w.ID} aria-current={selected?.kind === 'workspace' && selected.id === w.ID ? 'page' : undefined} onClick={() => onSelect({ kind: 'workspace', id: w.ID })}>{w.Name} <span className="muted">{total(w)}</span>{t && <span className="workspace-tokens"><Tip text={tips.workspaceTokens} focusable={false}>{fmtTokens(t.Tokens)} tokens</Tip></span>}</button>;
  };
  return <nav aria-label="Workspaces" className="workspace-list">
    <label className="sort-label">Sort workspaces<select value={sort} onChange={event => setSort(event.target.value as ActivitySort)}><option value="recent">Recent activity</option><option value="name">Name</option></select></label>
    {filled.map(row)}
    {empty.length > 0 && <details className="empty-workspaces" open={open} onToggle={event => setOpen(event.currentTarget.open)}><summary>Empty workspaces <span className="muted">{empty.length}</span></summary><div className="empty-workspaces-rows">{empty.map(row)}</div></details>}
    <button aria-current={selected?.kind === 'backups' ? 'page' : undefined} onClick={() => onSelect({ kind: 'backups' })}>Backups</button>
  </nav>;
}
