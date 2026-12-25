// Behind the QR code at the gate. Nobody signs in here: three taps and a photo.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Field, useForm, useToast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import type { App } from '../../shared/types.gen';
import { gate, sendReport } from './api';
import { SiteArt, useAct } from './bits';
import { nothingSeen, SeenFields, type Seen } from './forms';

export default function GatePage({ token, config }: { token: string; config: App }) {
  const { data, error } = useApi(gate(token)); const [toastEl, toast] = useToast(); const { busy, act } = useAct(toast); const { form, change } = useForm<Seen & { reporter: string; phone: string }>({ ...nothingSeen, reporter: '', phone: '' }); const [sent, setSent] = useState('');
  if (error && !data) return <div className="gate"><div className="blank"><Icon name="alert" size={34} /><b>Mã này không dùng được nữa</b><span>Hãy báo trực tiếp cho chỉ huy công trường.</span></div></div>;
  if (!data) return <p className="empty">Đang mở…</p>;
  return <div className="gate"><header><SiteArt kind={data.kind} /><p>{config.brand.name}</p><h1>{data.site}</h1></header>
    {sent ? <div className="gate-sent" role="status"><Icon name="check" size={40} /><h2>Đã gửi, cảm ơn bạn</h2><p>Số phản ánh <b>{sent}</b>. Cán bộ an toàn sẽ xem ngay.</p>{data.phone && <a className="button" href={'tel:' + data.phone.replace(/[^\d+]/g, '')}><Icon name="phone" size={18} />Gọi {data.phone}</a>}<button type="button" className="button" onClick={() => { change({ ...nothingSeen }); setSent(''); }}>Báo chỗ khác</button></div>
      : <form className="form-grid" onSubmit={(e) => { e.preventDefault(); void act(async () => { const r = await sendReport(token, { ...form, site_id: '' }); setSent(r.number); window.scrollTo(0, 0); }); }}><SeenFields form={form} change={change} kinds={data.kinds} toast={toast} most={3} /><Field label="Tên bạn, không bắt buộc"><input value={form.reporter} maxLength={80} autoComplete="name" onChange={(e) => change({ reporter: e.target.value })} /></Field><Field label="Điện thoại, không bắt buộc"><input value={form.phone} inputMode="tel" maxLength={30} autoComplete="tel" onChange={(e) => change({ phone: e.target.value })} /></Field><button className="button primary wide" disabled={busy}>{busy ? 'Đang gửi…' : 'Gửi báo cáo'}</button></form>}{toastEl}</div>;
}
