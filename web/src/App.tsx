import { useEffect, useState } from 'react';
import { ApiContext, http } from './api/client';
import { CatalogView } from './catalog/CatalogView';
import { EnvironmentView } from './environment/EnvironmentView';
import { ScanDialog } from './scan/ScanDialog';
import { SessionsView } from './sessions/SessionsView';

type Route = 'sessions' | 'catalog' | 'environment';
export function originFromHash(hash: string): number {
  const match = /^#\/catalog\?(.*)$/.exec(hash);
  const origin = Number(new URLSearchParams(match?.[1] ?? '').get('origin'));
  return Number.isInteger(origin) && origin > 0 ? origin : 0;
}

function routeFromHash(): Route {
  const hash = window.location.hash;
  if (hash.startsWith('#/environment')) return 'environment';
  if (hash.startsWith('#/catalog')) return 'catalog';
  return 'sessions';
}

export function App() {
  const [route, setRoute] = useState<Route>(routeFromHash);
  const [origin, setOrigin] = useState(() => originFromHash(window.location.hash));
  const [scanning, setScanning] = useState(false);
  useEffect(() => {
    const sync = () => { setRoute(routeFromHash()); setOrigin(originFromHash(window.location.hash)); };
    window.addEventListener('hashchange', sync);
    return () => window.removeEventListener('hashchange', sync);
  }, []);
  const navigate = (next: Route) => {
    window.location.hash = `#/${next}`;
    setRoute(next);
    setOrigin(0);
  };
  const showSource = (sourceId: number) => {
    setScanning(false);
    window.location.hash = `#/catalog?origin=${sourceId}`;
    setRoute('catalog');
    setOrigin(sourceId);
  };
  return <ApiContext.Provider value={http}>
    <header className="app-header">
      <strong>Myelin</strong>
      <nav aria-label="Main">
        <button aria-current={route === 'sessions' ? 'page' : undefined} onClick={() => navigate('sessions')}>Sessions</button>
        <button aria-current={route === 'catalog' ? 'page' : undefined} onClick={() => navigate('catalog')}>Catalog</button>
        <button aria-current={route === 'environment' ? 'page' : undefined} onClick={() => navigate('environment')}>Environment</button>
      </nav>
      <button className="header-action" onClick={() => setScanning(true)}>Scan a machine</button>
    </header>
    {scanning && <ScanDialog onClose={() => setScanning(false)} onShowInCatalog={showSource} />}
    <main>{route === 'environment' ? <EnvironmentView /> : route === 'catalog' ? <CatalogView key={origin} origin={origin} /> : <SessionsView />}</main>
  </ApiContext.Provider>;
}
