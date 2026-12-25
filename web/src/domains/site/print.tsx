// What is put on paper: the poster at the gate with the code for reporting a hazard.
import qrcode from 'qrcode-generator';
import { useMemo } from 'react';
import { BASE } from '../../shared/site';

export function Code({ text }: { text: string }) {
  const [path, size] = useMemo(() => { const q = qrcode(0, 'M'); q.addData(text); q.make(); const n = q.getModuleCount(); let d = ''; for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (q.isDark(y, x)) d += `M${x} ${y}h1v1h-1z`; return [d, n] as const; }, [text]);
  return <svg className="qr" viewBox={`-2 -2 ${size + 4} ${size + 4}`} role="img" aria-label="Mã QR"><path d={path} /></svg>;
}
export const reportLink = (token: string) => `${window.location.origin}${BASE}/bao/${token}`;
export const Poster = ({ name, company, token }: { name: string; company: string; token: string }) => <div className="poster on-paper"><p>{company}</p><h2>Thấy chỗ nguy hiểm?</h2><b>Quét mã, chụp ảnh, gửi ngay</b><Code text={reportLink(token)} /><strong>{name}</strong><small>Không cần tài khoản. Ai cũng gửi được.</small><a className="screen-only" href={reportLink(token)} target="_blank" rel="noreferrer">Mở thử trang báo mối nguy</a></div>;
