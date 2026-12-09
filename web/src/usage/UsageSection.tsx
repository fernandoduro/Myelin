import type { UsageFilter } from '../api/client';
import type { ItemUsage, Workspace } from '../api/types';
import { fmtTokens } from '../format';
import { Tip } from './Tip';
import { sessions, tips, windowLabel, type UsageWindow } from './usage';

export function UsageSection({ usage, kind, workspaces, days, filter }: { usage: ItemUsage | undefined; kind: string; workspaces: Workspace[]; days: UsageWindow; filter?: UsageFilter }) {
  const usable = kind === 'skill' || kind === 'plugin';
  if (!usage) return <section className="usage-section"><h3>Usage, {windowLabel(days, filter)}</h3><p className="muted">No session carried or used it in this window, or its sessions came from a tool whose loads are not read (Hermes, Cursor).</p></section>;
  const name = (id: number) => workspaces.find(w => w.ID === id)?.Name || `workspace ${id}`;
  return <section className="usage-section"><h3>Usage, {windowLabel(days, filter)}</h3>
    <dl className="usage-totals">
      <dt><Tip text={tips.listed}>Carried in</Tip></dt><dd>{sessions(usage.ListedSessions)}</dd>
      <dt><Tip text={tips.context}>Context tokens (est.)</Tip></dt><dd>{fmtTokens(usage.ContextTokens)}</dd>
      {usable && <><dt><Tip text={tips.used}>Used in</Tip></dt><dd>{sessions(usage.UsedSessions)}{usage.UsedSessions > 0 && `, last ${usage.LastUsed.slice(0, 10)}`}</dd>
        <dt><Tip text={tips.usedTokens}>Tokens of those sessions</Tip></dt><dd>{fmtTokens(usage.UsedTokens)}</dd></>}
    </dl>
    <table className="usage-table"><thead><tr><th>Workspace</th><th><Tip text={tips.listed}>Carried</Tip></th><th><Tip text={tips.context}>Context</Tip></th>{usable && <th><Tip text={tips.used}>Used</Tip></th>}</tr></thead>
      <tbody>{usage.ByWorkspace.map(w => <tr key={w.WorkspaceID}><td>{name(w.WorkspaceID)}</td><td>{w.ListedSessions}</td><td>{fmtTokens(w.ContextTokens)}</td>{usable && <td>{w.UsedSessions}</td>}</tr>)}</tbody></table>
  </section>;
}
