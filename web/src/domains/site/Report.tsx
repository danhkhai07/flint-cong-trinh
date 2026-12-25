// The month, site beside site.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { PageHead, type PageProps } from '../../kit/ui';
import { download, message, useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { Link } from '../../shared/router';
import { can } from '../../shared/session';
import type { ReportRow } from '../../shared/types.gen';
import { report, reportCsv } from './api';
import { Pace, SiteArt } from './bits';
import { hours, monthName, num, short, today, weekday } from './labels';

type Key = 'progress' | 'hours' | 'overdue' | 'down' | 'repair_cost';
export default function Report({ toast }: PageProps) {
  const now = today().slice(0, 7); const [month, setMonth] = useState(now); const { data, error } = useApi(report(month)); const [by, setBy] = useState<Key>('hours'); const costs = can('cost');
  const turn = (n: number) => { const d = new Date(month + '-01T00:00:00Z'); d.setUTCMonth(d.getUTCMonth() + n); setMonth(d.toISOString().slice(0, 7)); }; const most = Math.max(1, ...(data?.hours.map((h) => h.hours) ?? [])); const t = data?.total;
  const rows = [...(data?.rows ?? [])].sort((a, b) => (b[by] ?? 0) - (a[by] ?? 0)); const top = Math.max(1, ...rows.map((r) => r.hours)); const best = data?.hours.reduce((a, b) => (b.hours > a.hours ? b : a), data.hours[0]!);
  const Head = ({ k, children }: { k: Key; children: string }) => <th aria-sort={by === k ? 'descending' : undefined}><button type="button" onClick={() => setBy(k)}>{children}</button></th>;
  const cell = (r: ReportRow) => <tr key={r.id || 'yard'}><th scope="row">{r.id ? <Link to={'/cong-trinh?mo=' + r.id}><SiteArt kind={r.kind} />{r.name}</Link> : r.name}</th><td data-label="Tiến độ">{r.id && <span className="cell-pace"><b className={r.behind ? 'late' : ''}>{num(r.progress)}%</b><Pace value={r.progress} due={r.expected} late={r.behind} /></span>}</td><td data-label="Giờ công"><span className="cell-bar"><b>{num(r.hours, 0)}</b><i style={{ width: (r.hours / top) * 100 + '%' }} /></span></td><td data-label="Ngày có nhật ký">{r.logs}</td><td data-label="Mối nguy">{r.closed}/{r.found} đã đóng{r.overdue > 0 && <small className="text-danger">{r.overdue} quá hạn</small>}</td><td data-label="Máy dừng">{r.down > 0 ? hours(r.down) : '0'}<small>{r.breakdowns} lần hỏng</small></td>{costs && <td data-label="Tiền sửa máy">{fmtMoney(r.repair_cost)}</td>}</tr>;
  return <><PageHead title="Báo cáo"><div className="turn"><button type="button" className="icon-btn back" aria-label="Tháng trước" onClick={() => turn(-1)}><Icon name="next" size={18} /></button><b>{monthName(month)}</b><button type="button" className="icon-btn" aria-label="Tháng sau" disabled={month >= now} onClick={() => turn(1)}><Icon name="next" size={18} /></button></div><button type="button" className="button" onClick={() => void download(reportCsv(month), `cong-trinh-${month}.csv`).catch((e: unknown) => toast(message(e), 'error'))}>Tải Excel</button></PageHead>
    {error && <p className="form-error">{error}</p>}{data && t && <><section className="report-top"><div className="report-hours"><header><div><span>Giờ công cả công ty</span><b>{num(t.hours, 0)}</b></div>{best && best.hours > 0 && <small>Cao nhất {short(best.day)}, {num(best.hours, 0)} giờ</small>}</header>
      <div className="hours-chart" role="img" aria-label={`Giờ công từng ngày trong ${monthName(month).toLowerCase()}`}>{data.hours.map((h) => <span key={h.day} className={h.lost ? 'lost' : ''} title={`${weekday(h.day)} ${short(h.day)}: ${num(h.hours, 0)} giờ${h.lost ? `, mất ${num(h.lost)} giờ vì tai nạn` : ''}`}><i style={{ height: (h.hours / most) * 100 + '%' }} /><small>{Number(h.day.slice(8)) % 5 === 0 || h.day.endsWith('01') ? Number(h.day.slice(8)) : ''}</small></span>)}</div></div>
      <dl><div><dt>Ngày công</dt><dd>{num(t.days, 0)}</dd></div><div><dt>Giờ mất vì tai nạn</dt><dd className={t.lost ? 'late' : ''}>{num(t.lost)}</dd></div><div><dt>Mối nguy đã đóng</dt><dd>{t.closed}<small>/{t.found} mới báo</small></dd></div><div><dt>Máy dừng</dt><dd>{num(t.down, 0)}<small> giờ</small></dd></div>{costs && <div><dt>Tiền sửa máy</dt><dd>{fmtMoney(t.repair_cost)}<small> ₫</small></dd></div>}</dl></section>
      <div className="report-table"><table><thead><tr><th>Công trình</th><Head k="progress">Tiến độ</Head><Head k="hours">Giờ công</Head><th>Ngày có nhật ký</th><Head k="overdue">Mối nguy</Head><Head k="down">Máy dừng</Head>{costs && <Head k="repair_cost">Tiền sửa máy</Head>}</tr></thead><tbody>{rows.map(cell)}</tbody></table></div></>}</>;
}
