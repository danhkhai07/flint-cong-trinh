// One site: what has been built, who and what is there, and what is wrong.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Menu, Modal, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay } from '../../shared/format';
import { Link, navigate, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import { asset } from '../../shared/site';
import type { MachineState, SiteDetail, WorkRow } from '../../shared/types.gen';
import { site, sites } from './api';
import { Album, Helmet, Pace, SiteArt, SiteStrip, Standing } from './bits';
import { useAnywhere } from './context';
import { SiteForm, WorkForm } from './forms';
import { FINDINGS, num, short, SITE_STATES, SITES, weekday } from './labels';
import { Poster } from './print';

const BAD: MachineState[] = ['broken', 'lacks'];
function Works({ d, config, toast }: PageProps & { d: SiteDetail }) {
  const [open, setOpen] = useState<WorkRow | 'new' | null>(null); const edit = can('site') && d.state !== 'done';
  return <section className="panel works"><header><h2>Khối lượng</h2>{edit && <button type="button" className="button compact" onClick={() => setOpen('new')}><Icon name="plus" size={16} />Hạng mục</button>}</header>
    <ol>{d.works.map((w) => <li key={w.id}><button type="button" disabled={!edit} onClick={() => setOpen(w)}><span><b>{w.name}</b><small>{num(w.done, 0)} / {num(w.planned, 0)} {w.unit}{w.today > 0 && <em>hôm nay +{num(w.today)} {w.unit}</em>}</small></span><strong>{num(w.share, 0)}%</strong><Pace value={w.share} /></button></li>)}</ol>
    {!d.works.length && <p className="quiet">Thêm hạng mục và khối lượng phải làm. Mỗi ngày ghi nhật ký, tiến độ tự tính.</p>}
    {open && <WorkForm site={d.id} w={open === 'new' ? undefined : open} config={config} toast={toast} onClose={() => setOpen(null)} />}</section>;
}

/** People on site in the last two weeks. */
function TwoWeeks({ d }: { d: SiteDetail }) {
  const most = Math.max(1, ...d.days.map((x) => x.all));
  return <div className="two-weeks" role="img" aria-label={'Quân số hai tuần: ' + d.days.map((x) => `${short(x.day)} ${x.here}`).join(', ')}>{d.days.map((x) => <span key={x.day} title={`${weekday(x.day)} ${short(x.day)}: ${x.all ? `${x.here}/${x.all} người` : 'không điểm danh'}`} className={x.day === d.today ? 'now' : ''}><i style={{ height: (x.here / most) * 100 + '%' }} /></span>)}</div>;
}

function Detail({ id, config, toast }: PageProps & { id: string }) {
  const { data: d, error } = useApi(site(id)); const [open, setOpen] = useState<'edit' | 'code' | null>(null); const { hazard } = useAnywhere();
  if (!d) return error ? <p className="form-error">{error}</p> : <p className="empty" data-wait>Đang mở…</p>;
  const live = d.state !== 'done'; const run = d.state === 'running';
  return <><section className="site-hero"><div className="hero-pic"><SiteArt kind={d.kind} /></div><div className="hero-main">
    <p>{d.code}, {SITES[d.kind].toLowerCase()}{d.state !== 'running' && `, ${SITE_STATES[d.state].toLowerCase()}`}</p><h1>{d.name}</h1><p className="where">{d.address}</p>
    <div className="hero-pace"><b className={d.behind ? 'late' : ''}>{num(d.progress)}<small>%</small></b><div><Pace value={d.progress} due={d.expected} late={d.behind} /><span>{d.due_day ? <>Đáng ra {num(d.expected)}%. Phải xong {fmtDay(d.due_day)}</> : 'Chưa đặt ngày hoàn thành'}</span></div></div>
    <dl><div><dt>Chỉ huy trưởng</dt><dd>{d.manager || 'Chưa có'}{d.phone && <a href={'tel:' + d.phone.replace(/[^\d+]/g, '')}>{d.phone}</a>}</dd></div><div><dt>Chủ đầu tư</dt><dd>{d.client || 'Chưa ghi'}</dd></div><div><dt>Khởi công</dt><dd>{fmtDay(d.start_day)}</dd></div></dl>
    <div className="hero-acts">{can('site') && run && <><Link to={'/diem-danh?ct=' + id} className={'button' + (d.called ? '' : ' primary')}><Icon name="helmet" size={18} />{d.called ? 'Xem điểm danh' : 'Điểm danh'}</Link><Link to={'/nhat-ky-thi-cong?ct=' + id} className="button"><Icon name="note" size={18} />{d.written ? 'Xem nhật ký' : 'Ghi nhật ký'}</Link></>}{live && <button type="button" className="button" onClick={() => hazard(id)}><Icon name="alert" size={18} />Báo mối nguy</button>}
      <Menu items={[live && { label: 'Mã QR báo mối nguy', onClick: () => setOpen('code') }, can('site') && { label: 'Sửa công trình', onClick: () => setOpen('edit') }]} /></div></div></section>
    <div className="site-grid"><div><Works d={d} config={config} toast={toast} />
      {d.pictures.length > 0 && <section className="panel"><header><h2>Ảnh gần đây</h2><Link to={'/nhat-ky-thi-cong?ct=' + id}>Mở nhật ký</Link></header><Album photos={d.pictures} label={d.name} /></section>}</div>
      <div><section className="panel"><header><h2>Người ở công trường</h2>{can('site|safety') && <Link to={'/nhan-luc?ct=' + id}>Xem tất cả</Link>}</header><div className="count-line"><b>{d.called ? d.here : d.people}<small>{d.called ? `/${d.people} có mặt` : ' người, chưa điểm danh'}</small></b><TwoWeeks d={d} /></div>{d.topic && <p className="talk"><Icon name="chat" size={18} />Họp đầu giờ: {d.topic}</p>}
        <ul className="faces">{d.crew.map((p) => <li key={p.id} className={p.here === false ? 'away' : ''} title={[p.name, p.trade, p.lacking.length ? 'thiếu ' + p.lacking.join(', ') : ''].filter(Boolean).join(', ')}><Helmet name={p.name} off={p.here === false} />{p.lacking.length > 0 && <u />}</li>)}</ul></section>
        <section className="panel"><header><h2>Máy ở công trường</h2><Link to="/may">Mở bãi máy</Link></header>{d.fleet.length ? <div className="ground small">{d.fleet.map((m) => <Link key={m.id} to={'/may?mo=' + m.id} className={'stand' + (BAD.includes(m.state) ? ' is-' + m.state : '')}><Standing kind={m.kind} high={120} /><b>{m.name}</b>{m.state === 'broken' && <small>Đang dừng</small>}{m.state === 'lacks' && <small>Thiếu giấy tờ</small>}</Link>)}</div> : <p className="quiet">Chưa có máy nào.</p>}</section>
        <section className="panel"><header><h2>Mối nguy chưa xong</h2><Link to="/an-toan">Mở an toàn</Link></header>{d.hazards.length ? <ul className="mini">{d.hazards.map((f) => <li key={f.id}><Link to={'/an-toan?mo=' + f.id}>{f.photos[0] ? <img src={asset(f.photos[0].thumb)} alt="" /> : <span className="none"><Icon name="alert" size={20} /></span>}<span><b>{f.what}</b><small className={f.late || (f.danger && f.state === 'new') ? 'text-danger' : ''}>{f.late ? 'Quá hạn ' + short(f.due_day) : FINDINGS[f.state]}{f.assignee && f.state === 'fixing' && `, ${f.assignee}`}</small></span></Link></li>)}</ul> : <p className="calm"><Icon name="check" size={20} />Không có mối nguy nào đang mở.</p>}</section></div></div>
    {open === 'edit' && <SiteForm s={d} toast={toast} onClose={() => setOpen(null)} />}{open === 'code' && <Modal title="Mã QR báo mối nguy" onClose={() => setOpen(null)} footer={<button type="button" className="button primary" onClick={() => window.print()}><Icon name="print" size={18} />In dán ở cổng</button>}><Poster name={d.name} company={config.company.name} token={d.token} /></Modal>}</>;
}

export default function SitePage(props: PageProps) {
  const { data, error } = useApi(sites); const named = useParam('mo'); const wanted = useParam('them'); const [adding, setAdding] = useState(Boolean(wanted)); const rows = data?.rows ?? []; const id = named && rows.some((r) => r.id === named) ? named : rows[0]?.id;
  return <>{error && <p className="form-error">{error}</p>}
    {data && <SiteStrip sites={rows.map((r) => ({ id: r.id, name: r.name, note: '' }))} kinds={Object.fromEntries(rows.map((r) => [r.id, r.kind]))} value={id ?? ''} onPick={(x) => navigate('/cong-trinh?mo=' + x)}>{can('site') && <button type="button" className="add" onClick={() => setAdding(true)}><Icon name="plus" size={22} /><span>Thêm công trình</span></button>}</SiteStrip>}
    {id && <Detail key={id} id={id} {...props} />}{data && !id && <div className="blank"><SiteArt kind="house" /><b>Chưa có công trình nào</b></div>}
    {adding && <SiteForm toast={props.toast} onClose={() => setAdding(false)} onSaved={(x) => navigate('/cong-trinh?mo=' + x)} />}</>;
}
