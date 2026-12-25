// The first page: every site as it stands today with its people and machines, and beside them what cannot wait.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Rolling } from '../../kit/motion';
import type { PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { Link } from '../../shared/router';
import { asset } from '../../shared/site';
import type { Home as HomeView, SiteRow, Todo, TodoKind } from '../../shared/types.gen';
import { home } from './api';
import { MachineArt, Pace, SiteArt, Standing } from './bits';
import { num, short, weekday } from './labels';

const whole = (n: number) => num(n, 0);
const daysBetween = (from: string, to: string) => Math.round((Date.parse(to) - Date.parse(from)) / 864e5);

/** The board at the gate of every site: days without an accident. */
function SafetyBoard({ data }: { data: HomeView }) {
  const n = data.safe_since ? Math.min(999, daysBetween(data.safe_since, data.today)) : 0;
  return <Link to="/bao-cao" className="safe-board"><Icon name="shield" size={22} />{data.safe_since ? <><span>Số ngày an toàn</span><b className="flip" aria-label={`${n} ngày`}>{String(n).padStart(3, '0').split('').map((d, i) => <i key={i}>{d}</i>)}</b><small>{whole(data.safe_hours)} giờ công, từ {short(data.safe_since)}</small></> : <><span>Giờ công an toàn</span><b>{whole(data.safe_hours)}</b><small>Chưa có tai nạn mất giờ công</small></>}</Link>;
}

function SiteCard({ s }: { s: SiteRow }) {
  const broken = s.machines.filter((m) => m.state === 'broken').length;
  return <Link to={'/cong-trinh?mo=' + s.id} className={'site-card' + (s.state === 'paused' ? ' paused' : '')}>
    <div className="scene"><SiteArt kind={s.kind} />{s.machines.length > 0 && <div className="crew">{s.machines.slice(0, 5).map((m) => <span key={m.id} className={m.state === 'broken' ? 'is-broken' : ''} title={m.name + (m.state === 'broken' ? ', đang dừng' : '')}><Standing kind={m.kind} high={82} /></span>)}{s.machines.length > 5 && <em>+{s.machines.length - 5}</em>}</div>}</div>
    <h2>{s.name}</h2>
    <div className="site-pace"><b className={s.behind ? 'late' : ''}>{num(s.progress)}<small>%</small></b><Pace value={s.progress} due={s.expected} late={s.behind} /></div>
    <p>{s.state === 'paused' ? <span>Tạm dừng</span> : <span className={s.called ? '' : 'none'}><Icon name="helmet" size={17} />{s.called ? `${s.here}/${s.people} người` : `${s.people} người, chưa điểm danh`}</span>}
      {s.findings > 0 && <span className={s.danger ? 'bad' : ''}><Icon name="alert" size={17} />{s.findings} mối nguy</span>}{broken > 0 && <span className="bad"><Icon name="wrench" size={17} />{broken} máy dừng</span>}</p></Link>;
}

const NEXT: Record<TodoKind, [label: string, to: (t: Todo) => string]> = {
  finding: ['Giao xử lý', (t) => '/an-toan?mo=' + t.id], late: ['Đôn đốc', (t) => '/an-toan?mo=' + t.id], verify: ['Kiểm tra lại', (t) => '/an-toan?mo=' + t.id], repair: ['Xem máy', (t) => '/sua-may?mo=' + t.id], roll: ['Điểm danh', (t) => '/diem-danh?ct=' + t.id], diary: ['Ghi nhật ký', (t) => '/nhat-ky-thi-cong?ct=' + t.id],
  person_paper: ['Xem ai', (t) => '/nhan-luc?ct=' + t.id + '&thieu=1'], machine_paper: ['Bổ sung', (t) => '/may?mo=' + t.id], service: ['Bảo dưỡng', (t) => '/may?mo=' + t.id], rent: ['Xem máy', (t) => '/may?mo=' + t.id], behind: ['Xem tiến độ', (t) => '/cong-trinh?mo=' + t.id],
};
const ICONS: Partial<Record<TodoKind, string>> = { roll: 'helmet', diary: 'note', person_paper: 'badge', behind: 'chart', finding: 'alert', late: 'alert', verify: 'alert' };
function Task({ t }: { t: Todo }) {
  const [label, to] = NEXT[t.kind];
  return <li className={t.urgent ? 'urgent' : ''}><Link to={to(t)}><span className="task-pic">{t.thumb ? <img src={asset(t.thumb)} alt="" /> : t.shape ? <MachineArt kind={t.shape} /> : <Icon name={ICONS[t.kind] ?? 'doc'} size={22} />}</span><span><b>{t.title}</b><small>{[t.note, t.site].filter(Boolean).join('. ')}</small></span><em>{label}</em></Link></li>;
}

const FEW = 8; // what is seen first: the rest is behind a button
export default function Home(_: PageProps) {
  const { data, error } = useApi(home); const [all, setAll] = useState(false);
  if (!data) return error ? <p className="form-error">{error}</p> : <p className="empty" data-wait>Đang mở…</p>;
  const day = data.today; const shown = all || data.todos.length <= FEW + 1 ? data.todos : data.todos.slice(0, FEW); const more = data.todos.length - shown.length; const urgent = shown.filter((t) => t.urgent); const rest = shown.filter((t) => !t.urgent); const live = data.sites.filter((s) => s.state !== 'done');
  return <div className="today">
    <header className="today-head"><div><p>{weekday(day)}, {short(day)}</p><h1><Rolling value={data.here} format={whole} /><small>/{data.people} người</small></h1><span>{data.called < data.running ? `đang ở công trường, ${data.called}/${data.running} nơi đã điểm danh` : `đang ở ${data.running} công trường`}</span></div>
      <Link to="/may" className="today-fig"><b>{data.working}<small>/{data.machines}</small></b><span>máy ở công trường</span>{data.standing > 0 && <em>{data.standing} máy dừng</em>}</Link>
      <Link to="/an-toan" className="today-fig"><b>{data.open}</b><span>mối nguy chưa xong</span>{data.late > 0 && <em>{data.late} quá hạn</em>}</Link>
      <SafetyBoard data={data} /></header>
    <div className="today-body"><div className="site-cards">{live.map((s) => <SiteCard key={s.id} s={s} />)}{!live.length && <div className="blank"><SiteArt kind="house" /><b>Chưa có công trình nào</b><Link to="/cong-trinh?them=1" className="button primary">Thêm công trình</Link></div>}</div>
      <aside className="todo"><h2>Cần xử lý <span>{data.todos.length}</span></h2>{urgent.length > 0 && <ul>{urgent.map((t) => <Task key={t.kind + t.id} t={t} />)}</ul>}{rest.length > 0 && <><h3>Trong hôm nay</h3><ul>{rest.map((t) => <Task key={t.kind + t.id} t={t} />)}</ul></>}{more > 0 && <button type="button" className="button todo-more" onClick={() => setAll(true)}>Xem thêm {more} việc</button>}{!data.todos.length && <p className="calm"><Icon name="check" size={20} />Không có gì phải xử lý.</p>}</aside></div></div>;
}
