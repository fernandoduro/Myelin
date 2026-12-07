import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ApiContext } from '../api/client';
import { stubApi } from '../test-api';
import { RefsSection } from './RefsSection';

const edge = (ItemID: number, Name: string) => ({ ItemID, Key: `skill:${Name}`, Name, Kind: 'skill', Tools: ['Claude'], Forms: ['slash'], Evidence: 'SKILL.md:4', Manual: false, Placed: false });
const refs = { Uses: [edge(2, 'triage-findings')], UsedBy: [edge(3, 'review-pr-queue')], Dropped: [edge(4, 'diff')], External: [{ Text: 'bin/monorepo/x.sh', Kind: 'path', Evidence: 'SKILL.md:9' }] };

test('lists references and sends overrides', async () => {
  const refOverride = vi.fn().mockResolvedValue(refs);
  const api = { ...stubApi, refs: vi.fn().mockResolvedValue(refs), refOverride, catalogItems: vi.fn().mockResolvedValue([]) };
  const onSelect = vi.fn(); const onOpen = vi.fn();
  render(<ApiContext.Provider value={api}><RefsSection itemId={1} onSelect={onSelect} onOpen={onOpen} /></ApiContext.Provider>);
  expect(await screen.findByRole('list', { name: 'Uses' })).toHaveTextContent('triage-findings');
  expect(screen.getByRole('list', { name: 'Used by' })).toHaveTextContent('review-pr-queue');
  expect(screen.getByRole('list', { name: 'External' })).toHaveTextContent('bin/monorepo/x.sh');
  await userEvent.click(screen.getByRole('button', { name: 'triage-findings' }));
  expect(onSelect).toHaveBeenCalledWith(2);
  await userEvent.click(screen.getAllByRole('button', { name: 'SKILL.md:4' })[0]);
  expect(onOpen).toHaveBeenCalledWith('SKILL.md');
  await userEvent.click(screen.getByRole('button', { name: 'Not a dependency: triage-findings' }));
  expect(refOverride).toHaveBeenCalledWith(1, 0, { TargetKey: 'skill:triage-findings', Verdict: 'drop' });
  await userEvent.click(screen.getByRole('button', { name: 'Restore: diff' }));
  expect(refOverride).toHaveBeenLastCalledWith(1, 0, { TargetKey: 'skill:diff', Verdict: '' });
});

test('adds a manual dependency from the catalog', async () => {
  const refOverride = vi.fn().mockResolvedValue(refs);
  const api = { ...stubApi, refs: vi.fn().mockResolvedValue(refs), refOverride,
    catalogItems: vi.fn().mockResolvedValue([{ ID: 9, Key: 'skill:create-pr', Kind: 'skill', Name: 'create-pr' }, { ID: 1, Key: 'skill:self', Kind: 'skill', Name: 'self' }]) };
  render(<ApiContext.Provider value={api}><RefsSection itemId={1} onSelect={vi.fn()} onOpen={vi.fn()} /></ApiContext.Provider>);
  const select = await screen.findByRole('combobox', { name: 'Add dependency' });
  await screen.findByRole('option', { name: /create-pr/ });
  expect(screen.queryByRole('option', { name: /self/ })).toBeNull();
  await userEvent.selectOptions(select, 'skill:create-pr');
  await userEvent.click(screen.getByRole('button', { name: 'Add' }));
  expect(refOverride).toHaveBeenCalledWith(1, 0, { TargetKey: 'skill:create-pr', Verdict: 'add' });
});

test('shows a load error in place', async () => {
  const api = { ...stubApi, refs: vi.fn().mockRejectedValue(new Error('boom')), catalogItems: vi.fn().mockResolvedValue([]) };
  render(<ApiContext.Provider value={api}><RefsSection itemId={1} onSelect={vi.fn()} onOpen={vi.fn()} /></ApiContext.Provider>);
  expect(await screen.findByRole('alert')).toHaveTextContent('boom');
});
