import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ItemList } from './ItemList';

const row = (over: object) => ({ ItemID: 1, Kind: 'skill', Name: 'release-notes', Description: '', Tools: ['Claude', 'Codex'], State: 'unmanaged', Reason: '', Builtin: '', Paths: [], PlacementID: 0, VersionID: 0, ...over });
test('items group by kind and select by item ID', async () => {
  const onSelect = vi.fn();
  render(<ItemList rows={[row({}), row({ ItemID: 2, Kind: 'hook', Name: 'guard.sh' })]} onSelect={onSelect} />);
  expect(screen.getByRole('heading', { name: 'Skills (1)' })).toBeInTheDocument();
  expect(screen.getByRole('heading', { name: 'Hooks (1)' })).toBeInTheDocument();
  await userEvent.click(screen.getByRole('button', { name: /release-notes/ }));
  expect(onSelect).toHaveBeenCalledWith(1);
});

test('not-ingested rows collapse by reason after builtin groups in each kind', () => {
  render(<ItemList rows={[
    row({}),
    row({ ItemID: 0, Name: 'scratch', State: 'not_ingested', Reason: 'unsupported' }),
    row({ ItemID: 0, Name: 'plan', State: 'builtin', Builtin: 'Hermes' }),
    row({ ItemID: 0, Name: 'draft', State: 'not_ingested', Reason: 'unsupported' }),
    row({ ItemID: 0, Name: 'config', State: 'not_ingested', Reason: 'config file' }),
    row({ ItemID: 0, Name: 'unknown', State: 'not_ingested' }),
    row({ ItemID: 0, Kind: 'hook', Name: 'guard.sh', State: 'not_ingested', Reason: 'config file' }),
  ]} onSelect={() => {}} />);
  expect([...screen.getAllByRole('heading')].map(h => h.textContent)).toEqual(['Skills (1)', 'Hooks (0)']);
  expect([...document.querySelectorAll('.builtin-group summary')].map(s => s.textContent)).toEqual([
    'Built into Hermes (1)', 'Not ingested (1)', 'Not ingested · config file (1)', 'Not ingested · unsupported (2)', 'Not ingested · config file (1)',
  ]);
  expect([...document.querySelectorAll('details')].every(d => !d.open)).toBe(true);
  const scratch = screen.getByRole('button', { name: /scratch/, hidden: true });
  expect(scratch).toHaveTextContent(/^scratch$/);
  expect(scratch).toBeDisabled();
});

test('catalog rows show placements, source state and pins', () => {
  const item = { ID: 4, Key: 'skill:create-pr', Kind: 'skill', Name: 'create-pr', Description: '', Tools: ['Claude'], Versions: 2, Origins: [], Source: '/fixture/edit/create-pr', SourceState: 'newer', SourceError: '',
    LastSessionAt: '', Placements: [{ WorkspaceID: 1, Workspace: 'Global', State: 'active', Follow: false, Behind: true }] };
  render(<ItemList rows={[item]} onSelect={() => {}} />);
  const row = screen.getByRole('button', { name: /create-pr/ });
  expect(row).toHaveTextContent('Global');
  expect(row).toHaveTextContent('newer in source');
  expect(row).toHaveTextContent('pinned');
});

test('unplaced catalog rows say so', () => {
  const item = { ID: 5, Key: 'skill:x', Kind: 'skill', Name: 'x', Description: '', Tools: [], Versions: 1, Origins: [], Source: '', SourceState: 'missing', SourceError: '', LastSessionAt: '', Placements: [] };
  render(<ItemList rows={[item]} onSelect={() => {}} />);
  expect(screen.getByRole('button', { name: /x/ })).toHaveTextContent('not placed');
  expect(screen.getByRole('button', { name: /x/ })).toHaveTextContent('source missing');
});

test('catalog rows flag an unreadable edit location', () => {
  const item = { ID: 6, Key: 'skill:y', Kind: 'skill', Name: 'y', Description: '', Tools: [], Versions: 1, Origins: [], Source: '/fixture/edit/y', SourceState: 'unreadable', SourceError: 'permission denied', LastSessionAt: '', Placements: [] };
  render(<ItemList rows={[item]} onSelect={() => {}} />);
  expect(screen.getByRole('button', { name: /y/ })).toHaveTextContent('unreadable');
});

test('catalog rows flag an edit location that matches an earlier version', () => {
  const item = { ID: 7, Key: 'skill:z', Kind: 'skill', Name: 'z', Description: '', Tools: [], Versions: 2, Origins: [], Source: '/fixture/edit/z', SourceState: 'older', SourceError: '', LastSessionAt: '', Placements: [] };
  render(<ItemList rows={[item]} onSelect={() => {}} />);
  const row = screen.getByRole('button', { name: /z/ });
  expect(row).toHaveTextContent('older in source');
  expect(row).not.toHaveTextContent('newer in source');
});

test('inactive workspace rows do not name the tools they used to load in', () => {
  render(<ItemList rows={[row({ Name: 'aws-auth', State: 'inactive' })]} onSelect={() => {}} />);
  const button = screen.getByRole('button', { name: /aws-auth/ });
  expect(button).toHaveTextContent('inactive');
  expect(button).not.toHaveTextContent('Claude + Codex');
});

test('builtin rows collapse into one group per tool that the kind heading does not count', () => {
  render(<ItemList rows={[row({}), row({ ItemID: 0, Name: 'plan', State: 'builtin', Builtin: 'Hermes', Tools: [] }), row({ ItemID: 0, Name: 'skill-installer', State: 'builtin', Builtin: 'Codex', Tools: [] }), row({ ItemID: 0, Name: 'debug', State: 'builtin', Builtin: 'Hermes', Tools: [] })]} onSelect={() => {}} />);
  expect(screen.getByRole('heading', { name: 'Skills (1)' })).toBeInTheDocument();
  expect([...document.querySelectorAll('summary')].map(s => s.textContent)).toEqual(['Built into Codex (1)', 'Built into Hermes (2)']);
  expect([...document.querySelectorAll('details')].map(d => d.open)).toEqual([false, false]);
  expect(screen.getByRole('button', { name: /plan/, hidden: true }).closest('details')).toHaveTextContent('Built into Hermes');
  expect(screen.getByRole('button', { name: /plan/, hidden: true })).not.toHaveTextContent('built into');
});

test('the group holding the selected builtin item is open', () => {
  render(<ItemList rows={[row({ ItemID: 9, Name: 'plan', State: 'builtin', Builtin: 'Hermes' }), row({ ItemID: 0, Name: 'skill-installer', State: 'builtin', Builtin: 'Codex' })]} selectedId={9} onSelect={() => {}} />);
  expect(screen.getByRole('button', { name: /plan/ }).closest('details')!.open).toBe(true);
  expect(screen.getByRole('button', { name: /skill-installer/, hidden: true }).closest('details')!.open).toBe(false);
});
