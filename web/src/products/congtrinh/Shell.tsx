import { useMemo, useState, type ComponentType, type ReactNode } from 'react';
import '@fontsource/barlow-condensed/600.css';
import '@fontsource/barlow-condensed/700.css';
import AppShell, { type Product } from '../common/AppShell';
import { twoLooks } from '../common/twoLooks';
import PhoneDock, { type DockAction } from '../common/PhoneDock';
import type { MenuSection, RouteProps } from '../common/sections';
import './look.css';
import './pages.css';
import Audit from '../../domains/access/Audit';
import Users from '../../domains/access/Users';
import { machines, mine } from '../../domains/site/api';
import { AnywhereContext, useAnywhere } from '../../domains/site/context';
import Diary from '../../domains/site/Diary';
import { BreakForm, HazardForm } from '../../domains/site/forms';
import Home from '../../domains/site/Home';
import Mine from '../../domains/site/Mine';
import People from '../../domains/site/People';
import Repairs from '../../domains/site/Repairs';
import Report from '../../domains/site/Report';
import Roll from '../../domains/site/Roll';
import Safety from '../../domains/site/Safety';
import SitePage from '../../domains/site/SitePage';
import Yard from '../../domains/site/Yard';
import { Icon, setDrawings } from '../../kit/icons';
import type { PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { can } from '../../shared/session';
import type { App } from '../../shared/types.gen';
import { DRAWINGS } from './drawings';
import Settings from './Settings';

setDrawings(DRAWINGS);
const office = 'site|safety|machine';
// The menu follows a day on site: who is there, what is dangerous, which machine stands still, what was built.
const sections = (): MenuSection[] => [
  { label: 'Hôm nay', icon: 'today', links: [['/', 'Hôm nay', office]] },
  { label: 'Công trình', icon: 'crane', links: [['/cong-trinh', 'Công trình', office]] },
  { label: 'Điểm danh', icon: 'helmet', links: [['/diem-danh', 'Điểm danh', 'site|safety']] },
  { label: 'An toàn', icon: 'shield', links: [['/an-toan', 'An toàn', office]] },
  { label: 'Bãi máy', icon: 'digger', links: [['/may', 'Bãi máy', office]] },
  { label: 'Sửa máy', icon: 'wrench', links: [['/sua-may', 'Sửa máy', 'site|machine']] },
  { label: 'Nhật ký', icon: 'note', links: [['/nhat-ky-thi-cong', 'Nhật ký', office]] },
  { label: 'Nhân lực', icon: 'users', links: [['/nhan-luc', 'Nhân lực', 'site|safety']] },
  { label: 'Báo cáo', icon: 'chart', links: [['/bao-cao', 'Báo cáo', office]] },
  { label: 'Của tôi', icon: 'person', links: [['/cua-toi', 'Của tôi', '']] },
  { label: 'Cấu hình', icon: 'gear', links: [['/cau-hinh', 'Cấu hình', 'settings'], ['/tai-khoan', 'Tài khoản', 'users'], ['/nhat-ky', 'Lịch sử thao tác', 'settings']] },
];
const PAGES: Record<string, ComponentType<RouteProps>> = { '/': Home, '/cong-trinh': SitePage, '/diem-danh': Roll, '/an-toan': Safety, '/may': Yard, '/sua-may': Repairs, '/nhat-ky-thi-cong': Diary, '/nhan-luc': People, '/bao-cao': Report, '/cua-toi': Mine, '/cau-hinh': Settings, '/tai-khoan': Users, '/nhat-ky': Audit as ComponentType<RouteProps> };

/** Two things can be done wherever somebody is: report a hazard, and report a broken machine. */
function Around({ children, ...props }: PageProps & { children: ReactNode }) {
  const [site, setSite] = useState<string | null>(null); const [broken, setBroken] = useState(false); const anywhere = useMemo(() => ({ hazard: (id = '') => setSite(id), broken: () => setBroken(true) }), []);
  return <AnywhereContext.Provider value={anywhere}>{children}{site !== null && <HazardForm {...props} site={site} onClose={() => setSite(null)} />}{broken && <Broken {...props} onClose={() => setBroken(false)} />}</AnywhereContext.Provider>;
}
function Broken({ toast, onClose }: PageProps & { onClose: () => void }) {
  const all = useApi(can(office) ? machines : null); const own = useApi(can(office) ? null : mine);
  return <BreakForm machines={(all.data?.rows ?? own.data?.machines ?? []).filter((m) => m.active && !m.breakdown)} toast={toast} onClose={onClose} />;
}

const congTrinh: Product = {
  pile: twoLooks(import.meta.glob<string>('./bo-cuc/*.webp', { eager: true, query: '?url&no-inline', import: 'default' })),
  sections, order: ['today', 'crane', 'helmet', 'shield', 'digger', 'wrench', 'note', 'users', 'chart'], visitors: () => ['owner', 'manager', 'safety', 'machine', 'operator'],
  route(path, props) { const Page = PAGES[path]; return Page ? <Page {...props} /> : null; },
  Primary({ className }) { const { hazard } = useAnywhere(); return <button type="button" className={className} onClick={() => hazard()}><Icon name="camera" size={19} />Báo mối nguy</button>; },
  Around,
  Phone(props) {
    const { hazard, broken } = useAnywhere(); const worker = !can(office);
    const actions: DockAction[] = [{ label: 'Báo mối nguy', icon: 'camera', run: () => hazard() }, ...(can('site') ? [{ label: 'Điểm danh', icon: 'helmet', to: '/diem-danh' }, { label: 'Ghi nhật ký', icon: 'note', to: '/nhat-ky-thi-cong' }] : []), { label: 'Báo hỏng máy', icon: 'wrench', run: broken }];
    return <PhoneDock {...props} actions={actions} icons={{ '/tai-khoan': 'users', '/nhat-ky': 'clock' }} tabs={worker ? [{ to: '/cua-toi', label: 'Của tôi', icon: 'person' }] : [{ to: '/', label: 'Hôm nay', icon: 'today' }, { to: '/diem-danh', label: 'Điểm danh', icon: 'helmet' }, { to: '/an-toan', label: 'An toàn', icon: 'shield' }, { to: '/may', label: 'Bãi máy', icon: 'digger' }]} />;
  },
};
export default function Shell({ first }: { first: App }) { return <AppShell first={first} product={congTrinh} />; }
