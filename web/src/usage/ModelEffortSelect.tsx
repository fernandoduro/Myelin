import type { UsageFilter } from '../api/client';
import { Tip } from './Tip';
import { tips } from './usage';

type Props = { value: UsageFilter; models: string[]; efforts: string[]; onChange: (filter: UsageFilter) => void };

export function ModelEffortSelect({ value, models, efforts, onChange }: Props) {
  const options = (list: string[], current: string) => (current && !list.includes(current) ? [current, ...list] : list).map(v => <option key={v} value={v}>{v}</option>);
  return <>
    <label className="sort-label"><Tip text={tips.model}>Model</Tip><select className="model-select" value={value.model} onChange={event => onChange({ ...value, model: event.target.value })}><option value="">All</option>{options(models, value.model)}</select></label>
    <label className="sort-label"><Tip text={tips.effort}>Effort</Tip><select value={value.effort} onChange={event => onChange({ ...value, effort: event.target.value })}><option value="">All</option>{options(efforts, value.effort)}</select></label>
  </>;
}
