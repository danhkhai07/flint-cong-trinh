// A day, picked the way people here say it. Always day before month, whatever the browser is set to.
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent } from 'react';
import { Icon } from '../../kit/icons';
import { fmtDay } from '../../shared/format';
import { plus, said, today, weekday } from './labels';

/** `value` is a day such as 2026-12-25, or nothing. */
interface Props { label: string; value: string; onChange: (value: string) => void; min?: string; max?: string; empty?: string; wide?: boolean; required?: boolean; bare?: boolean }
export function When({ label, value, onChange, min, max, empty = 'Chọn ngày', wide, required, bare }: Props) {
  const [open, setOpen] = useState(false); const button = useRef<HTMLButtonElement>(null); const close = () => setOpen(false);
  const shown = value && (value.slice(0, 4) === today().slice(0, 4) ? said(value) : fmtDay(value));
  return <div className={'field when' + (wide ? ' wide' : '') + (bare ? ' bare' : '')}>{!bare && <span>{label}</span>}<div className="when-box">
    <button type="button" ref={button} className={'when-open' + (value ? '' : ' none')} aria-haspopup="dialog" aria-expanded={open} aria-label={`${label}: ${shown || empty}`} onClick={() => setOpen(!open)}><Icon name="calendar" size={18} /><span>{shown || empty}</span></button>
    {value && !required && <button type="button" className="icon-btn" aria-label={'Bỏ ' + label.toLowerCase()} onClick={() => onChange('')}><Icon name="close" size={15} /></button>}</div>
    {open && <Pick label={label} value={value} min={min} max={max} from={button} onClose={close} onPick={(d) => { close(); onChange(d); }} />}</div>;
}

type PickProps = Pick<Props, 'label' | 'value' | 'min' | 'max'> & { from: { current: HTMLButtonElement | null }; onPick: (day: string) => void; onClose: () => void };
function Pick({ label, value, min, max, from, onPick, onClose }: PickProps) {
  const ref = useRef<HTMLDivElement>(null); const now = today(); const [month, setMonth] = useState((value || now).slice(0, 7));
  useLayoutEffect(() => {
    const el = ref.current; const near = from.current; if (!el || !near) return undefined; el.showPopover?.();
    const place = () => { // under the field, or over it when there is more room; on a phone the style sheet puts it at the bottom
      const at = near.getBoundingClientRect(); const high = el.offsetHeight; const under = at.bottom + 6; const over = at.top - 6 - high;
      el.style.setProperty('--x', Math.max(12, Math.min(at.left, innerWidth - el.offsetWidth - 12)) + 'px'); el.style.setProperty('--y', Math.max(12, under + high <= innerHeight - 12 ? under : over >= 12 ? over : innerHeight - 12 - high) + 'px');
    };
    place(); if (!el.contains(document.activeElement)) el.focus({ preventScroll: true }); window.addEventListener('scroll', place, true); window.addEventListener('resize', place);
    return () => { window.removeEventListener('scroll', place, true); window.removeEventListener('resize', place); };
  }, [month]);
  const shut = useRef(onClose); shut.current = onClose;
  useEffect(() => { const away = (e: PointerEvent) => { const to = e.target as Node; if (!ref.current?.contains(to) && !from.current?.contains(to)) { shut.current(); if ((to as Element).matches?.('.overlay')) e.preventDefault(); /* the dialog behind stays */ } }; window.addEventListener('pointerdown', away, true); return () => { window.removeEventListener('pointerdown', away, true); from.current?.focus({ preventScroll: true }); }; }, []);
  const [y = 0, m = 0] = month.split('-').map(Number); const first = `${month}-01`; const lead = (new Date(first + 'T00:00:00Z').getUTCDay() + 6) % 7;
  const days = Array.from({ length: Math.ceil((lead + new Date(Date.UTC(y, m, 0)).getUTCDate()) / 7) * 7 }, (_, i) => plus(first, i - lead));
  const turn = (n: number) => setMonth(new Date(Date.UTC(y, m - 1 + n, 1)).toISOString().slice(0, 7)); const out = (d: string) => Boolean((min && d < min) || (max && d > max));
  const onKey = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === 'Escape') { e.stopPropagation(); e.nativeEvent.stopImmediatePropagation(); e.preventDefault(); onClose(); return; }
    const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[e.key]; const at = document.activeElement; if (!step || !at?.matches('.when-days button')) return;
    e.preventDefault(); const all = [...ref.current!.querySelectorAll<HTMLElement>('.when-days button')]; all[all.indexOf(at as HTMLElement) + step]?.focus();
  };
  const near = max && max <= now ? [plus(now, -2), plus(now, -1), now] : [now, plus(now, 1), plus(now, 7)];
  return <div className="when-pick" popover="manual" ref={ref} role="dialog" aria-label={label} tabIndex={-1} onKeyDown={onKey}>
    <header><button type="button" className="icon-btn back" aria-label="Tháng trước" onClick={() => turn(-1)}><Icon name="next" size={16} /></button><b>Tháng {m}, {y}</b><button type="button" className="icon-btn" aria-label="Tháng sau" onClick={() => turn(1)}><Icon name="next" size={16} /></button></header>
    <div className="when-days">{['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((x) => <span key={x}>{x}</span>)}{days.map((d) => <button key={d} type="button" className={(d.slice(0, 7) === month ? '' : 'out ') + (d === now ? 'now' : '')} aria-label={`${weekday(d)} ${fmtDay(d)}`} aria-pressed={d === value} disabled={out(d)} onClick={() => onPick(d)}>{Number(d.slice(8))}</button>)}</div>
    <div className="when-near">{near.map((d) => <button key={d} type="button" aria-pressed={d === value} disabled={out(d)} onClick={() => onPick(d)}>{d === plus(now, 7) ? 'Tuần sau' : d === plus(now, -2) ? 'Hôm kia' : said(d)}</button>)}</div></div>;
}
