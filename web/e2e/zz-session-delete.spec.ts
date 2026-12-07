import { existsSync } from 'node:fs';
import { expect, test } from '@playwright/test';

// Runs last: it permanently deletes the one seeded session the other specs read.
test('Delete removes the seeded transcript after a second confirmation', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: /Release notes for example-app|E2E rename/ }).click();
  await page.getByRole('button', { name: /^Delete / }).first().click();
  const dialog = page.getByRole('dialog', { name: 'Delete session' });
  const source = (await dialog.locator('code').textContent()) ?? '';
  expect(source).toMatch(/\.jsonl$/);
  expect(existsSync(source)).toBe(true);
  await dialog.getByRole('button', { name: 'Delete transcript…' }).click();
  await expect(dialog.getByRole('alert')).toContainText('cannot be undone');
  await dialog.getByRole('button', { name: 'Back' }).click();
  await dialog.getByRole('button', { name: 'Delete transcript…' }).click();
  await dialog.getByRole('button', { name: 'Delete permanently' }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText(/0 groups/)).toBeVisible();
  expect(existsSync(source)).toBe(false);
  await page.reload();
  await expect(page.getByText(/0 groups/)).toBeVisible();
});
