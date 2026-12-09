import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ItemUsage, LoadUsage, UsageCounts } from '../api/types';
import { ItemList } from '../environment/ItemList';
import { Tip } from './Tip';
import { UsageSection } from './UsageSection';
import { badge, countsFor, sortByWaste, tips } from './usage';

const counts = (over: Partial<UsageCounts>): UsageCounts => ({ ListedSessions: 0, ContextTokens: 0, UsedSessions: 0, Uses: 0, UsedTokens: 0, LastUsed: '0001-01-01T00:00:00Z', ...over });
const item: ItemUsage = { ItemID: 7, ...counts({ ListedSessions: 12, ContextTokens: 48000, UsedSessions: 2, Uses: 3, UsedTokens: 900000, LastUsed: '2026-12-01T10:00:00Z' }),
  ByWorkspace: [{ WorkspaceID: 1, ...counts({ ListedSessions: 4, ContextTokens: 16000 }) }, { WorkspaceID: 2, ...counts({ ListedSessions: 8, ContextTokens: 32000, UsedSessions: 2 }) }] };
const usage: LoadUsage = { Since: '', Workspaces: [], Items: [item], Models: [], Efforts: [] };

test('counts are per workspace, or totals when no workspace is given', () => {
  expect(countsFor(usage, 7)?.ListedSessions).toBe(12);
  expect(countsFor(usage, 7, 1)?.ContextTokens).toBe(16000);
  expect(countsFor(usage, 7, 3)).toBeUndefined();
  expect(countsFor(null, 7)).toBeUndefined();
});

test('most context, least used: unused heavy items first, items without data last', () => {
  const rows = [{ id: 1, c: counts({ UsedSessions: 3, ContextTokens: 900 }) }, { id: 2, c: undefined }, { id: 3, c: counts({ ContextTokens: 10 }) }, { id: 4, c: counts({ ContextTokens: 500 }) }];
  expect(sortByWaste(rows, r => r.c).map(r => r.id)).toEqual([4, 3, 1, 2]);
});

test('badges say whether a skill was used; rules only show what carrying them cost', () => {
  expect(badge(counts({ ListedSessions: 5, ContextTokens: 2500 }), 'skill')?.text).toBe('unused in 5 sessions · ~2.5k context tokens');
  expect(badge(counts({ ListedSessions: 5, ContextTokens: 2500, UsedSessions: 1 }), 'skill')?.text).toBe('used in 1 session · ~2.5k context tokens');
  expect(badge(counts({ ListedSessions: 5, ContextTokens: 2500 }), 'rule')?.text).toBe('~2.5k context tokens in 5 sessions');
  expect(badge(undefined, 'skill')).toBeNull();
});

test('item rows carry the badge with its tip, and the tip stays out of the button name', async () => {
  const row = { ItemID: 7, Kind: 'skill', Name: 'code-review', Description: '', Tools: ['Claude'], State: 'active', Reason: '', Builtin: '', Paths: [], PlacementID: 1, VersionID: 1 };
  render(<ItemList rows={[row]} onSelect={() => {}} counts={id => countsFor(usage, id, 1)} />);
  expect(screen.getByRole('button', { name: 'code-reviewClaudeunused in 4 sessions · ~16.0k context tokensactive' })).toBeInTheDocument();
  expect(screen.queryByRole('tooltip')).toBeNull();
  await userEvent.hover(screen.getByText('unused in 4 sessions · ~16.0k context tokens'));
  expect(screen.getByRole('tooltip')).toHaveTextContent(tips.unused);
  await userEvent.unhover(screen.getByText('unused in 4 sessions · ~16.0k context tokens'));
  expect(screen.queryByRole('tooltip')).toBeNull();
});

test('the usage section explains each number on hover and splits by workspace', () => {
  const workspaces = [{ ID: 1, Key: 'global', Name: 'Global', Remote: '', Global: true, Paths: [], Counts: {}, TakenOver: {}, LastSessionAt: '' }, { ID: 2, Key: 'github.com/acme/api', Name: 'acme-api', Remote: '', Global: false, Paths: [], Counts: {}, TakenOver: {}, LastSessionAt: '' }];
  render(<UsageSection usage={item} kind="skill" workspaces={workspaces} days={30} />);
  expect(screen.getByRole('heading', { name: 'Usage, last 30 days' })).toBeInTheDocument();
  expect(screen.getByText('48.0k')).toBeInTheDocument();
  expect(screen.getByText('2 sessions, last 2026-12-01')).toBeInTheDocument();
  expect(screen.getByText('12 sessions')).toBeInTheDocument();
  expect(screen.getByText('Context tokens (est.)')).toHaveAccessibleDescription(tips.context);
  expect(screen.getByRole('row', { name: /acme-api 8 32.0k 2/ })).toBeInTheDocument();
  render(<UsageSection usage={item} kind="rule" workspaces={workspaces} days={0} />);
  expect(screen.getAllByText('Used in')).toHaveLength(1);
});

test('a tip closes on Escape and on scroll', async () => {
  render(<Tip text="what it counts">Context</Tip>);
  await userEvent.hover(screen.getByText('Context'));
  expect(screen.getByRole('tooltip')).toBeInTheDocument();
  await userEvent.keyboard('{Escape}');
  expect(screen.queryByRole('tooltip')).toBeNull();
  await userEvent.hover(screen.getByText('Context'));
  fireEvent.scroll(window);
  expect(screen.queryByRole('tooltip')).toBeNull();
});

test('a badge tip describes its row button and shows when the button gets keyboard focus', async () => {
  const row = { ItemID: 7, Kind: 'skill', Name: 'code-review', Description: '', Tools: ['Claude'], State: 'active', Reason: '', Builtin: '', Paths: [], PlacementID: 1, VersionID: 1 };
  render(<ItemList rows={[row]} onSelect={() => {}} counts={id => countsFor(usage, id, 1)} />);
  const button = screen.getByRole('button');
  expect(button).toHaveAccessibleDescription(`${tips.unused} ${tips.context}`);
  await userEvent.tab();
  expect(button).toHaveFocus();
  expect(screen.getByRole('tooltip')).toHaveTextContent(tips.unused);
});

test('the usage heading names an active model and effort filter', () => {
  render(<UsageSection usage={item} kind="skill" workspaces={[]} days={0} filter={{ model: 'claude-opus-5-5', effort: 'medium' }} />);
  expect(screen.getByRole('heading', { name: 'Usage, all time, claude-opus-5-5 · medium' })).toBeInTheDocument();
});
