import { useEffect, useRef, useState } from 'react';
import type { InventoryTarget, ScanResult } from '../api/types';
import { useApi } from '../api/client';

type Tab = 'here' | 'other';
type Props = { onClose: () => void; onShowInCatalog: (sourceId: number) => void };

export function runCommand(target: InventoryTarget, noContent: boolean): string {
  const flags = noContent ? ' --no-content' : '';
  if (target.OS === 'windows') return `.\\${target.File}${flags}`;
  const quarantine = target.OS === 'darwin' ? ` && xattr -d com.apple.quarantine ${target.File}` : '';
  return `chmod +x ${target.File}${quarantine} && ./${target.File}${flags}`;
}

function unblockHint(target: InventoryTarget): string {
  if (target.OS === 'darwin') return 'The program is not signed. The xattr step lets macOS run it; without it, macOS refuses to open it.';
  if (target.OS === 'windows') return 'The program is not signed. Run it from PowerShell; if Windows blocks it, choose More info, then Run anyway.';
  return 'Run it from a terminal in the folder you downloaded it to.';
}

function Result({ result, onShow }: { result: ScanResult; onShow: (id: number) => void }) {
  const skipped = Object.values(result.Skipped).reduce((sum, n) => sum + n, 0);
  return <li>
    <strong>{result.Label}</strong>: {result.Listed} found, {result.Ingested} in the catalog ({result.NewItems} new items, {result.NewVersions} new versions){skipped > 0 && `, ${skipped} not ingested`}.
    {result.SourceID > 0 && <> <button onClick={() => onShow(result.SourceID)}>Show in Catalog</button></>}
  </li>;
}

export function ScanDialog({ onClose, onShowInCatalog }: Props) {
  const api = useApi();
  const [tab, setTab] = useState<Tab>('here');
  const [targets, setTargets] = useState<InventoryTarget[]>([]);
  const [chosen, setChosen] = useState('');
  const [noContent, setNoContent] = useState(false);
  const [scanRoot, setScanRoot] = useState('');
  const [results, setResults] = useState<ScanResult[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const dialogRef = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = dialogRef.current;
    if (dialog?.showModal) dialog.showModal();
    else dialog?.setAttribute('open', '');
    return () => { if (dialog?.open && dialog.close) dialog.close(); };
  }, []);
  useEffect(() => {
    let live = true;
    void api.inventoryTargets().then(rows => {
      if (!live) return;
      setTargets(rows);
      setChosen(current => current || rows.find(row => row.Available)?.File || rows[0]?.File || '');
    }).catch(err => { if (live) setError(String(err)); });
    return () => { live = false; };
  }, [api]);
  const run = async (work: () => Promise<ScanResult[]>) => {
    setBusy(true);
    setError('');
    setResults(null);
    try { setResults(await work()); } catch (err) { setError(err instanceof Error ? err.message : String(err)); }
    setBusy(false);
  };
  const switchTab = (next: Tab) => { setTab(next); setResults(null); setError(''); };
  const target = targets.find(row => row.File === chosen);
  return <dialog ref={dialogRef} className="action-dialog scan-dialog" aria-label="Scan a machine" onCancel={event => { event.preventDefault(); if (!busy) onClose(); }}>
    <h3>Scan a machine</h3>
    <div className="tabs" role="tablist">
      <button role="tab" aria-selected={tab === 'here'} onClick={() => switchTab('here')}>This machine</button>
      <button role="tab" aria-selected={tab === 'other'} onClick={() => switchTab('other')}>Another machine</button>
    </div>
    {tab === 'here' ? <section role="tabpanel" aria-label="This machine">
      <p className="muted">Reads the skills, rules, memories, hooks and plugins on this machine into the catalog, as <code>myelin catalog scan</code> does. Nothing in your agent setup is changed.</p>
      <label>Also scan git repos under (optional)<input value={scanRoot} onChange={event => setScanRoot(event.target.value)} placeholder="/absolute/path/to/repos" /></label>
      <div className="dialog-buttons"><button disabled={busy} onClick={() => void run(() => api.scanMachine({ ScanRoot: scanRoot.trim() }))}>{busy ? 'Scanning…' : 'Scan this machine'}</button></div>
    </section> : <section role="tabpanel" aria-label="Another machine">
      <p className="muted">Download the scanner for the other machine, run it there, then import the file it writes. It only reads; secrets are masked, but memory files can hold private notes, so read the file before sharing it.</p>
      <label>System<select value={chosen} onChange={event => setChosen(event.target.value)}>{targets.map(row => <option key={row.File} value={row.File}>{row.Label}{row.Available ? '' : ' (not in this build)'}</option>)}</select></label>
      <label className="checkbox"><input type="checkbox" checked={noContent} onChange={event => setNoContent(event.target.checked)} />Leave out file contents (names, paths and hashes only; the catalog cannot hold their versions)</label>
      {target && (target.Available
        ? <>
          <div className="dialog-buttons"><a className="button" href={`/api/inventory/${target.OS}/${target.Arch}`} download={target.File}>Download {target.File}</a></div>
          <p>Then run on that machine:</p>
          <pre aria-label="Run command">{runCommand(target, noContent)}</pre>
          <p className="muted">{unblockHint(target)} It writes <code>agent-inventory-&lt;host&gt;-&lt;date&gt;.json</code>.</p>
        </>
        : <p role="alert">This myelin build does not include the scanner downloads. Build myelin with <code>make build</code> to add them.</p>)}
      <label>Import a scan<input type="file" accept=".json,application/json" disabled={busy} onChange={event => { const file = event.target.files?.[0]; event.target.value = ''; if (file) void run(async () => [await api.importInventory(file)]); }} /></label>
    </section>}
    {busy && tab === 'other' && <p className="muted">Importing…</p>}
    {error && <p role="alert">{error}</p>}
    {results && <ul aria-label="Scan results">{results.map(result => <Result key={result.Label} result={result} onShow={onShowInCatalog} />)}</ul>}
    <div className="dialog-buttons"><button disabled={busy} onClick={onClose}>Close</button></div>
  </dialog>;
}
