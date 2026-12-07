import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { DeleteSessionDialog } from './DeleteSessionDialog';
import { s } from './fixtures';

test('remove keeps the transcript and is the only choice when deletion is unavailable', async () => {
  const onDelete = vi.fn().mockResolvedValue(undefined);
  const onClose = vi.fn();
  render(<DeleteSessionDialog session={{ ...s('claude:a'), SourcePath: '/t/a.jsonl', CanDeleteTranscript: false }} onDelete={onDelete} onClose={onClose} />);
  expect(screen.queryByRole('button', { name: 'Delete transcript…' })).toBeNull();
  await userEvent.click(screen.getByRole('button', { name: 'Remove from myelin' }));
  expect(onDelete).toHaveBeenCalledWith({ ID: 'claude:a', DeleteTranscript: false });
  expect(onClose).toHaveBeenCalled();
});

test('transcript deletion needs a second confirmation and shows failures', async () => {
  const onDelete = vi.fn().mockRejectedValue(new Error('source file contains multiple sessions'));
  const onClose = vi.fn();
  render(<DeleteSessionDialog session={{ ...s('claude:a'), SourcePath: '/t/a.jsonl', CanDeleteTranscript: true }} onDelete={onDelete} onClose={onClose} />);
  await userEvent.click(screen.getByRole('button', { name: 'Delete transcript…' }));
  expect(onDelete).not.toHaveBeenCalled();
  await userEvent.click(screen.getByRole('button', { name: 'Delete permanently' }));
  expect(onDelete).toHaveBeenCalledWith({ ID: 'claude:a', DeleteTranscript: true });
  expect(await screen.findByText('source file contains multiple sessions')).toBeTruthy();
  expect(onClose).not.toHaveBeenCalled();
});
