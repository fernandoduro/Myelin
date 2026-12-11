import type { CatalogItem, UsageCounts, WorkspaceItem } from '../api/types';
import { Tip } from '../usage/Tip';
import { badge } from '../usage/usage';
import { groupByKind, splitGroups, stateLabel } from './state';

function isWorkspace(row: WorkspaceItem | CatalogItem): row is WorkspaceItem { return 'State' in row; }
const plural: Record<string, string> = { skill: 'Skills', rule: 'Rules', memory: 'Memories', hook: 'Hooks', plugin: 'Plugins' };
function placed(row: CatalogItem) {
  const names = row.Placements.filter(p => p.State === 'active').map(p => p.Workspace);
  return names.length ? names.join(' · ') : 'not placed';
}
export function ItemList({ rows, selectedId, onSelect, counts }: { rows: Array<WorkspaceItem | CatalogItem>; selectedId?: number; onSelect: (id: number) => void; counts?: (id: number) => UsageCounts | undefined }) {
  if (!rows.length) return <p className="muted">No items found.</p>;
  const item = (kind: string, row: WorkspaceItem | CatalogItem) => {
    const id = isWorkspace(row) ? row.ItemID : row.ID;
    const nameOnly = isWorkspace(row) && row.State === 'not_ingested';
    const usage = id && counts ? badge(counts(id), row.Kind) : null;
    return <button key={`${kind}:${row.Name}:${id}`} disabled={!id} aria-current={selectedId === id ? 'true' : undefined} onClick={() => onSelect(id)}><strong>{row.Name}</strong>{!nameOnly && <>{row.Tools.length > 0 && !(isWorkspace(row) && row.State === 'inactive') && <span>{row.Tools.join(' + ')}</span>}{usage && <span className="usage-badge"><Tip text={usage.tip} focusable={false}>{usage.text}</Tip></span>}{isWorkspace(row) ? <>{row.State !== 'builtin' && <span className="badge">{stateLabel(row)}</span>}</> : <><span className="muted">{row.Versions} versions</span><span className="muted">{placed(row)}</span>{row.SourceState === 'newer' && <span className="badge">newer in source</span>}{row.SourceState === 'older' && <span className="badge">older in source</span>}{row.SourceState === 'missing' && <span className="badge">source missing</span>}{row.SourceState === 'unreadable' && <span className="badge" title={row.SourceError}>unreadable</span>}{row.Placements.some(p => !p.Follow) && <span className="badge">pinned</span>}{row.Origins.length > 0 && <small>{row.Origins.join(' · ')}</small>}</>}</>}</button>;
  };
  return <div className="item-list">{groupByKind(rows).map(group => {
    const { rows: listed, groups } = splitGroups(group.rows);
    return <section key={group.kind}><h2>{plural[group.kind] || group.kind} ({listed.length})</h2>{listed.map(row => item(group.kind, row))}
      {groups.map(({ state, label, rows }) => {
        const builtin = state === 'builtin';
        const title = builtin ? `Built into ${label}` : ['Not ingested', label].filter(Boolean).join(' · ');
        const open = builtin && rows.some(row => isWorkspace(row) && row.ItemID > 0 && row.ItemID === selectedId);
        return <details key={`${state}:${label}`} className="builtin-group" open={open || undefined}>
          <summary>{title} ({rows.length})</summary>{rows.map(row => item(group.kind, row))}
        </details>;
      })}</section>;
  })}</div>;
}
