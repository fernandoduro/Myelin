import { useEffect, useState } from 'react';
import type { UsageFilter } from '../api/client';
import type { Decision, DeleteSession, Group, Session, SessionDetail } from '../api/types';
import { fmtTokens } from '../format';
import { noFilter, pairLabel, pairMatches } from '../usage/usage';
import { DeleteSessionDialog } from './DeleteSessionDialog';
import { label, pairHit, sessionHit, splitDecisions } from './logic';

type Props = { group: Group; groups: Group[]; query: string; filter?: UsageFilter; onDecide: (list: Decision[]) => void; onOpenSession: (id: string) => Promise<SessionDetail>; onDelete: (req: DeleteSession) => Promise<void> };
export function GroupDetail({ group, groups, query, filter = noFilter, onDecide, onOpenSession, onDelete }: Props) {
  const [deleting, setDeleting] = useState<Session | null>(null);
  const [name, setName] = useState(group.Name);
  const [target, setTarget] = useState('');
  const [selected, setSelected] = useState<string[]>([]);
  const [card, setCard] = useState<SessionDetail | null>(null);
  const [cardError, setCardError] = useState('');
  useEffect(() => { setName(group.Name); setSelected([]); setCard(null); setCardError(''); }, [group.ID, group.Name]);
  const others = groups.filter(other => other.ID !== group.ID && other.Roots.length).sort((a, b) => label(a).localeCompare(label(b)));
  const chosenTarget = target || others[0]?.Roots[0] || '';
  const anchor = group.Roots[0];
  const decision = (Kind: string, B = '', Name = '') => onDecide([{ Kind, A: anchor, B, Name }]);
  const split = (grouped: boolean) => { if (selected.length) onDecide(splitDecisions(group, selected, grouped)); };
  const open = async (id: string) => {
    setCardError('');
    try { setCard(await onOpenSession(id)); } catch (error) { setCard(null); setCardError(error instanceof Error ? error.message : String(error)); }
  };
  const filterLabel = [filter.model && `Model ${filter.model}`, filter.effort && `Effort ${filter.effort}`].filter(Boolean).join(', ');
  const matching = group.Sessions.filter(s => pairHit(s, filter)).length;
  return <section className="group-detail">
    <h2>{label(group)}</h2>
    <p className="muted">{group.Scope} · {fmtTokens(group.Totals.Total)} tokens here, {fmtTokens(group.TreeTotal)} with nested groups · input {fmtTokens(group.Totals.Input)} · output {fmtTokens(group.Totals.Output)} · cache read {fmtTokens(group.Totals.CacheRead)} · cache write {fmtTokens(group.Totals.CacheWrite)}</p>
    <div className="control-row"><input aria-label="Group name" value={name} placeholder={group.Suggested} onChange={event => setName(event.target.value)} /><button onClick={() => decision('name', '', name)}>Rename</button></div>
    <div className="control-row"><select aria-label="Target group" value={chosenTarget} onChange={event => setTarget(event.target.value)}>{others.map(other => <option key={other.ID} value={other.Roots[0]}>{label(other)}</option>)}</select><button disabled={!chosenTarget} onClick={() => decision('merge', chosenTarget)}>Merge into</button><button disabled={!chosenTarget} onClick={() => decision('nest', chosenTarget)}>Nest under</button>{group.ParentID && <button onClick={() => decision('unnest')}>Unnest</button>}</div>
    {filterLabel && <p className="muted">{filterLabel} matches {matching} of {group.Sessions.length} sessions, highlighted. Showing all.</p>}
    <table><thead><tr><th></th><th>Session</th><th>Tool</th><th>Model · effort</th><th>Started</th><th>Tokens</th><th></th></tr></thead><tbody>{group.Sessions.map(s => <tr key={s.ID} className={sessionHit(s, query.trim().toLowerCase()) || pairHit(s, filter) ? 'hit' : ''}><td>{!s.Child && <input type="checkbox" aria-label={`Select ${s.ID}`} checked={selected.includes(s.ID)} onChange={event => setSelected(current => event.target.checked ? [...current, s.ID] : current.filter(id => id !== s.ID))} />}</td><td>{s.Child && '↳ '}<button className="text-button" onClick={() => void open(s.ID)}>{s.Title || s.ID}</button></td><td>{s.Provider}</td><td className="pair"><SessionPair session={s} /></td><td>{s.Start.slice(0, 10)}</td><td className="numeric">{fmtTokens(s.Tokens)}</td><td><button aria-label={`Delete ${s.Title || s.ID}`} onClick={() => setDeleting(s)}>Delete…</button></td></tr>)}</tbody></table>
    <div className="control-row"><button disabled={!selected.length} onClick={() => split(false)}>Detach selected</button><button disabled={!selected.length} onClick={() => split(true)}>Selected → new group</button></div>
    <h3>By model and effort</h3><table><thead><tr><th>Model</th><th>Effort</th><th>Requests</th><th>Tokens</th></tr></thead><tbody>{group.Totals.ByModelEffort.map(p => <tr key={pairLabel(p)} className={filterLabel && pairMatches(p, filter) ? 'hit' : ''}><td>{p.Model}</td><td>{p.Effort}</td><td className="numeric">{p.Calls}</td><td className="numeric">{fmtTokens(p.Tokens)}</td></tr>)}</tbody></table>
    {deleting && <DeleteSessionDialog session={deleting} onDelete={onDelete} onClose={() => setDeleting(null)} />}
    {cardError && <p role="alert">{cardError}</p>}{card && <section><h3>{card.Title || card.ID}</h3><table><thead><tr><th>Model</th><th>Effort</th><th>Requests</th><th>Tokens</th></tr></thead><tbody>{card.Usage.map(u => <tr key={`${u.Model} ${u.Effort} ${u.BillingProvider}`}><td>{u.Model}</td><td>{u.Effort}</td><td className="numeric">{u.Calls}</td><td className="numeric">{fmtTokens(u.Input + u.Output + u.CacheRead + u.CacheWrite)}</td></tr>)}</tbody></table><pre>{card.Card}</pre></section>}
  </section>;
}

function SessionPair({ session }: { session: Session }) {
  const [top, ...rest] = session.Pairs;
  if (!top) return null;
  return <span title={session.Pairs.map(p => `${pairLabel(p)}: ${p.Calls} requests`).join('\n')}>{pairLabel(top)}{rest.length > 0 && <span className="muted"> +{rest.length}</span>}</span>;
}
