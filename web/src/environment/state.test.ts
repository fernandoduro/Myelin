import { groupByKind, hideInactive, splitGroups, stateLabel } from './state';

test('workspace states explain whether an item is usable from this location', () => {
  const row = { ItemID: 0, Kind: 'skill', Name: 'x', Description: '', Tools: [], State: 'builtin', Reason: '', Builtin: 'Codex', Paths: [], PlacementID: 0, VersionID: 0 };
  expect(stateLabel(row)).toBe('built into Codex');
  expect(stateLabel({ ...row, State: 'unmanaged' })).toBe('on disk · in catalog');
  expect(stateLabel({ ...row, State: 'found_here' })).toBe('found here');
  expect(stateLabel({ ...row, State: 'not_ingested' })).toBe('not ingested');
  expect(stateLabel({ ...row, State: 'active' })).toBe('active');
  expect(stateLabel({ ...row, State: 'inactive' })).toBe('inactive');
  expect(stateLabel({ ...row, State: 'drift' })).toBe('drift · edited on disk');
});

test('known kinds lead in stable order', () => {
  expect(groupByKind([{ Kind: 'hook' }, { Kind: 'zz' }, { Kind: 'skill' }, { Kind: 'skill' }]).map(g => `${g.kind}:${g.rows.length}`)).toEqual(['skill:2', 'hook:1', 'zz:1']);
});

test('inactive rows stay hidden unless shown or selected', () => {
  const rows = [{ ItemID: 1, State: 'active' }, { ItemID: 2, State: 'inactive' }, { ItemID: 3, State: 'inactive' }];
  expect(hideInactive(rows, false, 0).map(r => r.ItemID)).toEqual([1]);
  expect(hideInactive(rows, false, 3).map(r => r.ItemID)).toEqual([1, 3]);
  expect(hideInactive(rows, true, 0).map(r => r.ItemID)).toEqual([1, 2, 3]);
});

test('builtin rows split by tool and un-ingested rows split by reason', () => {
  const rows = [
    { ItemID: 1, Kind: 'skill', State: 'active' },
    { ItemID: 0, Kind: 'skill', State: 'builtin', Builtin: 'Hermes' },
    { ItemID: 0, Kind: 'skill', State: 'not_ingested', Reason: 'unsupported' },
    { ItemID: 2, Kind: 'skill', State: 'unmanaged' },
    { ItemID: 0, Kind: 'skill', State: 'not_ingested', Reason: 'config file' },
    { ItemID: 0, Kind: 'skill', State: 'builtin', Builtin: 'Cursor' },
    { ItemID: 0, Kind: 'skill', State: 'not_ingested', Reason: 'unsupported' },
    { ItemID: 0, Kind: 'skill', State: 'not_ingested', Reason: '' },
  ];
  const split = splitGroups(rows);
  expect(split).toEqual({
    rows: [rows[0], rows[3]],
    groups: [
      { state: 'builtin', label: 'Cursor', rows: [rows[5]] },
      { state: 'builtin', label: 'Hermes', rows: [rows[1]] },
      { state: 'not_ingested', label: '', rows: [rows[7]] },
      { state: 'not_ingested', label: 'config file', rows: [rows[4]] },
      { state: 'not_ingested', label: 'unsupported', rows: [rows[2], rows[6]] },
    ],
  });
});
