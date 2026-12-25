// Every form of the building sites. They open over the page they were asked from.
import { useState, type FormEvent, type ReactNode } from 'react';
import { Combo, Field, Modal, MoneyInput, useForm, type PageProps, type Toast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { can } from '../../shared/session';
import type { BreakdownRow, FindingRow, MachineDetail, MachineKind, MachineRow, Method, PaperKind, PersonDetail, PhotoInput, SiteDetail, SiteKind, SiteState, WorkRow } from '../../shared/types.gen';
import * as sites from './api';
import { Choose, Flag, MachineArt, Shots, SiteArt, useAct } from './bits';
import { MACHINES, METHODS, plus, SITE_STATES, SITES, today } from './labels';
import { When } from './When';

/** A dialog with a form: `run` saves it, and it closes when that went well. */
function Sheet({ title, sub, save = 'Lưu', done, run, toast, onClose, children, wide, extra }: { title: string; sub?: ReactNode; save?: string; done: string; run: () => Promise<unknown>; toast: Toast; onClose: () => void; children: ReactNode; wide?: boolean; extra?: ReactNode }) {
  const { busy, act } = useAct(toast);
  return <Modal title={title} sub={sub} wide={wide} onClose={onClose} footer={<>{extra}<button type="button" className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="st-form" disabled={busy}>{busy ? 'Đang lưu…' : save}</button></>}>
    <form id="st-form" className="form-grid" onSubmit={(e: FormEvent) => { e.preventDefault(); void act(run, done, onClose); }}>{children}</form></Modal>;
}
const note = (text: string) => <span className="muted">{text}</span>;
const SuggestList = ({ id, list }: { id: string; list: string[] }) => <datalist id={id}>{list.map((x) => <option key={x} value={x} />)}</datalist>;

// ---------- hazards ----------

export interface Seen { kind: string; place: string; what: string; danger: boolean; photos: PhotoInput[] }
export const nothingSeen: Seen = { kind: '', place: '', what: '', danger: false, photos: [] };
/** What somebody saw: also on the page behind the QR code. */
export function SeenFields({ form, change, kinds, toast, most }: { form: Seen; change: (part: Partial<Seen>) => void; kinds: string[]; toast: Toast; most?: number }) {
  return <><Shots value={form.photos} onChange={(photos) => change({ photos })} toast={toast} most={most} label="Chụp chỗ nguy hiểm" />
    <Field label="Bạn thấy gì?" wide><textarea value={form.what} required rows={2} maxLength={600} placeholder="Ví dụ: mép sàn chưa có lan can" onChange={(e) => change({ what: e.target.value })} /></Field>
    <Field label="Ở chỗ nào?" wide><input value={form.place} maxLength={160} placeholder="Tầng, trục, lý trình…" onChange={(e) => change({ place: e.target.value })} /></Field>
    <Choose label="Loại" options={kinds.map((k) => [k, k])} value={form.kind} onChange={(kind) => change({ kind: kind === form.kind ? '' : kind })} />
    <Flag danger checked={form.danger} onChange={(danger) => change({ danger })}>Nguy hiểm ngay, phải dừng việc ở đó</Flag></>;
}

export function HazardForm({ config, toast, site = '', onClose }: PageProps & { site?: string; onClose: () => void }) {
  const office = can('site|safety|machine'); const { data } = useApi(office ? sites.choices : null); const { form, change } = useForm<Seen & { site_id: string }>({ ...nothingSeen, site_id: site });
  const at = form.site_id || (data?.sites.length === 1 ? data.sites[0]!.id : '');
  return <Sheet title="Báo mối nguy" save="Gửi báo cáo" done="Đã gửi, cán bộ an toàn sẽ xem." toast={toast} onClose={onClose} run={() => sites.reportHazard({ ...form, site_id: at, reporter: '', phone: '' })}>
    {office && <Field label="Công trình" wide><select value={at} required onChange={(e) => change({ site_id: e.target.value })}><option value="">Chọn công trình</option>{data?.sites.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}</select></Field>}
    <SeenFields form={form} change={change} kinds={config.site.hazards} toast={toast} /></Sheet>;
}

export function AssignForm({ row, toast, onClose, again }: { row: FindingRow; toast: Toast; onClose: () => void; again?: boolean }) {
  const { data } = useApi(sites.choices); const { form, set } = useForm({ assignee_id: row.assignee_id, due_day: row.danger ? today() : plus(today(), 1), answer: '' });
  return <Sheet title={again ? 'Yêu cầu làm lại' : 'Giao xử lý'} sub={note(row.what)} save={again ? 'Gửi lại' : 'Giao việc'} done={again ? 'Đã gửi lại để làm tiếp.' : 'Đã giao việc.'} toast={toast} onClose={onClose} run={() => sites.assign(row.id, { ...form, refuse: false })}>
    <div className="field wide"><span>Người xử lý</span><Combo label="Người xử lý" value={form.assignee_id} options={(data?.people ?? []).map((p) => ({ id: p.id, label: p.name, sub: p.note }))} placeholder="Gõ tên" onPick={(id) => set('assignee_id', id)} /></div>
    <When label="Hạn xử lý" value={form.due_day} min={today()} required wide onChange={(v) => set('due_day', v)} />
    <Field label={again ? 'Còn thiếu gì?' : 'Lời nhắn'} wide><textarea rows={2} value={form.answer} maxLength={500} required={again} onChange={(e) => set('answer', e.target.value)} /></Field></Sheet>;
}
export function RefuseForm({ row, toast, onClose }: { row: FindingRow; toast: Toast; onClose: () => void }) {
  const [answer, setAnswer] = useState('');
  return <Sheet title="Không xử lý" sub={note(row.what)} save="Đóng phản ánh" done="Đã đóng phản ánh." toast={toast} onClose={onClose} run={() => sites.assign(row.id, { assignee_id: '', due_day: '', answer, refuse: true })}>
    <Field label="Lý do" wide><textarea rows={2} value={answer} required maxLength={500} autoFocus onChange={(e) => setAnswer(e.target.value)} /></Field></Sheet>;
}
export function FixForm({ row, toast, onClose }: { row: FindingRow; toast: Toast; onClose: () => void }) {
  const { form, set } = useForm({ fix: '', photos: [] as PhotoInput[] });
  return <Sheet title="Báo đã xử lý" sub={note(row.what)} save="Gửi" done="Đã gửi, chờ cán bộ an toàn kiểm tra lại." toast={toast} onClose={onClose} run={() => sites.fix(row.id, form)}>
    <Shots label="Ảnh sau khi xử lý" value={form.photos} onChange={(v) => set('photos', v)} toast={toast} /><Field label="Đã làm gì?" wide><textarea rows={2} value={form.fix} required maxLength={500} onChange={(e) => set('fix', e.target.value)} /></Field></Sheet>;
}

// ---------- machines ----------

export function CheckForm({ m, config, toast, onClose }: PageProps & { m: MachineRow; onClose: () => void }) {
  const list = config.site.checklist; const [bad, setBad] = useState<string[]>(() => m.checked && m.bad ? list.filter((x) => m.bad.includes(x)) : []); const { form, set } = useForm({ hours: String(m.hours), note: '', photos: [] as PhotoInput[] });
  return <Sheet title="Kiểm tra máy đầu ngày" sub={note(m.name)} save={bad.length ? `Lưu, ${bad.length} mục chưa ổn` : 'Máy ổn, bắt đầu ca'} done="Đã ghi kiểm tra máy." toast={toast} onClose={onClose} run={() => sites.checkMachine(m.id, { ...form, bad, day: '' })}>
    <Field label="Đồng hồ giờ máy" wide><input className="big-number" inputMode="decimal" type="number" step="0.1" min="0" required value={form.hours} onChange={(e) => set('hours', e.target.value)} /></Field>
    <ul className="tick-list wide">{list.map((x) => { const off = bad.includes(x); return <li key={x} className={off ? 'off' : ''}><span>{x}</span><button type="button" aria-pressed={!off} onClick={() => setBad(bad.filter((b) => b !== x))}>Ổn</button><button type="button" aria-pressed={off} onClick={() => setBad([...bad.filter((b) => b !== x), x])}>Chưa ổn</button></li>; })}</ul>
    {bad.length > 0 && <><Field label="Ghi rõ" wide><textarea rows={2} value={form.note} maxLength={500} onChange={(e) => set('note', e.target.value)} /></Field><Shots value={form.photos} onChange={(v) => set('photos', v)} toast={toast} /></>}</Sheet>;
}

export function BreakForm({ machines, m, toast, onClose }: { machines?: { id: string; name: string; kind: MachineKind }[]; m?: { id: string; name: string; kind: MachineKind }; toast: Toast; onClose: () => void }) {
  const [id, setId] = useState(m?.id ?? (machines?.length === 1 ? machines[0]!.id : '')); const { form, set } = useForm({ problem: '', stopped: true, photos: [] as PhotoInput[] }); const one = m ?? machines?.find((x) => x.id === id);
  return <Sheet title="Báo hỏng máy" save="Gửi báo hỏng" done="Đã báo hỏng, quản lý thiết bị sẽ xem." toast={toast} onClose={onClose} run={() => sites.breakDown({ ...form, machine_id: id })}>
    {one && <div className="form-pic wide"><MachineArt kind={one.kind} /><b>{one.name}</b></div>}
    {!m && <div className="field wide"><span>Máy nào?</span><Combo label="Máy nào" value={id} options={(machines ?? []).map((x) => ({ id: x.id, label: x.name, sub: MACHINES[x.kind] }))} placeholder="Gõ tên máy" onPick={setId} /></div>}
    <Field label="Máy bị gì?" wide><textarea rows={2} required value={form.problem} maxLength={500} placeholder="Ví dụ: rò dầu ở tay gầu" onChange={(e) => set('problem', e.target.value)} /></Field>
    <Choose<'yes' | 'no'> label="Máy còn chạy được không?" options={[['yes', 'Phải dừng'], ['no', 'Vẫn chạy được']]} value={form.stopped ? 'yes' : 'no'} onChange={(v) => set('stopped', v === 'yes')} />
    <Shots value={form.photos} onChange={(v) => set('photos', v)} toast={toast} /></Sheet>;
}

export function PlanForm({ row, toast, onClose }: { row: BreakdownRow; toast: Toast; onClose: () => void }) {
  const costs = can('cost'); const { form, set } = useForm({ cause: row.cause, method: (row.method || 'own') as Method, vendor: row.vendor, due_day: row.due_day || plus(today(), 1), estimate: row.estimate ?? 0, progress: row.progress, stopped: row.stopped });
  return <Sheet title={row.state === 'waiting' ? 'Lên phương án sửa' : 'Cập nhật tiến độ sửa'} sub={note(`${row.machine}: ${row.problem}`)} done="Đã lưu phương án sửa." toast={toast} onClose={onClose} run={() => sites.planRepair(row.id, { ...form, estimate: costs ? form.estimate : null })}>
    <Field label="Nguyên nhân" wide><textarea rows={2} required value={form.cause} maxLength={500} onChange={(e) => set('cause', e.target.value)} /></Field>
    <Choose label="Cách sửa" options={Object.entries(METHODS) as [Method, string][]} value={form.method} onChange={(v) => set('method', v)} />
    {form.method !== 'own' && <Field label="Bên sửa" wide><input value={form.vendor} maxLength={160} onChange={(e) => set('vendor', e.target.value)} /></Field>}
    <When label="Hẹn xong" value={form.due_day} required wide={!costs} onChange={(v) => set('due_day', v)} />
    {costs && <Field label="Chi phí dự kiến (₫)"><MoneyInput value={form.estimate} onChange={(v) => set('estimate', v)} /></Field>}
    <Choose label="Đã sửa được" options={[['0', 'Chưa bắt đầu'], ['25', '25%'], ['50', '50%'], ['75', '75%']]} value={String(form.progress)} onChange={(v) => set('progress', Number(v))} />
    <Flag checked={form.stopped} onChange={(v) => set('stopped', v)}>Máy phải dừng trong lúc chờ sửa</Flag></Sheet>;
}
export function MendedForm({ row, toast, onClose }: { row: BreakdownRow; toast: Toast; onClose: () => void }) {
  const costs = can('cost'); const { form, set } = useForm({ cost: row.estimate ?? 0, result: '', photos: [] as PhotoInput[] });
  return <Sheet title="Sửa xong" sub={note(`${row.machine}: ${row.problem}`)} save="Máy chạy lại" done="Máy đã chạy lại." toast={toast} onClose={onClose} run={() => sites.finishRepair(row.id, { ...form, cost: costs ? form.cost : null })}>
    {costs && <Field label="Chi phí thật (₫)" wide><MoneyInput value={form.cost} onChange={(v) => set('cost', v)} /></Field>}
    <Field label="Đã làm gì?" wide><textarea rows={2} value={form.result} maxLength={500} onChange={(e) => set('result', e.target.value)} /></Field><Shots label="Ảnh sau khi sửa" value={form.photos} onChange={(v) => set('photos', v)} toast={toast} /></Sheet>;
}

const KINDS = Object.entries(MACHINES) as [MachineKind, string][];
export function MachineForm({ m, toast, onClose }: { m?: MachineDetail; toast: Toast; onClose: () => void }) {
  const { data } = useApi(sites.choices); const { form, set, change } = useForm({ name: m?.name ?? MACHINES.excavator, kind: m?.kind ?? 'excavator' as MachineKind, model: m?.model ?? '', plate: m?.plate ?? '', owner: m?.owner ?? '', rented_until: m?.rented_until ?? '', site_id: m?.site_id ?? '', hours: String(m?.hours ?? 0), service_every: String(m?.service_every ?? 250), serviced_at: String(m?.serviced_at ?? 0), operator_ids: m?.operators.map((o) => o.id) ?? [], note: m?.note ?? '', active: m?.active ?? true });
  const [rented, setRented] = useState(Boolean(m?.owner)); const crew = form.operator_ids; const names = new Map([...(m?.operators ?? []), ...(data?.people ?? [])].map((p) => [p.id, p.name]));
  return <Sheet title={m ? 'Sửa hồ sơ máy' : 'Thêm máy'} wide done="Đã lưu hồ sơ máy." toast={toast} onClose={onClose} run={() => sites.saveMachine(m?.id, { ...form, owner: rented ? form.owner : '', rented_until: rented ? form.rented_until : '' })}>
    <div className="field wide"><span>Loại máy</span><div className="kind-grid" role="group" aria-label="Loại máy">{KINDS.map(([k, l]) => <button key={k} type="button" aria-pressed={form.kind === k} onClick={() => change({ kind: k, ...((!form.name || KINDS.some(([, x]) => x === form.name)) && { name: l }) })}><MachineArt kind={k} />{l}</button>)}</div></div>
    <Field label="Tên máy"><input value={form.name} required maxLength={120} onChange={(e) => set('name', e.target.value)} /></Field><Field label="Biển số, số khung"><input value={form.plate} maxLength={40} onChange={(e) => set('plate', e.target.value)} /></Field>
    <Field label="Đời máy, công suất"><input value={form.model} maxLength={80} onChange={(e) => set('model', e.target.value)} /></Field><Field label="Đang ở"><select value={form.site_id} disabled={!form.active} onChange={(e) => set('site_id', e.target.value)}><option value="">Bãi công ty</option>{data?.sites.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}</select></Field>
    <Choose<'own' | 'rent'> label="Của ai?" options={[['own', 'Máy công ty'], ['rent', 'Máy thuê']]} value={rented ? 'rent' : 'own'} onChange={(v) => setRented(v === 'rent')} />
    {rented && <><Field label="Bên cho thuê"><input value={form.owner} required maxLength={120} onChange={(e) => set('owner', e.target.value)} /></Field><When label="Thuê đến" value={form.rented_until} onChange={(v) => set('rented_until', v)} /></>}
    <Field label="Giờ máy hiện tại"><input type="number" min="0" step="0.1" value={form.hours} onChange={(e) => set('hours', e.target.value)} /></Field><Field label="Bảo dưỡng mỗi (giờ máy)" hint="0 là không nhắc"><input type="number" min="0" value={form.service_every} onChange={(e) => set('service_every', e.target.value)} /></Field>
    <Field label="Bảo dưỡng lần cuối lúc (giờ máy)" wide><input type="number" min="0" step="0.1" value={form.serviced_at} onChange={(e) => set('serviced_at', e.target.value)} /></Field>
    <div className="field wide"><span>Thợ vận hành, tối đa 4 người</span>{crew.length > 0 && <div className="words">{crew.map((id) => <span key={id}>{names.get(id)}<button type="button" aria-label={'Bỏ ' + names.get(id)} onClick={() => set('operator_ids', crew.filter((x) => x !== id))}>×</button></span>)}</div>}{crew.length < 4 && <Combo label="Thêm thợ vận hành" value="" placeholder="Gõ tên để thêm" options={(data?.people ?? []).filter((p) => !crew.includes(p.id)).map((p) => ({ id: p.id, label: p.name, sub: p.note }))} onPick={(id) => set('operator_ids', [...crew, id])} />}</div>
    <Field label="Ghi chú" wide><textarea rows={2} value={form.note} maxLength={500} onChange={(e) => set('note', e.target.value)} /></Field>
    {m && <Flag checked={form.active} onChange={(v) => set('active', v)}>Còn sử dụng</Flag>}</Sheet>;
}
export function ServiceForm({ m, toast, onClose }: { m: MachineRow; toast: Toast; onClose: () => void }) {
  const [at, setAt] = useState(String(m.hours));
  return <Sheet title="Đã bảo dưỡng" sub={note(m.name)} done="Đã ghi bảo dưỡng." toast={toast} onClose={onClose} run={() => sites.serviced(m.id, at)}><Field label="Đồng hồ lúc bảo dưỡng (giờ máy)" wide><input className="big-number" type="number" min="0" step="0.1" required value={at} onChange={(e) => setAt(e.target.value)} /></Field></Sheet>;
}

// ---------- people, papers and moves ----------

export function PersonForm({ p, config, toast, site = '', onClose }: PageProps & { p?: PersonDetail; site?: string; onClose: () => void }) {
  const { data } = useApi(sites.choices); const { form, set } = useForm({ name: p?.name ?? '', citizen_id: p?.citizen_id ?? '', phone: p?.phone ?? '', trade: p?.trade ?? '', company: p?.company ?? '', site_id: p?.site_id ?? site, user_id: p?.user_id ?? '', start_day: p?.start_day ?? today(), end_day: p?.end_day ?? '', note: p?.note ?? '' });
  return <Sheet title={p ? 'Sửa hồ sơ' : 'Thêm người'} done="Đã lưu hồ sơ." toast={toast} onClose={onClose} run={() => sites.savePerson(p?.id, form)}>
    <Field label="Họ tên"><input value={form.name} required maxLength={120} autoFocus={!p} onChange={(e) => set('name', e.target.value)} /></Field><Field label="Số CCCD" hint={p ? undefined : 'Người cũ quay lại sẽ dùng tiếp hồ sơ cũ'}><input value={form.citizen_id} required inputMode="numeric" maxLength={16} onChange={(e) => set('citizen_id', e.target.value)} /></Field>
    <Field label="Nghề, chức danh"><input value={form.trade} list="st-trades" maxLength={80} onChange={(e) => set('trade', e.target.value)} /></Field><Field label="Điện thoại"><input value={form.phone} inputMode="tel" maxLength={30} onChange={(e) => set('phone', e.target.value)} /></Field>
    <Field label="Tổ đội, nhà thầu phụ" hint="Bỏ trống nếu là người của công ty"><input value={form.company} list="st-companies" maxLength={120} onChange={(e) => set('company', e.target.value)} /></Field><Field label="Công trình"><select value={form.site_id} onChange={(e) => set('site_id', e.target.value)}><option value="">Chưa phân công</option>{data?.sites.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}</select></Field>
    <When label="Vào làm" value={form.start_day} required onChange={(v) => set('start_day', v)} />{p ? <When label="Ngày làm cuối" value={form.end_day} empty="Đang làm" onChange={(v) => set('end_day', v)} /> : <div />}
    <Field label="Tài khoản đăng nhập" wide><select value={form.user_id} onChange={(e) => set('user_id', e.target.value)}><option value="">Không có</option>{data?.accounts.filter((a) => a.active || a.id === form.user_id).map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}</select></Field>
    <Field label="Ghi chú" wide><textarea rows={2} value={form.note} maxLength={500} onChange={(e) => set('note', e.target.value)} /></Field>
    <SuggestList id="st-trades" list={config.site.trades} /><SuggestList id="st-companies" list={data?.companies ?? []} /></Sheet>;
}

export function PaperForm({ of, owner, name, kinds, kind = '', toast, onClose }: { of: 'people' | 'machine'; owner: string; name: string; kinds: PaperKind[]; kind?: string; toast: Toast; onClose: () => void }) {
  const { form, set } = useForm({ kind: kind || kinds[0]?.id || '', number: '', issued: today(), expires: plus(today(), 365) });
  return <Sheet title="Thêm giấy tờ" sub={note(name)} done="Đã lưu giấy tờ." toast={toast} onClose={onClose} run={() => sites.savePaper(of, { ...form, owner_id: owner })}>
    <Choose label="Loại giấy" options={kinds.map((k) => [k.id, k.label])} value={form.kind} onChange={(v) => set('kind', v)} />
    <Field label="Số giấy" wide><input value={form.number} maxLength={80} onChange={(e) => set('number', e.target.value)} /></Field>
    <When label="Ngày cấp" value={form.issued} max={today()} required onChange={(v) => set('issued', v)} /><When label="Hết hạn" value={form.expires} empty="Không thời hạn" min={plus(form.issued, 1)} onChange={(v) => set('expires', v)} /></Sheet>;
}

export function MoveForm({ people = [], machines = [], from, title, toast, onClose, onMoved }: { people?: string[]; machines?: string[]; from: string; title: string; toast: Toast; onClose: () => void; onMoved?: () => void }) {
  const { data } = useApi(sites.choices); const { form, set } = useForm({ site_id: '', day: today() }); const [picked, setPicked] = useState(false); const to = [{ id: '', name: machines.length ? 'Bãi công ty' : 'Chưa phân công' }, ...(data?.sites ?? [])].filter((s) => s.id !== from);
  return <Sheet title="Điều đi" sub={note(title)} save="Điều đi" done="Đã điều đi." toast={toast} onClose={onClose} run={async () => { if (!picked) throw Error('Chọn nơi đến.'); await sites.move({ ...form, person_ids: people, machine_ids: machines }); onMoved?.(); }}>
    <Choose label="Nơi đến" options={to.map((s) => [s.id, s.name])} value={picked ? form.site_id : '-'} onChange={(v) => { setPicked(true); set('site_id', v); }} /><When label="Từ ngày" value={form.day} max={today()} required wide onChange={(v) => set('day', v)} /></Sheet>;
}

// ---------- sites ----------

const SITE_KINDS = Object.entries(SITES) as [SiteKind, string][];
export function SiteForm({ s, toast, onClose, onSaved }: { s?: SiteDetail; toast: Toast; onClose: () => void; onSaved?: (id: string) => void }) {
  const { data } = useApi(sites.choices); const { form, set } = useForm({ name: s?.name ?? '', kind: s?.kind ?? 'tower' as SiteKind, address: s?.address ?? '', client: s?.client ?? '', start_day: s?.start_day ?? today(), due_day: s?.due_day ?? '', manager_id: s?.manager_id ?? '', state: s?.state ?? 'running' as SiteState });
  return <Sheet title={s ? 'Sửa công trình' : 'Thêm công trình'} wide done="Đã lưu công trình." toast={toast} onClose={onClose} run={async () => { const { id } = await sites.saveSite(s?.id, form); onSaved?.(id); }}>
    <div className="field wide"><span>Loại công trình</span><div className="kind-grid sites" role="group" aria-label="Loại công trình">{SITE_KINDS.map(([k, l]) => <button key={k} type="button" aria-pressed={form.kind === k} onClick={() => set('kind', k)}><SiteArt kind={k} />{l}</button>)}</div></div>
    <Field label="Tên công trình" wide><input value={form.name} required maxLength={160} onChange={(e) => set('name', e.target.value)} /></Field>
    <Field label="Địa chỉ" wide><input value={form.address} maxLength={240} onChange={(e) => set('address', e.target.value)} /></Field>
    <Field label="Chủ đầu tư"><input value={form.client} maxLength={160} onChange={(e) => set('client', e.target.value)} /></Field><div className="field"><span>Chỉ huy trưởng</span><Combo label="Chỉ huy trưởng" value={form.manager_id} placeholder="Gõ tên" options={(data?.people ?? []).map((p) => ({ id: p.id, label: p.name, sub: p.note }))} onPick={(id) => set('manager_id', id)} /></div>
    <When label="Khởi công" value={form.start_day} required onChange={(v) => set('start_day', v)} /><When label="Phải xong" value={form.due_day} min={plus(form.start_day, 1)} onChange={(v) => set('due_day', v)} />
    {s && <Choose label="Tình trạng" options={Object.entries(SITE_STATES) as [SiteState, string][]} value={form.state} onChange={(v) => set('state', v)} />}</Sheet>;
}

export function WorkForm({ site, w, config, toast, onClose }: PageProps & { site: string; w?: WorkRow; onClose: () => void }) {
  const { form, set } = useForm({ name: w?.name ?? '', unit: w?.unit ?? config.site.units[0] ?? 'm³', planned: String(w?.planned ?? ''), weight: String(w?.weight ?? 10) }); const { act } = useAct(toast);
  return <Sheet title={w ? 'Sửa hạng mục' : 'Thêm hạng mục'} done="Đã lưu hạng mục." toast={toast} onClose={onClose} run={() => sites.saveWork(w?.id, { ...form, site_id: site })} extra={w && w.done === 0 && <button type="button" className="button danger" onClick={() => void act(() => sites.removeWork(w.id), 'Đã xóa hạng mục.', onClose)}>Xóa</button>}>
    <Field label="Tên hạng mục" wide><input value={form.name} required maxLength={160} autoFocus onChange={(e) => set('name', e.target.value)} /></Field>
    <Field label="Khối lượng phải làm"><input type="number" min="0" step="any" required value={form.planned} onChange={(e) => set('planned', e.target.value)} /></Field><Field label="Đơn vị"><input value={form.unit} required list="st-units" maxLength={20} onChange={(e) => set('unit', e.target.value)} /></Field>
    <Field label="Tỷ trọng" wide hint="Phần của hạng mục trong tiến độ chung, thường theo giá trị hợp đồng"><input type="number" min="0" step="any" required value={form.weight} onChange={(e) => set('weight', e.target.value)} /></Field><SuggestList id="st-units" list={config.site.units} /></Sheet>;
}
