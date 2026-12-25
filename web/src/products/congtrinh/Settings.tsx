import Rules from '../../domains/site/Rules';
import { Section } from '../../domains/access/Section';
import { Field, PageHead } from '../../kit/ui';
import { asset } from '../../shared/site';
import type { RouteProps } from '../common/sections';
import { Backups, logoFile, SampleData } from '../common/Settings';

const COLOURS = [['#0b6475', 'Xanh cổ vịt'], ['#1d5fb8', 'Xanh biển'], ['#1f6b4a', 'Xanh lá đậm'], ['#a4540f', 'Cam đất'], ['#8a2f3c', 'Đỏ gạch'], ['#374a5e', 'Xám thép']] as const;
export default function Settings({ config, toast, reloadConfig }: RouteProps) {
  const common = { config, toast, onSaved: reloadConfig };
  return <><PageHead title="Cấu hình" /><div className="settings">
    <Section title="Doanh nghiệp" keys={['brand', 'layout', 'company']} {...common}>{(f, set, sub) => <>
      <div className="wide logo-field">{f.brand.logo && <img src={asset(f.brand.logo)} alt="Logo" />}<label className="button">{f.brand.logo ? 'Đổi logo' : 'Chọn logo'}<input type="file" className="sr-only" accept="image/png,image/jpeg,image/webp,image/svg+xml" onChange={async (e) => { const file = e.target.files?.[0]; if (!file) return; try { sub('brand', { logo: await logoFile(file) }); } catch { toast('Không đọc được ảnh này.', 'error'); } }} /></label></div>
      <Field label="Tên hiện trên phần mềm" wide><input value={f.brand.name} maxLength={60} onChange={(e) => sub('brand', { name: e.target.value })} /></Field>
      <div className="field wide"><span>Màu chính</span><div className="swatches">{COLOURS.map(([c, name]) => <button key={c} type="button" style={{ background: c }} aria-label={name} title={name} aria-pressed={f.brand.accent.toLowerCase() === c} onClick={() => sub('brand', { accent: c })} />)}<input type="color" aria-label="Màu khác" value={f.brand.accent} onChange={(e) => sub('brand', { accent: e.target.value })} /></div></div>
      <Field label="Vị trí menu trên máy tính" wide><select value={f.layout} onChange={(e) => set('layout', e.target.value)}><option value="side">Menu bên trái</option><option value="top">Menu ngang phía trên</option></select></Field>
      <Field label="Tên công ty in trên giấy" wide><input value={f.company.name} maxLength={160} onChange={(e) => sub('company', { name: e.target.value })} /></Field><Field label="Địa chỉ" wide><input value={f.company.address} maxLength={300} onChange={(e) => sub('company', { address: e.target.value })} /></Field><Field label="Điện thoại an toàn" hint="Hiện cho người quét mã báo mối nguy"><input value={f.company.phone} maxLength={40} onChange={(e) => sub('company', { phone: e.target.value })} /></Field></>}</Section>
    <Rules {...common} />{config.backups && config.user?.role === 'owner' && <Backups toast={toast} />}{config.demo.enabled && <SampleData config={config} toast={toast} reloadConfig={reloadConfig} />}</div></>;
}
