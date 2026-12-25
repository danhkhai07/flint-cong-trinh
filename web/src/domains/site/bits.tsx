// The pictures and small parts that every page of the building sites is made of.
import { useRef, useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Modal, type Toast } from '../../kit/ui';
import { message } from '../../shared/api';
import { asset } from '../../shared/site';
import type { MachineKind, Photo, PhotoInput, Ref, SiteKind } from '../../shared/types.gen';
import { TALL } from './labels';

export const SiteArt = ({ kind, className = '' }: { kind: SiteKind; className?: string }) => <img className={'site-art ' + className} src={asset(`/sites/${kind}.webp`)} alt="" draggable="false" decoding="async" />;
export const MachineArt = ({ kind, className = '' }: { kind: MachineKind; className?: string }) => <img className={'machine-art ' + className} src={asset(`/machines/${kind}.webp`)} alt="" draggable="false" decoding="async" />;
/** A machine that stands on the ground beside others, each as tall as it is. */
export const Standing = ({ kind, high }: { kind: MachineKind; high: number }) => <img className="machine-art" style={{ height: Math.round(TALL[kind] * high) }} src={asset(`/machines/${kind}.webp`)} alt="" draggable="false" decoding="async" />;

/** How far the work is, with a mark where it should be today. */
export function Pace({ value, due, late }: { value: number; due?: number; late?: boolean }) {
  return <span className={'pace' + (late ? ' late' : '')} role="img" aria-label={`Đạt ${value}%` + (due ? `, đáng ra ${due}%` : '')}><i style={{ width: Math.min(100, value) + '%' }} />{due !== undefined && due > 0 && due < 100 && <em style={{ left: due + '%' }} title={`Đáng ra đạt ${due.toLocaleString('vi-VN')}%`} />}</span>;
}

/** The sites side by side as pictures: which one a page is about. */
export function SiteStrip({ sites, value, onPick, kinds, children }: { sites: Ref[]; value: string; onPick: (id: string) => void; kinds: Record<string, SiteKind>; children?: ReactNode }) {
  return <div className="site-strip" role="tablist" aria-label="Công trình">{sites.map((s) => <button key={s.id} type="button" role="tab" aria-selected={s.id === value} onClick={() => onPick(s.id)} ref={(el) => { if (el && s.id === value && el.parentElement && !el.dataset.seen) { el.dataset.seen = '1'; el.parentElement.scrollLeft = el.offsetLeft - 60; } else if (el && s.id !== value) delete el.dataset.seen; }}>{kinds[s.id] && <SiteArt kind={kinds[s.id]!} />}<span>{s.name}</span></button>)}{children}</div>;
}

const initials = (name: string) => { const w = name.trim().split(/\s+/); return ((w.at(-2)?.charAt(0) ?? '') + (w.at(-1)?.charAt(0) ?? '')).toUpperCase(); };
/** Somebody, under a helmet. */
export const Helmet = ({ name, off }: { name: string; off?: boolean }) => <i className={'helmet' + (off ? ' off' : '')} aria-hidden="true"><svg viewBox="0 0 40 16"><path d="M6 13.500C6 6 12 1.500 20 1.500S34 6 34 13.500zM2.500 13.500h35v2h-35z" /><path className="ridge" d="M16.500 2.200V9M23.500 2.200V9" /></svg><b>{initials(name)}</b></i>;

/** Runs something that saves, tells how it went, and keeps the button from being pressed twice. */
export function useAct(toast: Toast) {
  const [busy, setBusy] = useState(false);
  async function act(run: () => Promise<unknown>, done?: string, after?: () => void) {
    setBusy(true);
    try { await run(); if (done) toast(done); after?.(); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); }
  }
  return { busy, act };
}

// ---------- photos ----------

