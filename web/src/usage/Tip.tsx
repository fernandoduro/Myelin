import { useId, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';

const width = 320;
const gap = 6;

/** A hover tip, drawn over every pane so a scrolling parent cannot clip it. Inside a button, pass focusable={false}. */
export function Tip({ text, children, focusable = true }: { text: string; children: ReactNode; focusable?: boolean }) {
  const id = useId();
  const [at, setAt] = useState<{ left: number; top?: number; bottom?: number } | null>(null);
  const show = (target: HTMLElement) => {
    const r = target.getBoundingClientRect();
    const left = Math.max(gap, Math.min(r.left, window.innerWidth - width - gap));
    setAt(r.bottom > window.innerHeight * 0.75 ? { left, bottom: window.innerHeight - r.top + gap } : { left, top: r.bottom + gap });
  };
  const hide = () => setAt(null);
  return <span className="tip-target" tabIndex={focusable ? 0 : undefined} aria-describedby={id}
    onMouseEnter={e => show(e.currentTarget)} onMouseLeave={hide} onFocus={e => show(e.currentTarget)} onBlur={hide}>
    {children}
    <span hidden id={id}>{text}</span>
    {at && createPortal(<span role="tooltip" className="tip-text" style={{ ...at, maxWidth: width }}>{text}</span>, document.body)}
  </span>;
}
