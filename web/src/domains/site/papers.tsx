import { Icon } from '../../kit/icons';
import { fmtDay } from '../../shared/format';
import type { Checked, PaperState, Stay } from '../../shared/types.gen';
import { short } from './labels';

const SAID: Record<PaperState, string> = { valid: 'Còn hạn', soon: 'Sắp hết hạn', expired: 'Đã hết hạn', missing: 'Chưa có' };
/** The papers somebody or something has to carry, one line for each kind. */
export function PaperList({ list, onAdd, onDrop }: { list: Checked[]; onAdd?: (kind: string) => void; onDrop?: (id: string) => void }) {
  return <section className="part"><h3>Giấy tờ</h3><ul className="papers">{list.map((p) => { const bad = p.required && (p.state === 'missing' || p.state === 'expired'); return <li key={p.kind} className={bad ? 'bad' : p.state}><Icon name={bad ? 'close' : p.state === 'missing' ? 'minus' : 'check'} size={16} /><div><b>{p.label}</b><small>{p.paper ? `${SAID[p.state]}${p.paper.expires ? `, đến ${fmtDay(p.paper.expires)}` : ', không thời hạn'}${p.paper.number ? `, số ${p.paper.number}` : ''}` : p.required ? 'Bắt buộc, chưa có' : 'Chưa có'}</small></div>
    {p.paper && onDrop && <button type="button" className="icon-btn" aria-label={`Xóa ${p.label}`} onClick={() => { if (window.confirm(`Xóa ${p.label.toLowerCase()} này?`)) onDrop(p.paper!.id); }}><Icon name="trash" size={16} /></button>}{onAdd && <button type="button" className={'button compact' + (bad ? ' primary' : '')} onClick={() => onAdd(p.kind)}>{p.paper ? 'Gia hạn' : 'Thêm'}</button>}</li>; })}</ul></section>;
}
export const Stays = ({ list }: { list: Stay[] }) => list.length > 0 && <section className="part"><h3>Đã ở đâu</h3><ol className="stays">{list.map((s, i) => <li key={i} className={i ? '' : 'now'}><b>{s.site_name}</b><small>{s.until ? `${short(s.day)} đến ${short(s.until)}` : `Từ ${fmtDay(s.day)}`}</small></li>)}</ol></section>;
