import { createContext, useContext } from 'react';
import type { ActionRequest, ActionResult, BackupRun, CatalogItem, Decision, DeleteSession, Diff, Groups, InventoryTarget, ItemDetail, ItemRefs, RefOverride, ScanRequest, ScanResult, SessionDetail, Source, Suggestions, Workspace, WorkspaceItem } from './types';

export type CatalogQuery = { kind: string; tool: string; origin: number };

export interface ApiClient {
  groups(): Promise<Groups>;
  session(id: string): Promise<SessionDetail>;
  decide(list: Decision[]): Promise<Groups>;
  deleteSession(req: DeleteSession): Promise<Groups>;
  workspaces(): Promise<Workspace[]>;
  workspaceItems(id: number): Promise<WorkspaceItem[]>;
  suggestions(id: number): Promise<Suggestions>;
  catalogItems(query: CatalogQuery): Promise<CatalogItem[]>;
  sources(): Promise<Source[]>;
  item(id: number): Promise<ItemDetail>;
  diff(id: number, a: number, b: number): Promise<Diff>;
  blobText(sha: string): Promise<string>;
  refs(id: number, workspace: number): Promise<ItemRefs>;
  refOverride(id: number, workspace: number, o: RefOverride): Promise<ItemRefs>;
  action(req: ActionRequest): Promise<ActionResult>;
  backups(): Promise<BackupRun[]>;
  inventoryTargets(): Promise<InventoryTarget[]>;
  scanMachine(req: ScanRequest): Promise<ScanResult[]>;
  importInventory(file: File): Promise<ScanResult>;
}

async function read<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, init);
  if (!response.ok) throw new Error(await response.text());
  return response.json() as Promise<T>;
}

export const http: ApiClient = {
  groups: () => read<Groups>('/api/groups'),
  session: (id) => read<SessionDetail>(`/api/session?id=${encodeURIComponent(id)}`),
  async decide(list) {
    if (list.length === 0) return this.groups();
    let groups: Groups | undefined;
    for (const decision of list) {
      groups = await read<Groups>('/api/decisions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(decision),
      });
    }
    return groups!;
  },
  deleteSession: (req) => read<Groups>('/api/sessions/delete', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  }),
  workspaces: () => read<Workspace[]>('/api/workspaces'),
  workspaceItems: (id) => read<WorkspaceItem[]>(`/api/workspaces/${id}/items`),
  suggestions: (id) => read<Suggestions>(`/api/workspaces/${id}/suggestions`),
  catalogItems: (query) => {
    const params = new URLSearchParams({ kind: query.kind, tool: query.tool, origin: String(query.origin) });
    return read<CatalogItem[]>(`/api/catalog/items?${params}`);
  },
  sources: () => read<Source[]>('/api/sources'),
  item: (id) => read<ItemDetail>(`/api/items/${id}`),
  refs: (id, workspace) => read<ItemRefs>(`/api/items/${id}/refs?workspace=${workspace}`),
  refOverride: (id, workspace, o) => read<ItemRefs>(`/api/items/${id}/refs/override?workspace=${workspace}`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(o),
  }),
  diff: (id, a, b) => read<Diff>(`/api/items/${id}/diff?a=${a}&b=${b}`),
  async blobText(sha) {
    const response = await fetch(`/api/blobs/${encodeURIComponent(sha)}`);
    if (!response.ok) throw new Error(await response.text());
    return response.text();
  },
  action: (req) => read<ActionResult>('/api/actions', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  }),
  backups: () => read<BackupRun[]>('/api/backups'),
  inventoryTargets: () => read<InventoryTarget[]>('/api/inventory/targets'),
  scanMachine: (req) => read<ScanResult[]>('/api/catalog/scan', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  }),
  importInventory: (file) => read<ScanResult>(`/api/catalog/import?name=${encodeURIComponent(file.name)}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: file,
  }),
};

export const ApiContext = createContext<ApiClient>(http);
export function useApi(): ApiClient { return useContext(ApiContext); }
