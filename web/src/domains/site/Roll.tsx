// The roll call at the gate. Everybody is taken to be there; a tap marks who is not.
import { useEffect, useState } from 'react';
import { Icon } from '../../kit/icons';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { RollRow } from '../../shared/types.gen';
import { roll, saveRoll, sites } from './api';
import { Helmet, SiteArt, SiteStrip, useAct } from './bits';
import { num, said, today } from './labels';
import { When } from './When';

interface Mark { here: boolean; hours: string; lost: string; briefed: boolean; reason: string }
const REASONS = ['Nghỉ phép', 'Ốm', 'Việc nhà', 'Không báo'];
export default function Roll({ config, toast }: PageProps) {
  const all = useApi(sites); const named = useParam('ct') ?? ''; const on = useParam('ngay') || today(); const { data, error } = useApi(roll(named, on)); const { busy, act } = useAct(toast); const [marks, setMarks] = useState<Record<string, Mark>>({}); const [topic, setTopic] = useState(''); const [touched, setTouched] = useState(false); const [detail, setDetail] = useState(''); const may = can('site');
  const go = (site: string, day: string) => { replaceUrl(`/diem-danh?ct=${site}${day === today() ? '' : '&ngay=' + day}`); navigateSoft(); setTouched(false); setDetail(''); };
  useEffect(() => { if (!data || touched) return; setTopic(data.topic); setMarks(Object.fromEntries(data.rows.map((r) => [r.person_id, r.presence ? { here: r.presence.here, hours: String(r.presence.here ? r.presence.hours : data.day_hours), lost: r.presence.lost ? String(r.presence.lost) : '', briefed: r.presence.briefed, reason: r.presence.reason } : { here: !r.else, hours: String(data.day_hours), lost: '', briefed: !r.else, reason: '' }]))); }, [data, touched]);
  const change = (id: string, part: Partial<Mark>) => { setTouched(true); setMarks((m) => ({ ...m, [id]: { ...m[id]!, ...part } })); };
  const rows = data?.rows.filter((r) => marks[r.person_id]) ?? []; const here = rows.filter((r) => marks[r.person_id]!.here); const saved = rows.length > 0 && rows.every((r) => r.presence || r.else); const crews = [...new Set(rows.map((r) => r.company))]; const lacking = here.filter((r) => r.lacking.length);
  const store = () => act(() => saveRoll({ site_id: data!.site_id, day: data!.day, topic, people: rows.filter((r) => !r.else || marks[r.person_id]!.here).map((r) => ({ person_id: r.person_id, ...marks[r.person_id]! })) }), `Đã điểm danh ${here.length}/${rows.length} người.`, () => setTouched(false));
  const tile = (r: RollRow) => { const m = marks[r.person_id]!; const open = detail === r.person_id; return <li key={r.person_id} className={(m.here ? 'here' : 'away') + (open ? ' open' : '')}>
    <button type="button" className="tap" aria-pressed={m.here} disabled={!may} onClick={() => change(r.person_id, m.here ? { here: false, briefed: false, reason: m.reason || REASONS[0]! } : { here: true, briefed: true, reason: '' })}><Helmet name={r.name} off={!m.here} /><span><b>{r.name}</b><small>{r.else ? 'Đang ở ' + r.else : m.here ? [r.trade, m.hours !== String(data!.day_hours) && `${num(Number(m.hours))} giờ`, !m.briefed && 'không họp'].filter(Boolean).join(', ') : `Vắng, ${m.reason.toLowerCase()}`}</small>{r.lacking.length > 0 && <small className="text-danger">Thiếu {r.lacking.join(', ').toLowerCase()}</small>}{Number(m.lost) > 0 && <small className="text-danger">Mất {m.lost} giờ do tai nạn</small>}</span></button>
    {may && <button type="button" className="icon-btn" aria-label={`Chi tiết của ${r.name}`} aria-expanded={open} onClick={() => setDetail(open ? '' : r.person_id)}><Icon name="sliders" size={18} /></button>}
    {open && <div className="tile-more">{m.here ? <><label>Giờ làm<input type="number" min="0" max="24" step="0.5" value={m.hours} onChange={(e) => change(r.person_id, { hours: e.target.value })} /></label><label>Giờ mất do tai nạn<input type="number" min="0" max="24" step="0.5" value={m.lost} onChange={(e) => change(r.person_id, { lost: e.target.value })} /></label><label className="check"><input type="checkbox" checked={m.briefed} onChange={(e) => change(r.person_id, { briefed: e.target.checked })} />Có họp đầu giờ</label></> : <div className="choose">{REASONS.map((x) => <button key={x} type="button" aria-pressed={m.reason === x} onClick={() => change(r.person_id, { reason: x })}>{x}</button>)}</div>}</div>}</li>; };
  return <><PageHead title="Điểm danh"><When bare label="Ngày" value={on} max={today()} required onChange={(d) => go(data?.site_id ?? named, d)} /></PageHead>{error && <p className="form-error">{error}</p>}
    {data && all.data && <SiteStrip sites={data.sites} value={data.site_id} kinds={Object.fromEntries(all.data.rows.map((s) => [s.id, s.kind]))} onPick={(id) => go(id, on)} />}
    {data && rows.length > 0 && <><section className="talk-box"><div className="roll-count"><b>{here.length}<small>/{rows.length}</small></b><span>{saved && !touched ? 'người có mặt, đã lưu' : 'người có mặt'}</span></div><div className="field"><span>Họp đầu giờ hôm nay nói gì?</span><input value={topic} disabled={!may} maxLength={300} list="st-topics" placeholder="Chọn hoặc gõ nội dung an toàn" onChange={(e) => { setTopic(e.target.value); setTouched(true); }} /><datalist id="st-topics">{config.site.topics.map((t) => <option key={t} value={t} />)}</datalist></div></section>
      {crews.map((c) => { const crew = rows.filter((r) => r.company === c); return <section key={c} className="crew-block"><h2>{c || 'Người của công ty'}<span>{crew.filter((r) => marks[r.person_id]!.here).length}/{crew.length}</span></h2><ul className="tiles">{crew.map(tile)}</ul></section>; })}
      {may && <div className="save-bar"><span>{lacking.length > 0 ? <em>{lacking.length} người thiếu giấy tờ đang được tính có mặt</em> : said(data.day)}</span><button type="button" className="button primary" disabled={busy || (saved && !touched)} onClick={() => void store()}>{busy ? 'Đang lưu…' : saved && !touched ? 'Đã lưu' : `Lưu ${here.length} người có mặt`}</button></div>}</>}
    {data && !data.rows.length && <div className="blank"><SiteArt kind="house" /><b>Công trình này chưa có ai</b><span>Vào Nhân lực để điều người tới.</span></div>}</>;
}
