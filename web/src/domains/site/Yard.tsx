// The yard: every machine stands on the ground of its site. Dragging one to another site sends it there.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Info } from '../../kit/list';
import { Menu, Modal, PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, normalize } from '../../shared/format';
import { navigate, navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { MachineRow } from '../../shared/types.gen';
import { machine, machines, move, removePaper, sites } from './api';
import { MachineArt, SiteArt, Standing, useAct } from './bits';
import { BreakForm, CheckForm, MachineForm, MoveForm, PaperForm, ServiceForm } from './forms';
import { hours, MACHINE_STATES, MACHINES, num, short, today } from './labels';
import { PaperList, Stays } from './papers';

function Sheet({ id, config, toast, onClose }: PageProps & { id: string; onClose: () => void }) {
  const { data: m, error } = useApi(machine(id)); const [open, setOpen] = useState<'edit' | 'check' | 'break' | 'move' | 'service' | string | null>(null); const { act } = useAct(toast);
  if (!m) return <Modal sheet title="Máy" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="muted" data-wait>Đang mở…</p>}</Modal>;
  const run = can('machine'); const shut = () => setOpen(null); const left = m.service_in;
  return <Modal sheet title={m.name} sub={<span className="muted">{[m.code, MACHINES[m.kind], m.model].filter(Boolean).join(', ')}</span>} onClose={onClose} footer={m.active && <><Menu items={[run && { label: 'Sửa hồ sơ', onClick: () => setOpen('edit') }, run && { label: 'Ghi bảo dưỡng', onClick: () => setOpen('service') }, !m.breakdown && { label: 'Báo hỏng', onClick: () => setOpen('break') }]} />{can('site|machine') && <button type="button" className="button" onClick={() => setOpen('move')}>Điều đi</button>}{m.breakdown ? can('site|machine') && <button type="button" className="button primary" onClick={() => navigate('/sua-may?mo=' + m.breakdown!.id)}>Xem phiếu sửa</button> : can('site|machine') && <button type="button" className="button primary" onClick={() => setOpen('check')}>{m.checked ? 'Sửa kiểm tra' : 'Kiểm tra hôm nay'}</button>}</>}>
    <div className={'machine-hero is-' + m.state}><MachineArt kind={m.kind} /><div>{m.plate && <span className="plate">{m.plate}</span>}<b>{m.active ? MACHINE_STATES[m.state] : 'Đã ngừng dùng'}</b><span>{m.site_name || 'Bãi công ty'}</span></div></div>
    {m.breakdown && <p className="alarm"><Icon name="wrench" size={18} />{m.breakdown.problem}</p>}{m.bad && <p className="alarm soft"><Icon name="alert" size={18} />Kiểm tra sáng nay chưa ổn: {m.bad.toLowerCase()}</p>}
    <div className="meter-row"><div><b>{num(m.hours)}</b><span>giờ máy</span></div>{left !== null && <div className={left < 0 ? 'late' : ''}><b>{num(Math.abs(left))}</b><span>{left < 0 ? 'giờ quá kỳ bảo dưỡng' : 'giờ nữa tới bảo dưỡng'}</span><i className="wear"><em style={{ width: Math.max(0, Math.min(100, 100 - (left / m.service_every) * 100)) + '%' }} /></i></div>}</div>
    <Info rows={[['Của', m.owner ? `Thuê của ${m.owner}${m.rented_until ? `, đến ${short(m.rented_until)}` : ''}` : 'Công ty'], ['Thợ vận hành', m.operators.map((o) => o.name).join(', ')], ['Ghi chú', m.note]]} />
    <PaperList list={m.papers} onAdd={run ? (k) => setOpen('paper:' + k) : undefined} onDrop={run ? (x) => void act(() => removePaper('machine', x), 'Đã xóa giấy tờ.') : undefined} />
    <section className="part"><h3>Kiểm tra đầu ngày</h3><ul className="check-days">{Array.from({ length: 14 }, (_, i) => { const d = new Date(today() + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() - 13 + i); const day = d.toISOString().slice(0, 10); const c = m.checks.find((x) => x.day === day); return <li key={day} className={c ? c.bad ? 'bad' : 'ok' : ''} title={`${short(day)}: ${c ? c.bad ? 'chưa ổn, ' + c.bad.toLowerCase() : `ổn, ${num(c.hours)} giờ, ${c.by}` : 'không kiểm tra'}`}>{day.slice(8)}</li>; })}</ul></section>
    {m.repairs.length > 0 && <section className="part"><h3>Đã hỏng</h3><ul className="lines">{m.repairs.map((r) => <li key={r.id}><div>{r.problem}<small>{r.number}, {short(r.reported_at.slice(0, 10))}{r.down > 0 && `, dừng ${hours(r.down)}`}</small></div><b>{r.state === 'done' ? r.cost !== undefined && fmtMoney(r.cost) : `${r.progress}%`}</b></li>)}</ul></section>}
    <Stays list={m.stays} />
    {open === 'edit' && <MachineForm m={m} toast={toast} onClose={shut} />}{open === 'check' && <CheckForm m={m} config={config} toast={toast} onClose={shut} />}{open === 'break' && <BreakForm m={m} toast={toast} onClose={shut} />}{open === 'service' && <ServiceForm m={m} toast={toast} onClose={shut} />}
    {open === 'move' && <MoveForm machines={[id]} from={m.site_id} title={m.name} toast={toast} onClose={shut} />}{open?.startsWith('paper:') && <PaperForm of="machine" owner={id} name={m.name} kinds={config.site.machinePapers} kind={open.slice(6)} toast={toast} onClose={shut} />}</Modal>;
}

