// Hazards as people saw them: the photo first, then where it is, who deals with it and until when.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Info } from '../../kit/list';
import { Modal, PageHead, Tabs, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import { asset } from '../../shared/site';
import type { FindingRow, FindingState } from '../../shared/types.gen';
import { finding, findings, settle } from './api';
import { Album, useAct } from './bits';
import { useAnywhere } from './context';
import { AssignForm, FixForm, RefuseForm } from './forms';
import { FINDINGS, short, since } from './labels';

const who = (f: FindingRow) => f.by_link ? (f.reporter ? `${f.reporter}, quét mã` : 'Người quét mã') : f.reporter;
export function HazardSheet({ id, toast, onClose }: PageProps & { id: string; onClose: () => void }) {
  const { data: f, error } = useApi(finding(id)); const [open, setOpen] = useState<'assign' | 'refuse' | 'fix' | null>(null); const { busy, act } = useAct(toast); const shut = () => setOpen(null);
  if (!f) return <Modal sheet title="Mối nguy" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="muted" data-wait>Đang mở…</p>}</Modal>;
  const safety = can('safety'); const before = f.photos.filter((p) => p.role === 'before'); const after = f.photos.filter((p) => p.role === 'after'); const at = ['new', 'fixing', 'fixed', 'closed'].indexOf(f.state);
  return <Modal sheet title={f.what} sub={<span className="muted">{[f.number, f.site_name].join(', ')}</span>} onClose={onClose} footer={<>{f.state === 'new' && safety && <><button type="button" className="button" onClick={() => setOpen('refuse')}>Không xử lý</button><button type="button" className="button primary" onClick={() => setOpen('assign')}>Giao xử lý</button></>}{f.state === 'fixing' && <>{safety && <button type="button" className="button" onClick={() => setOpen('assign')}>Giao người khác</button>}<button type="button" className="button primary" onClick={() => setOpen('fix')}>Báo đã xử lý</button></>}{f.state === 'fixed' && safety && <><button type="button" className="button" onClick={() => setOpen('assign')}>Yêu cầu làm lại</button><button type="button" className="button primary" disabled={busy} onClick={() => void act(() => settle(id), 'Đã xác nhận an toàn.')}>Xác nhận an toàn</button></>}</>}>
    {f.danger && f.state !== 'closed' && f.state !== 'refused' && <p className="alarm"><Icon name="alert" size={18} />Nguy hiểm ngay, dừng việc ở đó tới khi xử lý xong</p>}
    {f.state === 'refused' ? <p className="alarm soft">Không xử lý: {f.answer}</p> : <ol className="steps">{['Báo', 'Giao việc', 'Đã xử lý', 'An toàn'].map((x, i) => <li key={x} className={i <= at ? 'done' : ''}>{x}</li>)}</ol>}
    {(before.length > 0 || after.length > 0) && <div className={'compare' + (after.length ? ' both' : '')}>{before.length > 0 && <figure><Album photos={before} label="Lúc báo" /><figcaption>Lúc báo</figcaption></figure>}{after.length > 0 && <figure><Album photos={after} label="Sau khi xử lý" /><figcaption>Sau khi xử lý</figcaption></figure>}</div>}
    <Info rows={[['Chỗ', f.place], ['Loại', f.kind], ['Người báo', [who(f), since(f.created_at)].join(', ')], ['Điện thoại', f.phone && <a href={'tel:' + f.phone.replace(/[^\d+]/g, '')}>{f.phone}</a>], ['Giao cho', f.assignee], ['Hạn', f.due_day && <span className={f.late ? 'text-danger' : ''}>{short(f.due_day)}{f.late && ', đã quá hạn'}</span>], ['Lời nhắn', f.state !== 'refused' && f.answer], ['Đã làm', f.fix && `${f.fix} (${f.fixed_by})`], ['Xác nhận', f.closed_by && `${f.closed_by}, ${since(f.closed_at)}`]]} />
    {open === 'assign' && <AssignForm row={f} again={f.state === 'fixed'} toast={toast} onClose={shut} />}{open === 'refuse' && <RefuseForm row={f} toast={toast} onClose={shut} />}{open === 'fix' && <FixForm row={f} toast={toast} onClose={shut} />}</Modal>;
}

export function HazardCard({ f, onOpen }: { f: FindingRow; onOpen: () => void }) {
  const before = f.photos.find((p) => p.role === 'before'); const after = f.photos.find((p) => p.role === 'after'); const hot = f.late || (f.danger && (f.state === 'new' || f.state === 'fixing')); const large = (thumb: string) => asset(thumb.startsWith('/') ? thumb.replace('-s.webp', '.webp') : thumb);
  return <button type="button" className={'hazard' + (hot ? ' hot' : '')} onClick={onOpen}><div className={'hazard-pic' + (before && after ? ' both' : '')}>{before && <img src={large(before.thumb)} alt="" loading="lazy" />}{after && <img src={large(after.thumb)} alt="" loading="lazy" />}{!before && !after && <Icon name="alert" size={34} />}{f.danger && f.state !== 'closed' && <em>Phải dừng việc</em>}</div>
    <b>{f.what}</b><span>{[f.place, f.site_name].filter(Boolean).join('. ')}</span><small className={f.late ? 'text-danger' : ''}>{f.state === 'fixing' ? `${f.assignee}, ${f.late ? 'quá hạn' : 'hạn'} ${short(f.due_day)}` : f.state === 'fixed' ? `${f.fixed_by} báo đã xử lý` : `${who(f)}, ${since(f.created_at)}`}</small></button>;
}

type Look = 'open' | FindingState;
export default function Safety(props: PageProps) {
  const { data, error } = useApi(findings); const [look, setLook] = useState<Look>('open'); const id = useParam('mo'); const { hazard } = useAnywhere(); const open = (x: string) => { replaceUrl(x ? '/an-toan?mo=' + x : '/an-toan'); navigateSoft(); };
  const list = data?.rows ?? []; const of = (k: Look) => list.filter((f) => k === 'open' ? ['new', 'fixing', 'fixed'].includes(f.state) : f.state === k); const order = (f: FindingRow) => (f.danger && f.state === 'new' ? 0 : f.late ? 1 : f.state === 'new' ? 2 : f.state === 'fixed' ? 3 : 4); const rows = look === 'open' ? of(look).sort((a, b) => order(a) - order(b)) : of(look);
  return <><PageHead title="An toàn"><button type="button" className="button primary" onClick={() => hazard()}><Icon name="camera" size={18} />Báo mối nguy</button></PageHead>{error && <p className="form-error">{error}</p>}
    <Tabs<Look> label="Mối nguy" value={look} onChange={setLook} tabs={[['open', 'Chưa xong', of('open').length], ['new', FINDINGS.new, of('new').length], ['fixing', FINDINGS.fixing, of('fixing').length], ['fixed', FINDINGS.fixed, of('fixed').length], ['closed', FINDINGS.closed, of('closed').length], ['refused', FINDINGS.refused, of('refused').length]]} />
    <div className="hazards">{rows.map((f) => <HazardCard key={f.id} f={f} onOpen={() => open(f.id)} />)}</div>{data && !rows.length && <p className="calm"><Icon name="check" size={20} />Không có gì ở mục này.</p>}
    {id && <HazardSheet key={id} id={id} {...props} onClose={() => open('')} />}</>;
}
