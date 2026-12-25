// Everybody on the sites, by crew, with one answer first: may this person work, and if not, what is missing.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Info } from '../../kit/list';
import { Modal, PageHead, Tabs, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay, normalize } from '../../shared/format';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { PersonRow } from '../../shared/types.gen';
import { people, person, removePaper, sites } from './api';
import { Helmet, Need, SiteArt, useAct } from './bits';
import { MoveForm, PaperForm, PersonForm } from './forms';
import { num } from './labels';
import { PaperList, Stays } from './papers';

function Sheet({ id, config, toast, onClose }: PageProps & { id: string; onClose: () => void }) {
  const { data: p, error } = useApi(person(id)); const [open, setOpen] = useState<string | null>(null); const { act } = useAct(toast);
  if (!p) return <Modal sheet title="Hồ sơ" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="muted" data-wait>Đang mở…</p>}</Modal>;
  const here = p.days.filter((d) => d.here); const shut = () => setOpen(null); const tel = p.phone.replace(/[^\d+]/g, '');
  return <Modal sheet title={p.name} sub={<span className="muted">{[p.code, p.trade].filter(Boolean).join(', ')}</span>} onClose={onClose} footer={<>{can('site') && !p.gone && <button type="button" className="button" onClick={() => setOpen('move')}>Điều đi</button>}<button type="button" className="button primary" onClick={() => setOpen('edit')}>Sửa hồ sơ</button></>}>
    <div className="person-hero"><Helmet name={p.name} /><div>{p.gone ? <span className="verdict">Đã nghỉ<small>từ {fmtDay(p.end_day)}</small></span> : <Need list={p.lacking} soon={p.soon} />}<span>{p.site_name || 'Chưa phân công'}</span></div>{tel && <a className="button" href={'tel:' + tel}><Icon name="phone" size={18} />Gọi</a>}</div>
    <div className="meter-row"><div><b>{here.length}</b><span>ngày công tháng này</span></div><div><b>{num(p.days.reduce((n, d) => n + d.hours, 0))}</b><span>giờ công</span></div><div><b>{here.filter((d) => d.briefed).length}</b><span>buổi họp đầu giờ</span></div></div>
    <PaperList list={p.papers} onAdd={(k) => setOpen('paper:' + k)} onDrop={(x) => void act(() => removePaper('people', x), 'Đã xóa giấy tờ.')} />
    <Info rows={[['Số CCCD', p.citizen_id], ['Điện thoại', p.phone], ['Tổ đội', p.company || 'Người của công ty'], ['Vào làm', fmtDay(p.start_day)], ['Máy phụ trách', p.machines.map((m) => m.name).join(', ')], ['Tài khoản', p.account], ['Ghi chú', p.note]]} /><Stays list={p.stays} />
    {open === 'edit' && <PersonForm p={p} config={config} toast={toast} onClose={shut} />}{open === 'move' && <MoveForm people={[id]} from={p.site_id} title={p.name} toast={toast} onClose={shut} />}{open?.startsWith('paper:') && <PaperForm of="people" owner={id} name={p.name} kinds={config.site.personPapers} kind={open.slice(6)} toast={toast} onClose={shut} />}</Modal>;
}

