import { expect, test } from '@playwright/test';

test('adding a skill offers what it uses', async ({ page }) => {
  await page.goto('/#/environment');
  await page.getByRole('navigation', { name: 'Main' }).getByRole('button', { name: 'Catalog' }).click();
  await page.getByRole('searchbox', { name: 'Search' }).fill('ship-notes');
  await page.getByRole('button', { name: /ship-notes/ }).click();
  await expect(page.getByRole('list', { name: 'Uses' })).toContainText('notes-style');
  await expect(page.getByRole('list', { name: 'External' })).toContainText('bin/ship.sh');
  await page.getByRole('combobox', { name: 'Project' }).selectOption({ label: 'example-app' });
  await page.getByRole('button', { name: 'Add to project' }).click();
  const dialog = page.getByRole('dialog', { name: 'Add ship-notes to project' });
  await expect(dialog.getByRole('checkbox', { name: /notes-style/ })).toBeChecked();
  await expect(dialog.getByRole('list', { name: 'Not in the catalog' })).toContainText('bin/ship.sh');
  await dialog.getByRole('button', { name: 'Add ship-notes and 1 dependency' }).click();
  await expect(dialog.getByText('Added ship-notes')).toBeVisible();
  await expect(dialog.getByText('Added notes-style')).toBeVisible();
});
