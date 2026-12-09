import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { GroupDetail } from './GroupDetail';
import { g, s } from './fixtures';

test('merge, rename and split send the legacy decisions', async () => {
  const onDecide = vi.fn();
  const a = g('claude:a', { Sessions: [s('claude:a'), s('claude:b')] });
  const other = g('claude:z', { Name: 'Other' });
  render(<GroupDetail group={a} groups={[a, other]} query="" onDecide={onDecide} onOpenSession={vi.fn()} onDelete={vi.fn()} />);
  await userEvent.click(screen.getByRole('button', { name: 'Merge into' }));
  expect(onDecide).toHaveBeenLastCalledWith([{ Kind: 'merge', A: 'claude:a', B: 'claude:z', Name: '' }]);
  await userEvent.type(screen.getByRole('textbox', { name: 'Group name' }), 'Feature X');
  await userEvent.click(screen.getByRole('button', { name: 'Rename' }));
  expect(onDecide).toHaveBeenLastCalledWith([{ Kind: 'name', A: 'claude:a', B: '', Name: 'Feature X' }]);
  await userEvent.click(screen.getByRole('checkbox', { name: 'Select claude:b' }));
  await userEvent.click(screen.getByRole('button', { name: 'Detach selected' }));
  expect(onDecide).toHaveBeenLastCalledWith([{ Kind: 'detach', A: 'claude:b', B: '', Name: '' }]);
});

test('sessions show their main model and effort; the group totals each pair', async () => {
  const pairs = [{ Model: 'claude-sonnet-5-5', Effort: 'low', Calls: 9, Tokens: 900 }, { Model: 'claude-haiku-5-5', Effort: 'unknown', Calls: 1, Tokens: 100 }];
  const a = g('claude:a', { Sessions: [{ ...s('claude:a'), Pairs: pairs }], Totals: { ...g('x').Totals, ByModelEffort: pairs } });
  const onOpen = vi.fn(() => Promise.resolve({ ID: 'claude:a', Provider: 'claude', Title: 'A', Cwd: '', Branch: '', Start: '', End: '', Card: 'card',
    Usage: [{ Model: 'claude-sonnet-5-5', Effort: 'low', BillingProvider: 'anthropic', Input: 5, Output: 1, CacheRead: 0, CacheWrite: 0, Reasoning: 0, Calls: 9 }] }));
  render(<GroupDetail group={a} groups={[a]} query="" filter={{ model: '', effort: 'low' }} onDecide={vi.fn()} onOpenSession={onOpen} onDelete={vi.fn()} />);
  const row = screen.getByRole('button', { name: 'claude:a' }).closest('tr')!;
  expect(row).toHaveTextContent('claude-sonnet-5-5 · low +1');
  expect(row).toHaveClass('hit');
  const totals = screen.getByRole('heading', { name: 'By model and effort' }).nextElementSibling!;
  expect(totals).toHaveTextContent('claude-haiku-5-5unknown1100');
  expect(screen.getAllByRole('cell', { name: 'low' })).toHaveLength(1);
  await userEvent.click(screen.getByRole('button', { name: 'claude:a' }));
  expect(await screen.findAllByRole('cell', { name: 'low' })).toHaveLength(2);
});

test('an active filter says how many sessions match while the group shows all of them', () => {
  const low = { Model: 'claude-haiku-5-5', Effort: 'low', Calls: 2, Tokens: 20 };
  const medium = { Model: 'claude-opus-5-5', Effort: 'medium', Calls: 9, Tokens: 900 };
  const a = g('claude:a', { Sessions: [{ ...s('claude:a'), Pairs: [medium] }, { ...s('claude:b'), Pairs: [low] }, { ...s('claude:c'), Pairs: [medium] }], Totals: { ...g('x').Totals, ByModelEffort: [medium, low] } });
  const { rerender } = render(<GroupDetail group={a} groups={[a]} query="" filter={{ model: '', effort: 'low' }} onDecide={vi.fn()} onOpenSession={vi.fn()} onDelete={vi.fn()} />);
  expect(screen.getByText('Effort low matches 1 of 3 sessions, highlighted. Showing all.')).toBeInTheDocument();
  expect(screen.getAllByRole('row').filter(row => row.classList.contains('hit')).map(row => row.textContent)).toEqual([expect.stringContaining('claude:b'), expect.stringContaining('claude-haiku-5-5low')]);
  rerender(<GroupDetail group={a} groups={[a]} query="" onDecide={vi.fn()} onOpenSession={vi.fn()} onDelete={vi.fn()} />);
  expect(screen.queryByText(/matches/)).toBeNull();
});
