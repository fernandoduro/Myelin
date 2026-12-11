import { expect, test } from '@playwright/test';

test('Environment shows workspaces, source states and a version diff', async ({ page }) => {
  await page.goto('/#/environment');
  const workspaces = page.getByRole('navigation', { name: 'Workspaces' });
  await expect(workspaces.getByRole('button').nth(0)).toContainText('Global');
  await workspaces.getByRole('button', { name: /Global/ }).click();
  const releaseNotes = page.getByRole('button', { name: /release-notes/ });
  await expect(releaseNotes).toContainText('on disk · in catalog');
  const skillInstaller = page.getByRole('button', { name: /skill-installer/ });
  await expect(skillInstaller).toBeHidden();
  await page.getByText(/^Built into Codex \(\d+\)$/).click();
  await expect(skillInstaller).toBeVisible();
  await expect(skillInstaller).not.toContainText('built into');
  await expect(page.getByRole('button', { name: /branch-only/ })).toContainText('found here');
  await releaseNotes.click();
  await expect(page.getByRole('heading', { name: 'release-notes', level: 2 })).toBeVisible();
  await expect(page.getByText(/teammate@teammate-laptop/)).toBeVisible();
  await page.getByRole('button', { name: 'Compare' }).click();
  await expect(page.getByRole('table', { name: 'diff SKILL.md' }).locator('tr.op-replace')).toContainText('Teammate version.');
  await workspaces.getByRole('button', { name: /example-app/ }).click();
  await expect(page.getByRole('button', { name: /AGENTS\.md/ })).toContainText('on disk · in catalog');
  await page.getByRole('navigation', { name: 'Main' }).getByRole('button', { name: 'Catalog' }).click();
  await expect(workspaces).toHaveCount(0);
  await page.getByRole('searchbox', { name: 'Search' }).fill('pr-rev');
  await expect(page.getByRole('button', { name: /pr-review/ })).toBeVisible();
  await expect(page.getByRole('button', { name: /typescript\.mdc/ })).toHaveCount(0);
  await page.getByRole('searchbox', { name: 'Search' }).fill('');
  await page.getByRole('combobox', { name: 'Tool' }).selectOption('Cursor');
  await expect(page.getByRole('button', { name: /typescript\.mdc/ })).toBeVisible();
  await expect(page.getByRole('button', { name: /CLAUDE\.md/ })).toHaveCount(0);
  await page.getByRole('combobox', { name: 'Tool' }).selectOption('');
  await page.getByRole('combobox', { name: 'Origin' }).selectOption('teammate@teammate-laptop');
  await expect(page.getByRole('button', { name: /pr-review/ })).toBeVisible();
  await expect(page.getByRole('button', { name: /typescript\.mdc/ })).toHaveCount(0);
});

for (const [workspace, name] of [['Global', 'settings.json'], ['example-app', 'scratch']]) {
  test(`Environment hides ${name} until its not-ingested group opens`, async ({ page }) => {
    await page.goto('/#/environment');
    await page.getByRole('navigation', { name: 'Workspaces' }).getByRole('button', { name: new RegExp(workspace) }).click();
    const item = page.locator('.item-list button').filter({ has: page.getByText(name, { exact: true }) });
    await expect(item).toHaveCount(1);
    await expect(item).toBeHidden();
    const group = page.locator('.item-list details.builtin-group').filter({ has: page.getByText(name, { exact: true }) });
    await group.locator('summary').filter({ hasText: /^Not ingested/ }).click();
    await expect(item).toBeVisible();
    await expect(item).toHaveText(name);
    await expect(item).toBeDisabled();
  });
}
