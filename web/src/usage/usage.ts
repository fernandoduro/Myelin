import { useEffect, useState } from 'react';
import type { LoadUsage, ModelEffort, UsageCounts } from '../api/types';
import { useApi, type UsageFilter } from '../api/client';
import { fmtTokens } from '../format';

export const tips = {
  workspaceTokens: 'Tokens of the sessions that ran in this workspace in the chosen window: input, output and cache, as each tool recorded them. Global counts every session.',
  listed: "Sessions whose context carried this item: a skill's name and description in the skill list, or a rule's whole text. Counted from Claude Code and Codex sessions.",
  context: "Estimated tokens spent carrying it: its size in characters ÷ 4, times the model requests of each session that carried it. Most of it is cache reads, which cost less than fresh input. An estimate, not a bill.",
  used: 'Sessions that used the skill: Claude Code called it, or Codex read its SKILL.md. Rules have no use event, so they only show what carrying them cost.',
  usedTokens: 'Total tokens of the sessions that used it. Those sessions spent them on the whole task, not on this skill.',
  unused: 'Carried in these sessions and never used. A candidate to exclude here or deactivate. Sessions whose transcript was deleted before myelin read it are not counted.',
  window: 'Which sessions the token numbers count, by when they last ran.',
  model: 'Count only requests that ran on this model. Sessions with no such request drop out.',
  effort: 'Count only requests that ran at this effort, as the transcript recorded it. unknown: the transcript recorded none.',
  sort: 'Most context, least used puts first what costs the most to carry and is used the least: the items to cut first.',
};

export type UsageWindow = 30 | 0;

export const noFilter: UsageFilter = { model: '', effort: '' };

export const pairLabel = (p: Pick<ModelEffort, 'Model' | 'Effort'>) => `${p.Model} · ${p.Effort}`;

export const pairMatches = (p: ModelEffort, f: UsageFilter) => (!f.model || p.Model === f.model) && (!f.effort || p.Effort === f.effort);

export function useUsage(days: UsageWindow, reloads = 0, filter: UsageFilter = noFilter): { usage: LoadUsage | null; error: string } {
  const api = useApi();
  const [usage, setUsage] = useState<LoadUsage | null>(null);
  const [error, setError] = useState('');
  useEffect(() => {
    let live = true;
    void api.usage(days, filter).then(u => { if (live) { setUsage(u); setError(''); } }).catch(e => { if (live) { setUsage(null); setError(String(e)); } });
    return () => { live = false; };
  }, [api, days, reloads, filter.model, filter.effort]);
  return { usage, error };
}

/** Counts for one item: in one workspace, or across all of them when workspaceId is 0. */
export function countsFor(usage: LoadUsage | null, itemId: number, workspaceId = 0): UsageCounts | undefined {
  const item = usage?.Items.find(i => i.ItemID === itemId);
  if (!item || !workspaceId) return item;
  return item.ByWorkspace.find(w => w.WorkspaceID === workspaceId);
}

export function windowLabel(days: UsageWindow, filter: UsageFilter = noFilter): string {
  const pair = [filter.model, filter.effort].filter(Boolean).join(' · ');
  return `${days ? `last ${days} days` : 'all time'}${pair ? `, ${pair}` : ''}`;
}

export function sortByWaste<T>(rows: T[], counts: (row: T) => UsageCounts | undefined): T[] {
  const key = (row: T) => { const c = counts(row); return c ? [c.UsedSessions, -c.ContextTokens] : [Infinity, 0]; };
  return [...rows].sort((a, b) => { const [ua, ca] = key(a), [ub, cb] = key(b); return ua - ub || ca - cb; });
}

export function sessions(n: number): string { return n === 1 ? '1 session' : `${n} sessions`; }

export function badge(c: UsageCounts | undefined, kind: string): { text: string; tip: string } | null {
  if (!c) return null;
  if (kind === 'skill' || kind === 'plugin') {
    if (c.UsedSessions > 0) return { text: `used in ${sessions(c.UsedSessions)} · ~${fmtTokens(c.ContextTokens)} context tokens`, tip: `${tips.used} ${tips.context}` };
    if (c.ListedSessions > 0) return { text: `unused in ${sessions(c.ListedSessions)} · ~${fmtTokens(c.ContextTokens)} context tokens`, tip: `${tips.unused} ${tips.context}` };
    return null;
  }
  return c.ListedSessions > 0 ? { text: `~${fmtTokens(c.ContextTokens)} context tokens in ${sessions(c.ListedSessions)}`, tip: `${tips.listed} ${tips.context}` } : null;
}