const facts = (m: MachineRow) => m.state === 'broken' ? 'Đang dừng' : m.state === 'limping' ? 'Chờ sửa' : m.state === 'lacks' ? 'Thiếu giấy tờ' : m.service_in !== null && m.service_in < 0 ? 'Quá kỳ bảo dưỡng' : '';
export default function Yard(props: PageProps) {
  const { toast } = props; const { data, error } = useApi(machines); const all = useApi(sites); const id = useParam('mo'); const [adding, setAdding] = useState(false); const [q, setQ] = useState(''); const [over, setOver] = useState(''); const [held, setHeld] = useState<MachineRow | null>(null); const { act } = useAct(toast); const may = can('site|machine');
  const open = (x: string) => { replaceUrl(x ? '/may?mo=' + x : '/may'); navigateSoft(); }; const list = (data?.rows ?? []).filter((m) => normalize(`${m.name} ${m.code} ${m.plate} ${MACHINES[m.kind]}`).includes(normalize(q.trim()))); const use = list.filter((m) => m.active); const old = list.filter((m) => !m.active);
  const places = [...(all.data?.rows ?? []).filter((s) => s.state !== 'done').map((s) => ({ id: s.id, name: s.name, kind: s.kind })), { id: '', name: 'Bãi công ty', kind: null }];
  const drop = (to: { id: string; name: string }) => { const m = held; setHeld(null); setOver(''); if (!m || m.site_id === to.id) return; void act(() => move({ person_ids: [], machine_ids: [m.id], site_id: to.id, day: '' }), `${m.name} đã sang ${to.name}.`); };
  const stopped = use.filter((m) => m.state === 'broken').length; const skipped = use.filter((m) => m.site_id && !m.checked && m.state !== 'broken').length;
  return <><PageHead title="Bãi máy" sub={data && `${use.length} máy${stopped ? `, ${stopped} đang dừng` : ''}${skipped ? `, ${skipped} chưa kiểm tra hôm nay` : ''}`}><label className="search"><span className="sr-only">Tìm máy</span><input type="search" value={q} placeholder="Tìm tên, biển số" onChange={(e) => setQ(e.target.value)} /></label>{can('machine') && <button type="button" className="button primary" onClick={() => setAdding(true)}><Icon name="plus" size={18} />Thêm máy</button>}</PageHead>
    {error && <p className="form-error">{error}</p>}
    <div className={'yard' + (held ? ' dragging' : '')}>{data && all.data && places.map((s) => { const here = use.filter((m) => m.site_id === s.id); return (here.length > 0 || !q) && <section key={s.id} className={'lot' + (over === s.id && held && held.site_id !== s.id ? ' over' : '')} onDragOver={(e) => { if (held) { e.preventDefault(); setOver(s.id); } }} onDrop={(e) => { e.preventDefault(); drop(s); }}>
      <header>{s.kind ? <SiteArt kind={s.kind} /> : <Icon name="home" size={26} />}<div><h2>{s.name}</h2><span>{here.length ? `${here.length} máy` : 'Chưa có máy'}</span></div></header>
      <div className="ground">{here.map((m) => <button key={m.id} type="button" className={`stand is-${m.state}` + (held?.id === m.id ? ' held' : '')} draggable={may} onDragStart={(e) => { e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', m.name); const pic = e.currentTarget.querySelector('img'); if (pic) e.dataTransfer.setDragImage(pic, pic.width / 2, pic.height / 2); setTimeout(() => setHeld(m)); }} onDragEnd={() => { setHeld(null); setOver(''); }} onClick={() => open(m.id)}><Standing kind={m.kind} high={168} /><span className="stand-text"><b>{m.name}</b><em>{num(m.hours, 0)} giờ{m.checked && !m.bad && <Icon name="check" size={14} />}</em>{facts(m) && <small>{facts(m)}</small>}</span></button>)}</div></section>; })}</div>
    {data && !use.length && q && <p className="empty">Không tìm thấy máy nào.</p>}{may && use.length > 0 && <p className="yard-hint">Kéo máy sang công trình khác để điều đi.</p>}
    {old.length > 0 && <details className="old"><summary>{old.length} máy đã ngừng dùng</summary><ul className="lines">{old.map((m) => <li key={m.id}><button type="button" className="linkish" onClick={() => open(m.id)}>{m.name}</button></li>)}</ul></details>}
    {id && <Sheet key={id} id={id} {...props} onClose={() => open('')} />}{adding && <MachineForm toast={toast} onClose={() => setAdding(false)} />}</>;
}
