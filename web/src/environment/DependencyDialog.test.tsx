import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ApiContext } from '../api/client';
import { stubApi } from '../test-api';
import { DependencyDialog } from './DependencyDialog';

const ok = { Action: 'add_to_project', Refused: '', Run: 'r', BackupDir: '', Digest: '', DryRun: false, Changes: [], Warnings: [], Backups: [], Commands: [] };
const edge = (ItemID: number, Name: string, extra = {}) => ({ ItemID, Key: `skill:${Name}`, Name, Kind: 'skill', Tools: ['Claude', 'Codex'], Forms: ['slash'], Evidence: 'SKILL.md:4', Manual: false, Placed: false, ...extra });
const refs = { Uses: [edge(2, 'triage-findings'), edge(3, 'publish', { Tools: ['Codex'] }), edge(4, 'queue', { Placed: true })], UsedBy: [], Dropped: [],
  External: [{ Text: 'bin/monorepo/x.sh', Kind: 'path', Evidence: 'SKILL.md:9', Present: false }, { Text: 'bin/ok.sh', Kind: 'path', Evidence: 'SKILL.md:10', Present: true }] };

function show(api: object, onPlain = vi.fn(), onClose = vi.fn()) {
  render(<ApiContext.Provider value={{ ...stubApi, ...api }}><DependencyDialog itemId={1} name="review-pr" workspaceId={7} tools={['Claude']} onPlain={onPlain} onClose={onClose} /></ApiContext.Provider>);
}

test('places the skill and the ticked dependencies', async () => {
  const action = vi.fn().mockResolvedValue(ok);
  const refsFn = vi.fn().mockResolvedValue(refs);
  const onClose = vi.fn();
  show({ refs: refsFn, action }, vi.fn(), onClose);
  expect(await screen.findByRole('checkbox', { name: /triage-findings/ })).toBeChecked();
  expect(refsFn).toHaveBeenCalledWith(1, 7);
  expect(screen.getByRole('checkbox', { name: /queue/ })).toBeDisabled();
  const warnings = screen.getByRole('list', { name: 'Not in the catalog' });
  expect(warnings).toHaveTextContent('bin/monorepo/x.sh');
  expect(warnings).not.toHaveTextContent('bin/ok.sh');
  await userEvent.click(screen.getByRole('button', { name: 'Add review-pr and 2 dependencies' }));
  expect(action).toHaveBeenCalledTimes(2);
  expect(action).toHaveBeenNthCalledWith(1, expect.objectContaining({ Action: 'add_to_project', ItemID: 1, WorkspaceID: 7, Tools: ['Claude'], DryRun: false }));
  expect(action).toHaveBeenNthCalledWith(2, expect.objectContaining({ ItemID: 2, Tools: ['Claude'] }));
  expect(await screen.findByText('Added review-pr')).toBeInTheDocument();
  expect(screen.getByText('Added triage-findings')).toBeInTheDocument();
  expect(screen.getByText('Kept publish: supports none of Claude')).toBeInTheDocument();
  await userEvent.click(screen.getByRole('button', { name: 'Close' }));
  expect(onClose).toHaveBeenCalledWith(true);
});

test('unticking a dependency leaves it out', async () => {
  const action = vi.fn().mockResolvedValue(ok);
  show({ refs: vi.fn().mockResolvedValue(refs), action });
  await userEvent.click(await screen.findByRole('checkbox', { name: /triage-findings/ }));
  await userEvent.click(screen.getByRole('checkbox', { name: /publish/ }));
  await userEvent.click(screen.getByRole('button', { name: 'Add review-pr' }));
  expect(action).toHaveBeenCalledTimes(1);
});

test('a refused dependency does not stop the others', async () => {
  const action = vi.fn().mockResolvedValueOnce(ok).mockResolvedValueOnce({ ...ok, Refused: 'no project location' }).mockResolvedValueOnce(ok);
  show({ refs: vi.fn().mockResolvedValue({ ...refs, Uses: [edge(2, 'triage-findings'), edge(5, 'walkthrough')] }), action });
  await userEvent.click(await screen.findByRole('button', { name: 'Add review-pr and 2 dependencies' }));
  expect(await screen.findByText('Kept triage-findings: no project location')).toBeInTheDocument();
  expect(screen.getByText('Added walkthrough')).toBeInTheDocument();
});

test.each([
  ['no dependencies', () => vi.fn().mockResolvedValue({ Uses: [edge(4, 'queue', { Placed: true })], UsedBy: [], Dropped: [], External: [{ Text: 'bin/ok.sh', Kind: 'path', Evidence: '', Present: true }] })],
  ['refs error', () => vi.fn().mockRejectedValue(new Error('boom'))],
])('falls back to the plain flow: %s', async (_, refsFn) => {
  const onPlain = vi.fn();
  show({ refs: refsFn() }, onPlain);
  await vi.waitFor(() => expect(onPlain).toHaveBeenCalledTimes(1));
  expect(screen.queryByRole('dialog')).toBeNull();
});
