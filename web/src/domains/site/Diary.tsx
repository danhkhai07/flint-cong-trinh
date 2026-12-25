// The log of a site, a sheet of paper for each day. Who and which machine was there is counted from the roll call and the checks.
import { useEffect, useState } from 'react';
import { Icon } from '../../kit/icons';
import { PageHead, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay } from '../../shared/format';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import { asset } from '../../shared/site';
import type { DiaryView, PhotoInput } from '../../shared/types.gen';
import { diary, saveDiary, sites } from './api';
import { Album, Shots, SiteArt, SiteStrip, useAct } from './bits';
import { monthName, num, plus, today, weekday } from './labels';

function Month({ d, onPick }: { d: DiaryView; onPick: (day: string) => void }) {
  const month = d.day.slice(0, 7); const first = month + '-01'; const lead = (new Date(first + 'T00:00:00Z').getUTCDay() + 6) % 7; const count = new Date(Date.UTC(Number(month.slice(0, 4)), Number(month.slice(5)), 0)).getUTCDate(); const turn = (n: number) => { const to = plus(n < 0 ? first : plus(first, count), n < 0 ? -1 : 0); onPick(n < 0 ? to : to > d.today ? d.today : to); };
  return <aside className="month"><header><button type="button" className="icon-btn back" aria-label="Tháng trước" onClick={() => turn(-1)}><Icon name="next" size={16} /></button><b>{monthName(month)}</b><button type="button" className="icon-btn" aria-label="Tháng sau" disabled={month >= d.today.slice(0, 7)} onClick={() => turn(1)}><Icon name="next" size={16} /></button></header>
    <div className="month-days">{['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((x) => <span key={x}>{x}</span>)}{Array.from({ length: lead }, (_, i) => <i key={i} />)}{Array.from({ length: count }, (_, i) => { const day = plus(first, i); return <button key={day} type="button" className={(d.written.includes(day) ? 'written' : '') + (day === d.today ? ' now' : '')} aria-pressed={day === d.day} aria-label={`${fmtDay(day)}${d.written.includes(day) ? ', đã ghi' : ''}`} disabled={day > d.today} onClick={() => onPick(day)}>{i + 1}</button>; })}</div><p><i className="key" />Ngày đã có nhật ký</p></aside>;
}

function Writing({ d, config, toast, onDone, onCancel }: PageProps & { d: DiaryView; onDone: () => void; onCancel?: () => void }) {
  const { form, set } = useForm({ weather: d.entry?.weather ?? '', body: d.entry?.body ?? '', trouble: d.entry?.trouble ?? '', photos: [] as PhotoInput[] }); const [q, setQ] = useState<Record<string, string>>(() => Object.fromEntries(d.works.map((w) => [w.id, w.quantity ? String(w.quantity) : '']))); const [drop, setDrop] = useState<string[]>([]); const { busy, act } = useAct(toast);
  return <form className="writing" onSubmit={(e) => { e.preventDefault(); void act(() => saveDiary({ ...form, site_id: d.site_id, day: d.day, lines: d.works.map((w) => ({ work_id: w.id, quantity: q[w.id] ?? '' })), drop_photo_ids: drop }), 'Đã lưu nhật ký.', onDone); }}>
    <div className="choose" role="group" aria-label="Thời tiết">{config.site.weathers.map((w) => <button key={w} type="button" aria-pressed={form.weather === w} onClick={() => set('weather', form.weather === w ? '' : w)}>{w}</button>)}</div>
    <label className="field"><span>Hôm nay làm gì?</span><textarea rows={4} value={form.body} maxLength={4000} onChange={(e) => set('body', e.target.value)} /></label>
    {d.works.length > 0 && <div className="field"><span>Khối lượng làm được trong ngày</span><ul className="amounts">{d.works.map((w) => <li key={w.id}><label htmlFor={'w' + w.id}>{w.name}<small>còn {num(Math.max(0, w.planned - w.done + w.quantity), 0)} {w.unit}</small></label><input id={'w' + w.id} type="number" min="0" step="any" inputMode="decimal" placeholder="0" value={q[w.id]} onChange={(e) => setQ({ ...q, [w.id]: e.target.value })} /><em>{w.unit}</em></li>)}</ul></div>}
    <label className="field"><span>Vướng mắc</span><textarea rows={2} value={form.trouble} maxLength={2000} placeholder="Thiếu vật tư, mưa, chờ nghiệm thu…" onChange={(e) => set('trouble', e.target.value)} /></label>
    {d.photos.some((p) => !drop.includes(p.id)) && <div className="field"><span>Ảnh đã có</span><div className="shots">{d.photos.filter((p) => !drop.includes(p.id)).map((p) => <div key={p.id}><img src={asset(p.thumb)} alt="" /><button type="button" aria-label="Bỏ ảnh này" onClick={() => setDrop([...drop, p.id])}><Icon name="close" size={14} /></button></div>)}</div></div>}
    <Shots label="Thêm ảnh" value={form.photos} onChange={(v) => set('photos', v)} toast={toast} />
    <div className="page-actions">{onCancel && <button type="button" className="button" onClick={onCancel}>Bỏ qua</button>}<button className="button primary" disabled={busy}>{busy ? 'Đang lưu…' : 'Lưu nhật ký'}</button></div></form>;
}

function Paper({ d, ...props }: PageProps & { d: DiaryView }) {
  const { config } = props; const may = can('site') && d.site?.state !== 'done'; const [writing, setWriting] = useState(!d.entry && may && d.day === d.today); useEffect(() => { if (d.entry) setWriting(false); }, [d.entry?.at]); const people = d.people.reduce((n, x) => n + x.count, 0); const e = d.entry; const lines = d.works.filter((w) => w.quantity > 0);
  return <article className="paper-sheet on-paper"><header><div><p>{config.company.name}</p><h2>Nhật ký thi công</h2><b>{d.site?.name}</b></div><div className="paper-date"><b>{d.day.slice(8)}</b><span>{weekday(d.day)}<br />{monthName(d.day.slice(0, 7))}</span></div></header>
    <section className="paper-there"><div><h3>Nhân lực</h3><b>{people}<small> người</small></b><p>{d.people.length ? d.people.map((x) => `${x.count} ${x.label.toLowerCase()}`).join(', ') : 'Chưa điểm danh'}</p></div><div><h3>Máy móc</h3><b>{d.machines.reduce((n, x) => n + x.count, 0)}<small> máy</small></b><p>{d.machines.length ? d.machines.map((x) => x.label).join(', ') : 'Chưa có máy nào được kiểm tra'}</p></div>{!writing && <div><h3>Thời tiết</h3><b className="word">{e?.weather || 'Chưa ghi'}</b></div>}</section>
    {d.topic && <section><h3>Họp đầu giờ</h3><p>{d.topic}</p></section>}
    {writing ? <Writing {...props} d={d} onDone={() => setWriting(false)} onCancel={e ? () => setWriting(false) : undefined} /> : e ? <><section><h3>Công việc trong ngày</h3><p className="handwritten">{e.body || 'Không ghi.'}</p></section>
      {lines.length > 0 && <section><h3>Khối lượng</h3><table><tbody>{lines.map((w) => <tr key={w.id}><td>{w.name}</td><td className="num"><b>{num(w.quantity)}</b> {w.unit}</td></tr>)}</tbody></table></section>}{e.trouble && <section><h3>Vướng mắc</h3><p>{e.trouble}</p></section>}
      {d.hazards.length > 0 && <section><h3>An toàn</h3><ul>{d.hazards.map((h) => <li key={h.id}>{h.what}{h.place && `, ${h.place}`}</li>)}</ul></section>}{d.photos.length > 0 && <section><h3>Ảnh</h3><Album photos={d.photos} label={fmtDay(d.day)} /></section>}
      <footer><div>Người ghi<b>{e.by}</b></div><div>Chỉ huy trưởng<b>{d.site?.manager}</b></div><div>Tư vấn giám sát<b /></div></footer></> : <div className="paper-none"><p>Ngày này chưa ghi nhật ký.</p>{may && <button type="button" className="button primary" onClick={() => setWriting(true)}>Ghi bù</button>}</div>}
    {!writing && e && <div className="paper-acts">{may && <button type="button" className="button" onClick={() => setWriting(true)}><Icon name="note" size={18} />Sửa</button>}<button type="button" className="button" onClick={() => window.print()}><Icon name="print" size={18} />In</button></div>}</article>;
}

export default function Diary(props: PageProps) {
  const all = useApi(sites); const named = useParam('ct') ?? ''; const on = useParam('ngay') || today(); const { data, error } = useApi(diary(named, on)); const go = (site: string, day: string) => { replaceUrl(`/nhat-ky-thi-cong?ct=${site}${day === today() ? '' : '&ngay=' + day}`); navigateSoft(); };
  return <><PageHead title="Nhật ký thi công" />{error && <p className="form-error">{error}</p>}
    {data && all.data && <SiteStrip sites={data.sites} value={data.site_id} kinds={Object.fromEntries(all.data.rows.map((s) => [s.id, s.kind]))} onPick={(id) => go(id, on)} />}
    {data?.site_id ? <div className="diary"><Month d={data} onPick={(d) => go(data.site_id, d)} /><Paper key={data.site_id + data.day} {...props} d={data} /></div> : data && <div className="blank"><SiteArt kind="house" /><b>Chưa có công trình nào</b></div>}</>;
}
