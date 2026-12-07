import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ApiContext, type ApiClient } from '../api/client';
import type { InventoryTarget } from '../api/types';
import { stubApi } from '../test-api';
import { ScanDialog, runCommand } from './ScanDialog';

const mac: InventoryTarget = { OS: 'darwin', Arch: 'arm64', Label: 'macOS (Apple Silicon)', File: 'agent-inventory-darwin-arm64', Available: true };
const win: InventoryTarget = { OS: 'windows', Arch: 'amd64', Label: 'Windows (x64)', File: 'agent-inventory-windows-amd64.exe', Available: false };
const linux: InventoryTarget = { OS: 'linux', Arch: 'amd64', Label: 'Linux (x64)', File: 'agent-inventory-linux-amd64', Available: true };

function setup(over: Partial<ApiClient>) {
  const api = { ...stubApi, inventoryTargets: vi.fn().mockResolvedValue([mac, win]), ...over } as ApiClient;
  const onShow = vi.fn();
  render(<ApiContext.Provider value={api}><ScanDialog onClose={vi.fn()} onShowInCatalog={onShow} /></ApiContext.Provider>);
  return { api, onShow };
}

test('run commands fit each system and carry --no-content when asked', () => {
  expect(runCommand(mac, false)).toBe('chmod +x agent-inventory-darwin-arm64 && xattr -d com.apple.quarantine agent-inventory-darwin-arm64 && ./agent-inventory-darwin-arm64');
  expect(runCommand(linux, true)).toBe('chmod +x agent-inventory-linux-amd64 && ./agent-inventory-linux-amd64 --no-content');
  expect(runCommand(win, false)).toBe('.\\agent-inventory-windows-amd64.exe');
});

test('scanning this machine sends the folder and links each result to the Catalog', async () => {
  const scanMachine = vi.fn().mockResolvedValue([
    { SourceID: 3, Label: 'this machine', Listed: 10, Ingested: 8, NewItems: 2, NewVersions: 1, Skipped: { 'built in': 2 } },
    { SourceID: 0, Label: 'set-repo branches', Listed: 0, Ingested: 0, NewItems: 0, NewVersions: 0, Skipped: {} },
  ]);
  const { onShow } = setup({ scanMachine });
  await userEvent.type(screen.getByRole('textbox', { name: /Also scan git repos/ }), '/repos');
  await userEvent.click(screen.getByRole('button', { name: 'Scan this machine' }));
  expect(scanMachine).toHaveBeenCalledWith({ ScanRoot: '/repos' });
  const list = await screen.findByRole('list', { name: 'Scan results' });
  expect(list).toHaveTextContent('this machine: 10 found, 8 in the catalog (2 new items, 1 new versions), 2 not ingested.');
  expect(within(list).getAllByRole('button', { name: 'Show in Catalog' })).toHaveLength(1);
  await userEvent.click(within(list).getByRole('button', { name: 'Show in Catalog' }));
  expect(onShow).toHaveBeenCalledWith(3);
});

test('another machine offers the download, says when a build lacks it, and imports a file', async () => {
  const importInventory = vi.fn().mockRejectedValueOnce(new Error('not an agent-inventory file')).mockResolvedValueOnce({ SourceID: 9, Label: 'inventory scan.json', Listed: 4, Ingested: 4, NewItems: 4, NewVersions: 0, Skipped: {} });
  const { onShow } = setup({ importInventory });
  await userEvent.click(screen.getByRole('tab', { name: 'Another machine' }));
  const download = await screen.findByRole('link', { name: 'Download agent-inventory-darwin-arm64' });
  expect(download).toHaveAttribute('href', '/api/inventory/darwin/arm64');
  await userEvent.click(screen.getByRole('checkbox', { name: /Leave out file contents/ }));
  expect(screen.getByLabelText('Run command')).toHaveTextContent('--no-content');
  await userEvent.selectOptions(screen.getByRole('combobox', { name: 'System' }), win.File);
  expect(screen.getByRole('alert')).toHaveTextContent('make build');
  expect(screen.queryByRole('link', { name: /Download/ })).toBeNull();
  const file = new File(['{}'], 'scan.json', { type: 'application/json' });
  await userEvent.upload(screen.getByLabelText('Import a scan'), file);
  expect(await screen.findByText('not an agent-inventory file')).toBeTruthy();
  await userEvent.upload(screen.getByLabelText('Import a scan'), file);
  await userEvent.click(await screen.findByRole('button', { name: 'Show in Catalog' }));
  expect(importInventory).toHaveBeenCalledTimes(2);
  expect(onShow).toHaveBeenCalledWith(9);
});