function draw(image: ImageBitmap, most: number, quality: number) {
  const k = Math.min(1, most / Math.max(image.width, image.height)); const box = Object.assign(document.createElement('canvas'), { width: Math.round(image.width * k), height: Math.round(image.height * k) });
  box.getContext('2d')!.drawImage(image, 0, 0, box.width, box.height); return box.toDataURL('image/jpeg', quality);
}
/** Photos leave the phone small: a site has a weak signal, and the database keeps them. */
export async function shrink(file: File): Promise<PhotoInput> {
  const image = await createImageBitmap(file, { imageOrientation: 'from-image' });
  let large = draw(image, 1280, .72); for (let side = 1000; large.length > 340_000 && side > 300; side -= 200) large = draw(image, side, .62);
  const thumb = draw(image, 200, .7); image.close(); return { image: large, thumb };
}

export function Shots({ value, onChange, most = 6, label = 'Ảnh hiện trường', toast }: { value: PhotoInput[]; onChange: (photos: PhotoInput[]) => void; most?: number; label?: string; toast: Toast }) {
  const [busy, setBusy] = useState(false); const input = useRef<HTMLInputElement>(null);
  async function add(files: FileList | null) {
    if (!files?.length) return; setBusy(true); const more: PhotoInput[] = [];
    for (const f of [...files].slice(0, most - value.length)) { try { more.push(await shrink(f)); } catch { toast('Không đọc được ảnh ' + f.name, 'error'); } }
    setBusy(false); onChange([...value, ...more]); if (input.current) input.current.value = '';
  }
  return <div className="field wide"><span>{label}</span><div className="shots">{value.map((p, i) => <div key={i}><img src={p.thumb} alt={`Ảnh ${i + 1}`} /><button type="button" aria-label={`Bỏ ảnh ${i + 1}`} onClick={() => onChange(value.filter((_, j) => j !== i))}><Icon name="close" size={14} /></button></div>)}
    {value.length < most && <label className="shot-add"><Icon name="camera" size={24} />{busy ? 'Đang nén…' : value.length ? 'Thêm ảnh' : 'Chụp ảnh'}<input ref={input} type="file" accept="image/*" multiple className="sr-only" disabled={busy} onChange={(e) => void add(e.target.files)} /></label>}</div></div>;
}

/** Photos of something, that open large. */
export function Album({ photos, label }: { photos: Photo[]; label?: string }) {
  const [at, setAt] = useState<number | null>(null); const open = at === null ? undefined : photos[at]; if (!photos.length) return null;
  return <><div className="album">{photos.map((p, i) => <button key={p.id} type="button" onClick={() => setAt(i)} aria-label={`Xem ảnh ${label ?? ''} ${i + 1}`}><img src={asset(p.image || p.thumb)} alt="" loading="lazy" /></button>)}</div>
    {open && <Modal title={label ?? 'Ảnh'} className="look" wide onClose={() => setAt(null)}><img src={asset(open.image || open.thumb)} alt={label ?? 'Ảnh hiện trường'} />{photos.length > 1 && <div className="look-turn"><button type="button" className="button" disabled={at === 0} onClick={() => setAt(at! - 1)}>Ảnh trước</button><span>{at! + 1} / {photos.length}</span><button type="button" className="button" disabled={at === photos.length - 1} onClick={() => setAt(at! + 1)}>Ảnh sau</button></div>}</Modal>}</>;
}

/** One of a few, as buttons that are easy to hit with gloves on. */
export function Choose<K extends string>({ label, options, value, onChange, wide = true }: { label: string; options: [K, string][]; value: K; onChange: (v: K) => void; wide?: boolean }) {
  return <div className={'field' + (wide ? ' wide' : '')}><span>{label}</span><div className="choose" role="group" aria-label={label}>{options.map(([k, l]) => <button key={k} type="button" aria-pressed={value === k} onClick={() => onChange(k)}>{l}</button>)}</div></div>;
}
export const Flag = ({ checked, onChange, children, danger }: { checked: boolean; onChange: (v: boolean) => void; children: ReactNode; danger?: boolean }) => <label className={'flag wide' + (danger ? ' danger' : '')}><input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} /><span>{children}</span></label>;
export const Need = ({ list, soon = [] }: { list: string[]; soon?: string[] }) => list.length ? <span className="verdict bad">Chưa đạt<small>Thiếu {list.join(', ').toLowerCase()}</small></span> : soon.length ? <span className="verdict">Đạt<small>Sắp hết hạn {soon.join(', ').toLowerCase()}</small></span> : <span className="verdict">Đạt</span>;
