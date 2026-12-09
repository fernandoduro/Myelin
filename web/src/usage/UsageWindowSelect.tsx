import { Tip } from './Tip';
import { tips, type UsageWindow } from './usage';

export function UsageWindowSelect({ value, onChange }: { value: UsageWindow; onChange: (days: UsageWindow) => void }) {
  return <label className="sort-label"><Tip text={tips.window}>Token window</Tip><select value={value} onChange={event => onChange(Number(event.target.value) as UsageWindow)}><option value={30}>Last 30 days</option><option value={0}>All time</option></select></label>;
}
