import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { expect, test } from '@playwright/test';

test('Scan a machine scans here, downloads a scanner and imports a file into the Catalog', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Scan a machine' }).click();
  const dialog = page.getByRole('dialog', { name: 'Scan a machine' });
  await dialog.getByRole('button', { name: 'Scan this machine' }).click();
  await expect(dialog.getByRole('list', { name: 'Scan results' })).toContainText('this machine:');

  await dialog.getByRole('tab', { name: 'Another machine' }).click();
  await dialog.getByRole('combobox', { name: 'System' }).selectOption({ label: 'Linux (x64)' });
  const [download] = await Promise.all([page.waitForEvent('download'), dialog.getByRole('link', { name: 'Download agent-inventory-linux-amd64' }).click()]);
  expect(download.suggestedFilename()).toBe('agent-inventory-linux-amd64');
  const binary = readFileSync(await download.path());
  expect(binary.length).toBeGreaterThan(1_000_000);
  expect(binary.subarray(0, 4).toString('latin1')).toBe('\x7fELF');

  await dialog.getByLabel('Import a scan').setInputFiles(fileURLToPath(new URL('../../testdata/e2e/teammate.json', import.meta.url)));
  const result = dialog.getByRole('list', { name: 'Scan results' });
  await expect(result).toContainText('inventory teammate.json:');
  await result.getByRole('button', { name: 'Show in Catalog' }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page).toHaveURL(/#\/catalog\?origin=\d+$/);
  await expect(page.getByRole('button', { name: 'Catalog' })).toHaveAttribute('aria-current', 'page');
  await expect(page.getByText(/^\d+ items$/)).not.toHaveText('0 items');
});
