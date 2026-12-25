// The page behind the QR code of a site, without the rest of the app.
import '@fontsource/be-vietnam-pro/400.css';
import '@fontsource/be-vietnam-pro/500.css';
import '@fontsource/be-vietnam-pro/600.css';
import '@fontsource/be-vietnam-pro/700.css';
import '../../kit/css/styles.css';
import '../../kit/css/sales.css';
import '../../kit/css/forms.css';
import '../../kit/css/motion.css';
import './look.css';
import './pages.css';
import GatePage from '../../domains/site/GatePage';
import { setDrawings } from '../../kit/icons';
import { BASE } from '../../shared/site';
import type { App } from '../../shared/types.gen';
import { DRAWINGS } from './drawings';

setDrawings(DRAWINGS);
export default function Gate({ first }: { first: App }) {
  document.documentElement.style.setProperty('--accent', first.brand.accent); document.title = 'Báo mối nguy'; const token = decodeURIComponent(window.location.pathname.slice(BASE.length).split('/')[2] ?? '');
  return <GatePage token={token} config={first} />;
}
