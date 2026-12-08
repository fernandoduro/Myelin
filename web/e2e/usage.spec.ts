import { expect, test } from '@playwright/test';

test('a skill the session carried and used shows its usage, with a tip for each number', async ({ page }) => {
  await page.goto('/#/catalog');
  await page.getByRole('combobox', { name: 'Token window' }).selectOption('0');
  const row = page.getByRole('button', { name: /^release-notes/ });
  await expect(row).toContainText('used in 1 session · ~16 context tokens');
  await row.click();
  await expect(page.getByRole('heading', { name: 'Usage, all time' })).toBeVisible();
  await expect(page.locator('.usage-totals')).toContainText('1 session, last 2026-11-01');
  await page.getByText('Context tokens (est.)').hover();
  await expect(page.getByRole('tooltip')).toContainText('its size in characters ÷ 4');

  await page.goto('/#/environment');
  await page.getByRole('combobox', { name: 'Token window' }).selectOption('0');
  await expect(page.getByRole('navigation', { name: 'Workspaces' }).getByRole('button', { name: /^Global/ })).toContainText('1.5k tokens');
});
