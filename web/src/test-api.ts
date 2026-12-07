import type { ApiClient } from './api/client';

const names: Array<keyof ApiClient> = ['groups', 'session', 'decide', 'deleteSession', 'workspaces', 'addWorkspace', 'workspaceItems', 'suggestions', 'catalogItems', 'sources', 'item', 'diff', 'blobText', 'action', 'backups', 'inventoryTargets', 'scanMachine', 'importInventory'];
export const stubApi = Object.fromEntries(names.map(name => [name, () => Promise.reject(new Error(`not stubbed: ${name}`))])) as unknown as ApiClient;
