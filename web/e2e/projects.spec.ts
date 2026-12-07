import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { expect, test } from '@playwright/test';

test('a folder typed into the Project list becomes a workspace', async ({ page }) => {
  const dir = mkdtempSync(join(tmpdir(), 'myelin-e2e-folder-'));
  await page.goto('/#/environment');
  await page.getByRole('navigation', { name: 'Main' }).getByRole('button', { name: 'Catalog' }).click();
  await page.getByRole('button', { name: /release-notes/ }).click();
  const project = page.getByRole('combobox', { name: 'Project' });
  await project.selectOption({ label: 'Add a folder…' });
  await page.getByRole('textbox', { name: 'Folder path' }).fill(join(dir, 'missing'));
  await page.getByRole('button', { name: 'Add folder' }).click();
  await expect(page.getByRole('alert')).toContainText('does not exist');
  await page.getByRole('textbox', { name: 'Folder path' }).fill(dir);
  await page.getByRole('button', { name: 'Add folder' }).click();
  await expect(project.locator('option:checked')).toHaveText(basename(dir));
  await page.getByRole('navigation', { name: 'Main' }).getByRole('button', { name: 'Environment' }).click();
  await expect(page.getByRole('navigation', { name: 'Workspaces' }).getByRole('button', { name: new RegExp(basename(dir)) })).toBeVisible();
});
