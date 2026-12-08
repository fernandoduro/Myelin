import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';

const width = 320;
const gap = 6;

type Position = { left: number; top?: number; bottom?: number };

let closeOpen: (() => void) | null = null;

function keyboardFocused(el: Element): boolean {
  try { return el.matches(':focus-visible'); } catch { return true; }
}

function place(target: HTMLElement): Position {
  const r = target.getBoundingClientRect();
  const left = Math.max(gap, Math.min(r.left, window.innerWidth - width - gap));
  return r.bottom > window.innerHeight * 0.75 ? { left, bottom: window.innerHeight - r.top + gap } : { left, top: r.bottom + gap };
}

/** A hover tip, drawn over every pane so a scrolling parent cannot clip it. Inside a button, pass focusable={false}: the button then carries the description and shows the tip on focus. */
export function Tip({ text, children, focusable = true }: { text: string; children: ReactNode; focusable?: boolean }) {
  const id = useId();
  const ref = useRef<HTMLSpanElement>(null);
  const [at, setAt] = useState<Position | null>(null);
  const hide = () => setAt(null);
  const show = (target: HTMLElement) => {
    if (closeOpen !== hide) closeOpen?.();
    closeOpen = hide;
    setAt(place(target));
  };
  useEffect(() => {
    const target = ref.current;
    const button = focusable ? null : target?.closest('button');
    if (!target || !button) return;
    const before = button.getAttribute('aria-describedby');
    button.setAttribute('aria-describedby', before ? `${before} ${id}` : id);
    const onFocus = () => { if (keyboardFocused(button)) show(target); };
    const onBlur = () => setAt(null);
    button.addEventListener('focus', onFocus);
    button.addEventListener('blur', onBlur);
    return () => {
      button.removeEventListener('focus', onFocus);
      button.removeEventListener('blur', onBlur);
      if (before) button.setAttribute('aria-describedby', before); else button.removeAttribute('aria-describedby');
    };
  }, [focusable, id]);
  useEffect(() => {
    if (!at) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') setAt(null); };
    const close = () => setAt(null);
    window.addEventListener('keydown', onKey);
    window.addEventListener('scroll', close, true);
    window.addEventListener('resize', close);
    return () => {
      window.removeEventListener('keydown', onKey);
      window.removeEventListener('scroll', close, true);
      window.removeEventListener('resize', close);
    };
  }, [at]);
  return <span ref={ref} className="tip-target" tabIndex={focusable ? 0 : undefined} aria-describedby={focusable ? id : undefined}
    onMouseEnter={e => show(e.currentTarget)} onMouseLeave={hide} onFocus={e => show(e.currentTarget)} onBlur={hide}>
    {children}
    <span hidden id={id}>{text}</span>
    {at && createPortal(<span role="tooltip" className="tip-text" style={{ ...at, maxWidth: width }}>{text}</span>, document.body)}
  </span>;
}