type Look = 'all' | 'lacking' | 'soon' | 'gone';
export default function People(props: PageProps) {
  const { data, error } = useApi(people); const all = useApi(sites); const site = useParam('ct') ?? ''; const [look, setLook] = useState<Look>(useParam('thieu') ? 'lacking' : 'all'); const [q, setQ] = useState(''); const [open, setOpen] = useState<string | null>(useParam('mo')); const [adding, setAdding] = useState(false); const [picked, setPicked] = useState<string[]>([]); const [moving, setMoving] = useState(false);
  const go = (id: string) => { replaceUrl(id ? '/nhan-luc?ct=' + id : '/nhan-luc'); navigateSoft(); setPicked([]); };
  const fits: Record<Look, (p: PersonRow) => boolean> = { all: (p) => !p.gone, lacking: (p) => !p.gone && p.lacking.length > 0, soon: (p) => !p.gone && !p.lacking.length && p.soon.length > 0, gone: (p) => p.gone };
  const near = (data?.rows ?? []).filter((p) => !site || p.site_id === site || (site === '-' && !p.site_id)); const rows = near.filter(fits[look]).filter((p) => normalize(`${p.name} ${p.code} ${p.phone} ${p.trade} ${p.citizen_id}`).includes(normalize(q.trim()))); const count = (k: Look) => near.filter(fits[k]).length;
  const crews = [...new Set(rows.map((p) => p.company))].sort((a, b) => a.localeCompare(b, 'vi')); const running = (all.data?.rows ?? []).filter((s) => s.state !== 'done'); const may = can('site');
  return <><PageHead title="Nhân lực"><label className="search"><span className="sr-only">Tìm người</span><input type="search" value={q} placeholder="Tìm tên, nghề, số CCCD" onChange={(e) => setQ(e.target.value)} /></label><button type="button" className="button primary" onClick={() => setAdding(true)}><Icon name="plus" size={18} />Thêm người</button></PageHead>
    {error && <p className="form-error">{error}</p>}
    <div className="site-strip" role="tablist" aria-label="Công trình"><button type="button" role="tab" aria-selected={!site} onClick={() => go('')}><Icon name="users" size={26} /><span>Tất cả</span></button>{running.map((s) => <button key={s.id} type="button" role="tab" aria-selected={site === s.id} onClick={() => go(s.id)}><SiteArt kind={s.kind} /><span>{s.name}</span></button>)}{data?.rows.some((p) => !p.gone && !p.site_id) && <button type="button" role="tab" aria-selected={site === '-'} onClick={() => go('-')}><Icon name="home" size={26} /><span>Chưa phân công</span></button>}</div>
    <Tabs<Look> label="Nhân lực" value={look} onChange={(v) => { setLook(v); setPicked([]); }} tabs={[['all', 'Đang làm', count('all')], ['lacking', 'Chưa đạt', count('lacking')], ['soon', 'Sắp hết hạn', count('soon')], ['gone', 'Đã nghỉ', count('gone')]]} />
    {crews.map((c) => { const crew = rows.filter((p) => p.company === c); return <section key={c} className="crew-block"><h2>{c || 'Người của công ty'}<span>{crew.length}</span></h2><ul className="people">{crew.map((p) => <li key={p.id} className={picked.includes(p.id) ? 'picked' : ''}>{may && !p.gone && <input type="checkbox" aria-label={'Chọn ' + p.name} checked={picked.includes(p.id)} onChange={(e) => setPicked(e.target.checked ? [...picked, p.id] : picked.filter((x) => x !== p.id))} />}
      <button type="button" onClick={() => setOpen(p.id)}><Helmet name={p.name} off={p.here === false} /><span><b>{p.name}</b><small>{[p.trade, p.machines[0]?.name, !site && p.site_name].filter(Boolean).join(', ')}</small></span>{!p.gone && <Need list={p.lacking} soon={p.soon} />}</button></li>)}</ul></section>; })}
    {data && !rows.length && <p className="calm"><Icon name={look === 'lacking' ? 'check' : 'users'} size={20} />{look === 'lacking' && !q ? 'Ai cũng đủ giấy tờ.' : 'Không có ai ở mục này.'}</p>}
    {picked.length > 0 && <div className="pick-bar"><b>{picked.length} người</b><button type="button" className="button" onClick={() => setPicked([])}>Bỏ chọn</button><button type="button" className="button primary" onClick={() => setMoving(true)}>Điều đi</button></div>}
    {moving && <MoveForm people={picked} from={site || '-'} title={`${picked.length} người`} toast={props.toast} onClose={() => setMoving(false)} onMoved={() => setPicked([])} />}{open && <Sheet key={open} id={open} {...props} onClose={() => setOpen(null)} />}{adding && <PersonForm {...props} site={site === '-' ? '' : site} onClose={() => setAdding(false)} />}</>;
}
