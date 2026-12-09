import { useEffect, useState } from 'react';
import type { CatalogItem, Source, Workspace } from '../api/types';
import { useApi, type CatalogQuery, type UsageFilter } from '../api/client';
import { CatalogFilters } from '../environment/CatalogFilters';
import { ItemList } from '../environment/ItemList';
import { ItemPanel } from '../environment/ItemPanel';
import { sortByActivity, type ItemSort } from '../environment/sort';
import { Tip } from '../usage/Tip';
import { ModelEffortSelect } from '../usage/ModelEffortSelect';
import { UsageWindowSelect } from '../usage/UsageWindowSelect';
import { countsFor, noFilter, sortByWaste, tips, useUsage, type UsageWindow } from '../usage/usage';

export function matches(item: CatalogItem, text: string): boolean {
  const needle = text.trim().toLowerCase();
  return !needle || [item.Name, item.Description, item.Key].some(field => field.toLowerCase().includes(needle));
}

export function CatalogView({ origin = 0 }: { origin?: number }) {
  const api = useApi();
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [sources, setSources] = useState<Source[]>([]);
  const [query, setQuery] = useState<CatalogQuery>({ kind: '', tool: '', origin });
  const [search, setSearch] = useState('');
  const [sort, setSort] = useState<ItemSort>('recent');
  const [days, setDays] = useState<UsageWindow>(30);
  const [pair, setPair] = useState<UsageFilter>(noFilter);
  const [items, setItems] = useState<CatalogItem[]>([]);
  const [selectedItem, setSelectedItem] = useState(0);
  const [error, setError] = useState('');
  const [reloads, setReloads] = useState(0);
  useEffect(() => {
    let live = true;
    void Promise.all([api.workspaces(), api.sources()]).then(([ws, ss]) => { if (live) { setWorkspaces(ws); setSources(ss); } }).catch(e => { if (live) setError(String(e)); });
    return () => { live = false; };
  }, [api, reloads]);
  useEffect(() => {
    let live = true;
    setError('');
    void api.catalogItems(query).then(rows => { if (live) setItems(rows); }).catch(e => { if (live) setError(String(e)); });
    return () => { live = false; };
  }, [api, query, reloads]);
  const { usage } = useUsage(days, reloads, pair);
  const counts = (id: number) => countsFor(usage, id);
  const filtered = items.filter(item => matches(item, search));
  const shown = sort === 'waste' ? sortByWaste(filtered, item => counts(item.ID)) : sortByActivity(filtered, sort);
  const filter = (next: CatalogQuery) => { setQuery(next); setItems([]); setSelectedItem(0); };
  return <div className="catalog-layout">
    <section className="environment-items">
      <div className="catalog-filters"><label>Search<input type="search" value={search} onChange={event => setSearch(event.target.value)} placeholder="name, description or key" /></label><label><Tip text={tips.sort}>Sort items</Tip><select value={sort} onChange={event => setSort(event.target.value as ItemSort)}><option value="recent">Recent activity</option><option value="name">Name</option><option value="waste">Most context, least used</option></select></label><UsageWindowSelect value={days} onChange={setDays} /><ModelEffortSelect value={pair} models={usage?.Models ?? []} efforts={usage?.Efforts ?? []} onChange={setPair} /></div>
      <CatalogFilters value={query} sources={sources} onChange={filter} />
      <p className="muted">{shown.length === items.length ? `${items.length} items` : `${shown.length} of ${items.length} items`}</p>
      {error && <p role="alert">{error}</p>}
      <ItemList rows={shown} selectedId={selectedItem} onSelect={setSelectedItem} counts={counts} />
    </section>
    <section className="environment-detail">{selectedItem ? <ItemPanel itemId={selectedItem} workspaces={workspaces} onChanged={() => setReloads(n => n + 1)} usage={usage?.Items.find(i => i.ItemID === selectedItem)} days={days} filter={pair} /> : <p className="muted">Pick an item.</p>}</section>
  </div>;
}
