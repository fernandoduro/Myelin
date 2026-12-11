import type { WorkspaceItem } from '../api/types';

export type Selection = { kind: 'workspace'; id: number } | { kind: 'backups' };
export const kindOrder = ['skill', 'rule', 'memory', 'hook', 'plugin'];
export function stateLabel(row: Pick<WorkspaceItem, 'State'> & { Builtin?: string }): string {
  switch (row.State) {
    case 'unmanaged': return 'on disk · in catalog';
    case 'not_ingested': return 'not ingested';
    case 'builtin': return `built into ${row.Builtin}`;
    case 'found_here': return 'found here';
    case 'drift': return 'drift · edited on disk';
    case 'excluded': return 'excluded here';
    default: return row.State;
  }
}
export function groupByKind<T extends { Kind: string }>(rows: T[]): Array<{ kind: string; rows: T[] }> {
  const grouped = new Map<string, T[]>();
  rows.forEach(row => grouped.set(row.Kind, [...(grouped.get(row.Kind) || []), row]));
  return [...grouped.keys()].sort((a, b) => {
    const ai = kindOrder.indexOf(a), bi = kindOrder.indexOf(b);
    if (ai >= 0 && bi >= 0) return ai - bi;
    if (ai >= 0) return -1;
    if (bi >= 0) return 1;
    return a.localeCompare(b);
  }).map(kind => ({ kind, rows: grouped.get(kind)! }));
}
export function hideInactive<T extends { ItemID: number; State: string }>(rows: T[], showInactive: boolean, selectedId: number): T[] {
  return showInactive ? rows : rows.filter(row => row.State !== 'inactive' || (selectedId > 0 && row.ItemID === selectedId));
}
export function splitBuiltin<T extends { Kind: string; State?: string; Builtin?: string }>(rows: T[]): { rows: T[]; builtin: Array<{ tool: string; rows: T[] }> } {
  const builtin = new Map<string, T[]>();
  const rest: T[] = [];
  rows.forEach(row => row.State === 'builtin' ? builtin.set(row.Builtin || '', [...(builtin.get(row.Builtin || '') || []), row]) : rest.push(row));
  return { rows: rest, builtin: [...builtin.keys()].sort((a, b) => a.localeCompare(b)).map(tool => ({ tool, rows: builtin.get(tool)! })) };
}
