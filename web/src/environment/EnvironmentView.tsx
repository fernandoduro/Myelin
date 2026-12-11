import { useEffect, useState } from 'react';
import type { ActionRequest, Workspace, WorkspaceItem } from '../api/types';
import { useApi } from '../api/client';
import { ActionDialog } from './ActionDialog';
import { request } from './actions';
import { SuggestDialog } from './SuggestDialog';
import { BackupsView } from './BackupsView';
import { ItemList } from './ItemList';
import { ItemPanel } from './ItemPanel';
import { WorkspaceList } from './WorkspaceList';
import { hideInactive, type Selection } from './state';
import { fmtTokens } from '../format';
import { Tip } from '../usage/Tip';
import { UsageWindowSelect } from '../usage/UsageWindowSelect';
import { countsFor, sessions, sortByWaste, tips, useUsage, windowLabel, type UsageWindow } from '../usage/usage';

export function EnvironmentView() {
  const api = useApi();
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [selection, setSelection] = useState<Selection | null>(null);
  const [items, setItems] = useState<WorkspaceItem[]>([]);
  const [selectedItem, setSelectedItem] = useState(0);
  const [error, setError] = useState('');
  const [reloads, setReloads] = useState(0);
  const [pending, setPending] = useState<ActionRequest | null>(null);
  const [suggesting, setSuggesting] = useState(0);
  const [days, setDays] = useState<UsageWindow>(30);
  const [order, setOrder] = useState<'kind' | 'waste'>('kind');
  const [showInactive, setShowInactive] = useState(false);
  const { usage, error: usageError } = useUsage(days, reloads);
  useEffect(() => {
    let live = true;
    void api.workspaces().then(ws => { if (live) { setWorkspaces(ws); setSelection(ws.length ? { kind: 'workspace', id: ws[0].ID } : null); } }).catch(e => { if (live) setError(String(e)); });
    return () => { live = false; };
  }, [api]);
  useEffect(() => {
    if (reloads === 0) return;
    let live = true;
    void api.workspaces().then(ws => { if (live) setWorkspaces(ws); }).catch(e => { if (live) setError(String(e)); });
    return () => { live = false; };
  }, [api, reloads]);
  useEffect(() => {
    if (!selection || selection.kind === 'backups') return;
    let live = true;
    setError('');
    void api.workspaceItems(selection.id).then(rows => { if (live) setItems(rows); }).catch(e => { if (live) setError(String(e)); });
    return () => { live = false; };
  }, [api, selection, reloads]);
  const select = (next: Selection) => { setSelection(next); setItems([]); setSelectedItem(0); setShowInactive(false); };
  const changed = () => setReloads(n => n + 1);
  const workspace = selection?.kind === 'workspace' ? workspaces.find(w => w.ID === selection.id) : undefined;
  const scope = workspace && !workspace.Global ? workspace.ID : 0;
  const counts = (id: number) => countsFor(usage, id, scope);
  const spent = usage?.Workspaces.find(w => w.WorkspaceID === workspace?.ID);
  const inactive = items.filter(row => row.State === 'inactive').length;
  const visible = hideInactive(items, showInactive, selectedItem);
  const shown = order === 'waste' ? sortByWaste(visible, row => counts(row.ItemID)) : visible;
  const list = selection?.kind === 'backups' ? <section className="environment-items backups-pane"><BackupsView /></section> : <>
    <section className="environment-items">
      {workspace && <header className="workspace-header"><h2>{workspace.Name}</h2>{workspace.TakenOver.skill && <p className="muted">Skills taken over {workspace.TakenOver.skill.slice(0, 10)}</p>}{workspace.TakenOver.hook && <p className="muted">Hooks taken over {workspace.TakenOver.hook.slice(0, 10)}</p>}{workspace.TakenOver.plugin && <p className="muted">Plugins taken over {workspace.TakenOver.plugin.slice(0, 10)}</p>}{workspace.TakenOver.memory && <p className="muted">Memories taken over {workspace.TakenOver.memory.slice(0, 10)}</p>}{workspace.TakenOver.rule && <p className="muted">Rules taken over {workspace.TakenOver.rule.slice(0, 10)}</p>}<button onClick={() => setPending(request('take_over', { WorkspaceID: workspace.ID, Kind: 'skill' }))}>Take over skills</button>{workspace.Global && <button onClick={() => setPending(request('take_over', { WorkspaceID: workspace.ID, Kind: 'hook' }))}>Take over hooks</button>}{workspace.Global && <button onClick={() => setPending(request('take_over', { WorkspaceID: workspace.ID, Kind: 'plugin' }))}>Take over plugins</button>}{workspace.Global && <button onClick={() => setPending(request('take_over', { WorkspaceID: workspace.ID, Kind: 'rule' }))}>Take over rules</button>}{!workspace.Global && <button onClick={() => setPending(request('take_over', { WorkspaceID: workspace.ID, Kind: 'memory' }))}>Take over memories</button>}{!workspace.Global && <button onClick={() => setSuggesting(workspace.ID)}>Suggest</button>}
        <p className="muted workspace-spend"><Tip text={tips.workspaceTokens}>{spent ? `${fmtTokens(spent.Tokens)} tokens in ${sessions(spent.Sessions)}, ${windowLabel(days)}` : `No sessions here, ${windowLabel(days)}`}</Tip></p>
        <div className="usage-controls"><UsageWindowSelect value={days} onChange={setDays} /><label className="sort-label"><Tip text={tips.sort}>Order items</Tip><select value={order} onChange={event => setOrder(event.target.value as 'kind' | 'waste')}><option value="kind">By kind</option><option value="waste">Most context, least used</option></select></label>{inactive > 0 && <label className="inactive-toggle"><input type="checkbox" checked={showInactive} onChange={event => setShowInactive(event.target.checked)} />Show inactive ({inactive})</label>}</div>
        {usageError && <p className="muted">Token usage unavailable: {usageError}</p>}</header>}
      {!selection && !error && <p className="muted">No workspaces yet. Run a catalog scan.</p>}{error && <p role="alert">{error}</p>}<ItemList rows={shown} selectedId={selectedItem} onSelect={setSelectedItem} counts={counts} />
    </section>
    <section className="environment-detail">{selectedItem ? <ItemPanel itemId={selectedItem} workspaces={workspaces} onChanged={changed} usage={usage?.Items.find(i => i.ItemID === selectedItem)} days={days} /> : <p className="muted">Pick an item.</p>}</section>
  </>;
  return <div className="environment-layout"><WorkspaceList workspaces={workspaces} selected={selection} onSelect={select} tokens={usage?.Workspaces} />{list}
    {pending && <ActionDialog request={pending} onClose={applied => { setPending(null); if (applied) changed(); }} />}
    {suggesting > 0 && <SuggestDialog workspaceId={suggesting} onClose={applied => { setSuggesting(0); if (applied) changed(); }} />}</div>;
}
