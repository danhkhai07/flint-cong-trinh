import type { FindingState, MachineKind, MachineState, Method, SiteKind, SiteState } from '../../shared/types.gen';

export const SITES: Record<SiteKind, string> = { tower: 'Nhà cao tầng', pit: 'Hố đào, tầng hầm', bridge: 'Cầu', factory: 'Nhà xưởng', road: 'Đường', house: 'Nhà ở thấp tầng' };
export const SITE_STATES: Record<SiteState, string> = { running: 'Đang thi công', paused: 'Tạm dừng', done: 'Đã hoàn thành' };
export const MACHINES: Record<MachineKind, string> = { excavator: 'Máy đào', drill: 'Khoan cọc nhồi', grab: 'Đào tường vây', crawler: 'Cẩu xích', tower: 'Cẩu tháp', dozer: 'Máy ủi', loader: 'Máy xúc lật', roller: 'Xe lu', dump: 'Xe ben', mixer: 'Xe trộn bê tông', pump: 'Xe bơm bê tông', generator: 'Máy phát điện' };
/** How tall a machine stands beside the others, so that a yard looks like one. */
export const TALL: Record<MachineKind, number> = { tower: 1, drill: .95, grab: .9, crawler: .92, excavator: .62, dozer: .4, loader: .4, roller: .42, dump: .43, mixer: .44, pump: .46, generator: .36 };
export const MACHINE_STATES: Record<MachineState, string> = { broken: 'Đang dừng', limping: 'Chờ sửa, vẫn chạy', lacks: 'Thiếu giấy tờ', ready: 'Chạy được', parked: 'Ở bãi' };
export const METHODS: Record<Method, string> = { own: 'Tự sửa', mechanic: 'Gọi thợ tới', workshop: 'Giao xưởng ngoài' };
export const FINDINGS: Record<FindingState, string> = { new: 'Chờ giao', fixing: 'Đang xử lý', fixed: 'Chờ kiểm tra lại', closed: 'Đã an toàn', refused: 'Không xử lý' };

const pad = (n: number) => String(n).padStart(2, '0');
export const dayOf = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
export const today = () => dayOf(new Date());
export const plus = (day: string, n: number) => { const d = new Date(day + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() + n); return d.toISOString().slice(0, 10); };
const WEEKDAYS = ['Chủ nhật', 'Thứ hai', 'Thứ ba', 'Thứ tư', 'Thứ năm', 'Thứ sáu', 'Thứ bảy'];
export const weekday = (day: string) => WEEKDAYS[new Date(day + 'T00:00:00Z').getUTCDay()]!;
export const short = (day: string) => day ? `${day.slice(8)}/${day.slice(5, 7)}` : '';
export const said = (day: string) => day === today() ? 'Hôm nay' : day === plus(today(), -1) ? 'Hôm qua' : day === plus(today(), 1) ? 'Ngày mai' : `${weekday(day)}, ${short(day)}`;
export const monthName = (month: string) => `Tháng ${Number(month.slice(5))}/${month.slice(0, 4)}`;
export const num = (n: number, digits = 1) => n.toLocaleString('vi-VN', { maximumFractionDigits: digits });
export const hours = (n: number) => n < 48 ? `${num(n, 0)} giờ` : `${num(Math.floor(n / 24), 0)} ngày`;
/** What people say of a moment that is not long ago. */
export function since(iso: string) {
  const h = (Date.now() - new Date(iso).getTime()) / 36e5;
  return h < 1 ? `${Math.max(1, Math.round(h * 60))} phút trước` : h < 24 ? `${Math.floor(h)} giờ trước` : h < 720 ? `${Math.floor(h / 24)} ngày trước` : short(dayOf(new Date(iso)));
}
