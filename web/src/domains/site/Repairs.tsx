// Machines that broke: how long each has stood still, and how far the repair is.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Info } from '../../kit/list';
import { Modal, PageHead, Tabs, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { BreakdownRow } from '../../shared/types.gen';
import { repair, repairs } from './api';
import { Album, MachineArt } from './bits';
import { useAnywhere } from './context';
import { MendedForm, PlanForm } from './forms';
import { hours, METHODS, short, since } from './labels';

const Quarter = ({ value }: { value: number }) => <span className="quarters" role="img" aria-label={`Đã sửa ${value}%`}>{[25, 50, 75, 100].map((n) => <i key={n} className={value >= n ? 'on' : ''} />)}</span>;
type Doing = 'plan' | 'done';
function Forms({ row, doing, toast, onClose }: { row: BreakdownRow; doing: Doing; toast: PageProps['toast']; onClose: () => void }) { return doing === 'plan' ? <PlanForm row={row} toast={toast} onClose={onClose} /> : <MendedForm row={row} toast={toast} onClose={onClose} />; }

function Sheet({ id, toast, onClose }: PageProps & { id: string; onClose: () => void }) {
  const { data: r, error } = useApi(repair(id)); const [doing, setDoing] = useState<Doing | null>(null);
  if (!r) return <Modal sheet title="Sửa máy" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="muted" data-wait>Đang mở…</p>}</Modal>;
  const costs = can('cost');
  return <Modal sheet title={r.machine} sub={<span className="muted">{[r.number, r.site_name].filter(Boolean).join(', ')}</span>} onClose={onClose} footer={can('machine') && r.state !== 'done' && <>{r.state === 'repairing' && <button type="button" className="button" onClick={() => setDoing('plan')}>Cập nhật</button>}<button type="button" className="button primary" onClick={() => setDoing(r.state === 'waiting' ? 'plan' : 'done')}>{r.state === 'waiting' ? 'Lên phương án sửa' : 'Sửa xong'}</button></>}>
    <div className={'machine-hero' + (r.stopped && r.state !== 'done' ? ' is-broken' : '')}><MachineArt kind={r.kind} /><div><b>{r.state === 'done' ? 'Đã sửa xong' : r.stopped ? `Dừng ${hours(r.down)}` : 'Vẫn chạy được'}</b><Quarter value={r.progress} /></div></div><p className="problem">{r.problem}</p><Album photos={r.photos} label={r.machine} />
    <Info rows={[['Báo hỏng', `${r.reported_by}, ${since(r.reported_at)}`], ['Nguyên nhân', r.cause], ['Cách sửa', r.state !== 'waiting' && METHODS[r.method]], ['Bên sửa', r.vendor], ['Hẹn xong', r.due_day && <span className={r.late ? 'text-danger' : ''}>{short(r.due_day)}{r.late && ', đã quá hẹn'}</span>], ['Dự kiến', costs && r.estimate > 0 && fmtMoney(r.estimate) + ' ₫'], ['Chi phí thật', costs && r.state === 'done' && fmtMoney(r.cost) + ' ₫'], ['Máy dừng', r.state === 'done' && r.down > 0 && hours(r.down)], ['Kết quả', r.result]]} />
    {doing && <Forms row={r} doing={doing} toast={toast} onClose={() => setDoing(null)} />}</Modal>;
}

type Look = 'open' | 'done';
export default function Repairs(props: PageProps) {
  const { data, error } = useApi(repairs); const [look, setLook] = useState<Look>('open'); const [doing, setDoing] = useState<[BreakdownRow, Doing] | null>(null); const id = useParam('mo'); const { broken } = useAnywhere(); const open = (x: string) => { replaceUrl(x ? '/sua-may?mo=' + x : '/sua-may'); navigateSoft(); };
  const list = data?.rows ?? []; const of = (k: Look) => list.filter((r) => (r.state === 'done') === (k === 'done')); const rank = (r: BreakdownRow) => (r.stopped ? 0 : 2) + (r.state === 'waiting' ? 0 : 1); const rows = look === 'open' ? of('open').sort((a, b) => rank(a) - rank(b)) : of('done');
  return <><PageHead title="Sửa máy"><button type="button" className="button primary" onClick={broken}><Icon name="wrench" size={18} />Báo hỏng máy</button></PageHead>{error && <p className="form-error">{error}</p>}
    <Tabs<Look> label="Phiếu sửa" value={look} onChange={setLook} tabs={[['open', 'Đang hỏng', of('open').length], ['done', 'Đã sửa xong', of('done').length]]} />
    <ul className="repairs">{rows.map((r) => <li key={r.id} className={r.state !== 'done' && (r.stopped || r.late) ? 'hot' : ''}><button type="button" className="repair-main" onClick={() => open(r.id)}><MachineArt kind={r.kind} /><span><b>{r.machine}</b><span>{r.problem}</span><small>{[r.site_name, r.vendor || r.reported_by].filter(Boolean).join('. ')}</small></span></button>
      <div className="repair-time">{r.state === 'done' ? <><b>{r.down > 0 ? hours(r.down) : 'Không dừng'}</b><small>{r.down > 0 ? 'máy đã dừng' : 'vẫn chạy khi chờ'}</small></> : <><b className={r.stopped ? 'late' : ''}>{r.stopped ? hours(r.down) : 'Vẫn chạy'}</b><small>{r.due_day ? <span className={r.late ? 'text-danger' : ''}>hẹn xong {short(r.due_day)}</span> : r.stopped ? 'đã dừng' : 'chờ sửa'}</small></>}</div><div className="repair-far"><Quarter value={r.progress} /><small>{r.state === 'done' ? can('cost') ? fmtMoney(r.cost) + ' ₫' : 'Xong' : r.state === 'waiting' ? 'Chưa ai xem' : r.cause}</small></div>
      {r.state !== 'done' && can('machine') && <button type="button" className={'button' + (r.state === 'waiting' ? ' primary' : '')} onClick={() => setDoing([r, r.state === 'waiting' ? 'plan' : r.progress >= 75 ? 'done' : 'plan'])}>{r.state === 'waiting' ? 'Lên phương án' : r.progress >= 75 ? 'Sửa xong' : 'Cập nhật'}</button>}</li>)}</ul>
    {data && !rows.length && <p className="calm"><Icon name="check" size={20} />{look === 'open' ? 'Không có máy nào hỏng.' : 'Chưa có máy nào sửa xong trong hai tháng qua.'}</p>}
    {id && <Sheet key={id} id={id} {...props} onClose={() => open('')} />}{doing && <Forms row={doing[0]} doing={doing[1]} toast={props.toast} onClose={() => setDoing(null)} />}</>;
}
