// The page of a worker with one phone and dirty hands: today, my machine, what I have to deal with, my papers.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import type { PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import type { MachineRow } from '../../shared/types.gen';
import { mine } from './api';
import { MachineArt, Need } from './bits';
import { useAnywhere } from './context';
import { BreakForm, CheckForm } from './forms';
import { FINDINGS, num, short, weekday } from './labels';
import { PaperList } from './papers';
import { HazardCard, HazardSheet } from './Safety';

export default function Mine(props: PageProps) {
  const { data, error } = useApi(mine); const [check, setCheck] = useState<MachineRow | null>(null); const [broke, setBroke] = useState<MachineRow | null>(null); const [open, setOpen] = useState(''); const { hazard } = useAnywhere();
  if (!data) return error ? <p className="form-error">{error}</p> : <p className="empty" data-wait>Đang mở…</p>;
  const me = data.me; const here = data.days.filter((d) => d.here);
  return <div className="mine"><header><p>{weekday(data.today)}, {short(data.today)}</p><h1>{props.config.user?.name}</h1><span>{me ? me.site_name || 'Chưa được phân công trình' : 'Tài khoản này chưa gắn với hồ sơ nào'}</span></header>
    {me && <section className="mine-day"><div><b>{data.day ? data.day.here ? 'Có mặt' : 'Vắng' : 'Chưa điểm danh'}</b><span>hôm nay</span></div><div><b>{here.length}</b><span>ngày công tháng này</span></div><div><b>{num(here.reduce((n, d) => n + d.hours, 0))}</b><span>giờ</span></div></section>}{data.topic && <p className="talk"><Icon name="chat" size={18} />Họp đầu giờ: {data.topic}</p>}
    {data.machines.map((m) => <section key={m.id} className={'my-machine is-' + m.state}><div className="ground"><MachineArt kind={m.kind} /></div><h2>{m.name}</h2><p>{m.breakdown ? `Đang chờ sửa: ${m.breakdown.problem}` : m.checked ? m.bad ? `Đã kiểm tra, chưa ổn: ${m.bad.toLowerCase()}` : `Đã kiểm tra, ${num(m.hours)} giờ máy` : 'Chưa kiểm tra hôm nay'}</p><div className="big-acts"><button type="button" className={'button' + (m.checked || m.state === 'broken' ? '' : ' primary')} onClick={() => setCheck(m)}><Icon name="check" size={20} />{m.checked ? 'Kiểm tra lại' : 'Kiểm tra máy'}</button>{!m.breakdown && <button type="button" className="button" onClick={() => setBroke(m)}><Icon name="wrench" size={20} />Báo hỏng</button>}</div></section>)}
    <button type="button" className="see-something" onClick={() => hazard()}><Icon name="camera" size={26} /><span><b>Thấy chỗ nguy hiểm?</b>Chụp ảnh, gửi ngay cho cán bộ an toàn</span></button>
    {data.tasks.length > 0 && <section><h2>Việc giao cho bạn</h2><div className="hazards">{data.tasks.map((f) => <HazardCard key={f.id} f={f} onOpen={() => setOpen(f.id)} />)}</div></section>}
    {me && <section className="panel"><header><h2>Giấy tờ của bạn</h2><Need list={me.lacking} soon={me.soon} /></header><PaperList list={data.papers} /></section>}
    {data.reported.length > 0 && <section className="panel"><header><h2>Bạn đã báo</h2></header><ul className="lines">{data.reported.map((f) => <li key={f.id}><button type="button" className="linkish" onClick={() => setOpen(f.id)}>{f.what}</button><b>{FINDINGS[f.state]}</b></li>)}</ul></section>}
    {check && <CheckForm m={check} {...props} onClose={() => setCheck(null)} />}{broke && <BreakForm m={broke} toast={props.toast} onClose={() => setBroke(null)} />}{open && <HazardSheet key={open} id={open} {...props} onClose={() => setOpen('')} />}</div>;
}
