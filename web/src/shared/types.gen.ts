// Made by "make types" from the Go code. Do not edit.

/** A number as a form sends it: typed text, a number or nothing. */
export type NumberInput = number | string | null;

export type AuthMode = 'open' | 'password' | 'own' | 'host' | 'demo';

export type SiteKind = 'tower' | 'pit' | 'bridge' | 'factory' | 'road' | 'house';

export type SiteState = 'running' | 'paused' | 'done';

export type MachineKind = 'excavator' | 'drill' | 'grab' | 'crawler' | 'tower' | 'dozer' | 'loader' | 'roller' | 'dump' | 'mixer' | 'pump' | 'generator';

export type PaperState = 'valid' | 'soon' | 'expired' | 'missing';

export type RepairState = 'waiting' | 'repairing' | 'done';

export type Method = 'own' | 'mechanic' | 'workshop';

export type FindingState = 'new' | 'fixing' | 'fixed' | 'closed' | 'refused';

export type MachineState = 'broken' | 'limping' | 'lacks' | 'ready' | 'parked';

export type TodoKind = 'finding' | 'late' | 'verify' | 'repair' | 'roll' | 'diary' | 'person_paper' | 'machine_paper' | 'service' | 'rent' | 'behind';

export interface App {
  modules: string[];
  accounts: boolean;
  brand: Brand;
  labels: Labels;
  currency: Currency;
  quantityDecimals: number;
  utcOffsetMinutes: number;
  units: string[];
  numbering: Record<string, string>;
  issueReasons: Option[];
  paymentMethods: string[];
  itemFields: Option[];
  allowNegativeStock: boolean;
  company: Company;
  site: Site;
  layout: string;
  customerGroups: Group[];
  walkInCustomer: string;
  categoryIcons: Record<string, string>;
  salespeople: string[];
  channels: string[];
  returnReasons: string[];
  failedDeliveryReason: string;
  carriers: string[];
  priceRounding: number;
  taxRates: number[];
  defaultTaxRate: number;
  defaultTermDays: number;
  quoteValidDays: number;
  quoteTerms: string;
  creditLimit: string;
  showProfit: boolean;
  warehousePages: boolean;
  saleIssueReason: string;
  transferMethod: string;
  transfer: Transfer;
  shifts: string;
  salesPages: boolean;
  pos: boolean;
  pipeline: Stage[];
  sources: string[];
  lostReasons: string[];
  outcomes: string[];
  tags: string[];
  sleepDays: number;
  carePlans: CarePlan[];
  templates: Template[];
  intake: Intake;
  vehicleTypes: VehicleType[];
  makes: Make[];
  bays: string[];
  technicians: string[];
  advisers: string[];
  commission: number;
  origins: string[];
  repairIssueReason: string;
  remindDays: number;
  openFrom: number;
  openTo: number;
  deliverTerms: string;
  booking: Booking;
  demo: DemoFlags;
  roles: Option[];
  auth: Auth;
  user: Person | null;
  backups: boolean;
  staff: string[];
  people: Carer[];
  seesAll: boolean;
  version: string;
}

export interface IDReply {
  id: string;
}

export interface DoneReply {
  ok: boolean;
}

export interface ErrorReply {
  error: string;
  need?: string;
  twin?: string;
}

export interface UserInput {
  username?: string;
  name?: string;
  role?: string;
  active?: boolean;
  password?: string;
}

export interface UsersView {
  roles: Role[];
  permissions: Option[];
  users: AccessUser[];
}

export interface RolesInput {
  roles: RoleInput[];
}

export interface AuditView {
  rows: AccessEntry[];
  count: number;
  users: string[];
}

export interface SetupInput {
  code: string;
  shop: string;
  name: string;
  username: string;
  password: string;
}

export interface SiteInput {
  name: string;
  kind: SiteKind;
  address: string;
  client: string;
  start_day: string;
  due_day: string;
  manager_id: string;
  state: SiteState;
}

export interface WorkInput {
  site_id: string;
  name: string;
  unit: string;
  planned: NumberInput;
  weight: NumberInput;
}

export interface PersonInput {
  name: string;
  citizen_id: string;
  phone: string;
  trade: string;
  company: string;
  site_id: string;
  user_id: string;
  start_day: string;
  end_day: string;
  note: string;
}

export interface MoveInput {
  person_ids: string[];
  machine_ids: string[];
  site_id: string;
  day: string;
}

export interface PaperInput {
  owner_id: string;
  kind: string;
  number: string;
  issued: string;
  expires: string;
}

export interface MachineInput {
  name: string;
  kind: MachineKind;
  model: string;
  plate: string;
  owner: string;
  rented_until: string;
  site_id: string;
  hours: NumberInput;
  service_every: NumberInput;
  serviced_at: NumberInput;
  operator_ids: string[];
  note: string;
  active: boolean;
}

export interface ServiceInput {
  hours: NumberInput;
}

export interface CheckInput {
  day: string;
  hours: NumberInput;
  bad: string[];
  note: string;
  photos: PhotoInput[];
}

export interface BreakdownInput {
  machine_id: string;
  problem: string;
  stopped: boolean;
  photos: PhotoInput[];
}

export interface RepairInput {
  cause: string;
  method: Method;
  vendor: string;
  due_day: string;
  estimate: NumberInput | null;
  progress: number;
  stopped: boolean;
}

export interface RepairedInput {
  cost: NumberInput | null;
  result: string;
  photos: PhotoInput[];
}

export interface FindingInput {
  site_id: string;
  kind: string;
  place: string;
  what: string;
  danger: boolean;
  reporter: string;
  phone: string;
  photos: PhotoInput[];
}

export interface AssignInput {
  assignee_id: string;
  due_day: string;
  answer: string;
  refuse: boolean;
}

export interface FixInput {
  fix: string;
  photos: PhotoInput[];
}

export interface RollInput {
  site_id: string;
  day: string;
  topic: string;
  people: PresenceInput[];
}

export interface DiaryInput {
  site_id: string;
  day: string;
  weather: string;
  body: string;
  trouble: string;
  lines: DiaryLineInput[];
  photos: PhotoInput[];
  drop_photo_ids: string[];
}

export interface Home {
  today: string;
  sites: SiteRow[];
  todos: Todo[];
  people: number;
  here: number;
  called: number;
  running: number;
  machines: number;
  working: number;
  standing: number;
  open: number;
  late: number;
  safe_hours: number;
  safe_since: string;
}

export interface Lists {
  sites: Ref[];
  people: Ref[];
  accounts: Account[];
  companies: string[];
}

export interface SiteList {
  rows: SiteRow[];
}

export interface SiteDetail {
  id: string;
  code: string;
  name: string;
  kind: SiteKind;
  address: string;
  client: string;
  start_day: string;
  due_day: string;
  manager_id: string;
  state: SiteState;
  token: string;
  created_at: string;
  manager: string;
  phone: string;
  progress: number;
  expected: number;
  behind: boolean;
  people: number;
  here: number;
  called: boolean;
  written: boolean;
  findings: number;
  danger: number;
  machines: MachineBrief[];
  today: string;
  works: WorkRow[];
  crew: PersonRow[];
  fleet: MachineRow[];
  hazards: FindingRow[];
  days: DayCount[];
  topic: string;
  safe_hours: number;
  pictures: Photo[];
  diary: Diary[];
}

export interface PersonList {
  rows: PersonRow[];
}

export interface PersonDetail {
  id: string;
  code: string;
  name: string;
  citizen_id: string;
  phone: string;
  trade: string;
  company: string;
  site_id: string;
  user_id: string;
  start_day: string;
  end_day: string;
  note: string;
  created_at: string;
  site_name: string;
  gone: boolean;
  lacking: string[];
  soon: string[];
  machines: Ref[];
  here: boolean | null;
  papers: Checked[];
  stays: Stay[];
  days: Presence[];
  account: string;
}

export interface MachineList {
  rows: MachineRow[];
}

export interface MachineDetail {
  id: string;
  code: string;
  name: string;
  kind: MachineKind;
  model: string;
  plate: string;
  owner: string;
  rented_until: string;
  site_id: string;
  hours: number;
  service_every: number;
  serviced_at: number;
  note: string;
  active: boolean;
  created_at: string;
  site_name: string;
  state: MachineState;
  lacking: string[];
  soon: string[];
  operators: Ref[];
  checked: boolean;
  bad: string;
  service_in: number | null;
  breakdown: Breakdown | null;
  papers: Checked[];
  stays: Stay[];
  checks: MachineCheck[];
  repairs: BreakdownRow[];
}

export interface FindingList {
  rows: FindingRow[];
}

export interface BreakdownList {
  rows: BreakdownRow[];
}

export interface RollView {
  day: string;
  today: string;
  site_id: string;
  sites: Ref[];
  topic: string;
  topic_by: string;
  rows: RollRow[];
  day_hours: number;
}

export interface DiaryView {
  day: string;
  today: string;
  site_id: string;
  site: SiteRow | null;
  sites: Ref[];
  entry: Diary | null;
  works: DiaryWork[];
  photos: Photo[];
  people: Count[];
  machines: Count[];
  topic: string;
  hazards: FindingRow[];
  written: string[];
}

export interface Report {
  month: string;
  rows: ReportRow[];
  total: ReportRow;
  hours: DayHours[];
  safe_hours: number;
  safe_since: string;
}

export interface Mine {
  today: string;
  me: PersonRow | null;
  papers: Checked[];
  machines: MachineRow[];
  tasks: FindingRow[];
  reported: FindingRow[];
  topic: string;
  day: Presence | null;
  days: Presence[];
  sites: Ref[];
}

export interface Gate {
  site: string;
  kind: SiteKind;
  kinds: string[];
  phone: string;
}

export interface SentReply {
  number: string;
}

export interface BackupCopy {
  name: string;
  size: number;
  at: string;
}

export interface Brand {
  name: string;
  tagline: string;
  accent: string;
  logo: string;
}

export interface Labels {
  item: string;
  itemShort: string;
  warehouse: string;
  supplier: string;
  customer: string;
  quote: string;
  order: string;
  invoice: string;
  return: string;
  shipment: string;
  priceBook: string;
  fee: string;
  deal: string;
  task: string;
  job: string;
}

export interface Currency {
  code: string;
  symbol: string;
  decimals: number;
}

export interface Option {
  id: string;
  label: string;
}

export interface Company {
  name: string;
  address: string;
  phone: string;
  taxCode: string;
  bank: string;
}

export interface Site {
  trades: string[];
  units: string[];
  weathers: string[];
  hazards: string[];
  topics: string[];
  checklist: string[];
  personPapers: PaperKind[];
  machinePapers: PaperKind[];
  dayHours: number;
  warnDays: number;
  slack: number;
}

export interface Group {
  id: string;
  label: string;
  discount: number;
}

export interface Transfer {
  bin: string;
  account: string;
  name: string;
}

export interface Stage {
  id: string;
  label: string;
  chance: number;
  days: number;
  auto: string;
}

export interface CarePlan {
  id: string;
  label: string;
  when: string;
  steps: CareStep[];
}

export interface Template {
  id: string;
  label: string;
  body: string;
}

export interface Intake {
  assign: string;
  callMinutes: number;
  source: string;
}

export interface VehicleType {
  id: string;
  label: string;
  next_km: number;
  next_months: number;
}

export interface Make {
  type: string;
  name: string;
  models: string[];
}

export interface Booking {
  on: boolean;
  days: number;
  notice: number;
  atOnce: number;
  closed: number[];
  note: string;
}

export interface DemoFlags {
  enabled: boolean;
  local: boolean;
}

export interface Auth {
  mode: AuthMode;
  signedIn: boolean;
  setup: boolean;
}

export interface Person {
  id: string;
  name: string;
  username: string;
  role: string;
  can: string[];
  maxDiscount: number;
}

export interface Carer {
  id: string;
  name: string;
  role: string;
}

export interface Role {
  id: string;
  label: string;
  can: string[];
  maxDiscount: number;
}

export interface AccessUser {
  id: string;
  username: string;
  name: string;
  role: string;
  active: boolean;
  created_at: string;
  last_login: string | null;
}

export interface RoleInput {
  id: string;
  label: string;
  can: string[];
  maxDiscount: NumberInput;
}

export interface AccessEntry {
  id: number;
  at: string;
  user_id: string;
  user_name: string;
  action: string;
  event: string;
  target: string;
  detail: string;
  approved_by: string;
}

export interface PhotoInput {
  thumb: string;
  image: string;
}

export interface PresenceInput {
  person_id: string;
  here: boolean;
  hours: NumberInput;
  lost: NumberInput;
  briefed: boolean;
  reason: string;
}

export interface DiaryLineInput {
  work_id: string;
  quantity: NumberInput;
}

export interface SiteRow {
  id: string;
  code: string;
  name: string;
  kind: SiteKind;
  address: string;
  client: string;
  start_day: string;
  due_day: string;
  manager_id: string;
  state: SiteState;
  token: string;
  created_at: string;
  manager: string;
  phone: string;
  progress: number;
  expected: number;
  behind: boolean;
  people: number;
  here: number;
  called: boolean;
  written: boolean;
  findings: number;
  danger: number;
  machines: MachineBrief[];
}

export interface Todo {
  kind: TodoKind;
  id: string;
  title: string;
  note: string;
  site: string;
  urgent: boolean;
  thumb: string;
  shape: MachineKind;
  count: number;
}

export interface Ref {
  id: string;
  name: string;
  note: string;
}

export interface Account {
  id: string;
  name: string;
  active: boolean;
}

export interface MachineBrief {
  id: string;
  kind: MachineKind;
  name: string;
  code: string;
  state: MachineState;
}

export interface WorkRow {
  id: string;
  site_id: string;
  name: string;
  unit: string;
  planned: number;
  weight: number;
  position: number;
  done: number;
  share: number;
  today: number;
}

export interface PersonRow {
  id: string;
  code: string;
  name: string;
  citizen_id: string;
  phone: string;
  trade: string;
  company: string;
  site_id: string;
  user_id: string;
  start_day: string;
  end_day: string;
  note: string;
  created_at: string;
  site_name: string;
  gone: boolean;
  lacking: string[];
  soon: string[];
  machines: Ref[];
  here: boolean | null;
}

export interface MachineRow {
  id: string;
  code: string;
  name: string;
  kind: MachineKind;
  model: string;
  plate: string;
  owner: string;
  rented_until: string;
  site_id: string;
  hours: number;
  service_every: number;
  serviced_at: number;
  note: string;
  active: boolean;
  created_at: string;
  site_name: string;
  state: MachineState;
  lacking: string[];
  soon: string[];
  operators: Ref[];
  checked: boolean;
  bad: string;
  service_in: number | null;
  breakdown: Breakdown | null;
}

export interface FindingRow {
  id: string;
  number: string;
  site_id: string;
  kind: string;
  place: string;
  what: string;
  danger: boolean;
  reporter: string;
  phone: string;
  by_link: boolean;
  state: FindingState;
  assignee_id: string;
  due_day: string;
  fix: string;
  fixed_by: string;
  fixed_at: string;
  answer: string;
  closed_by: string;
  closed_at: string;
  created_at: string;
  site_name: string;
  assignee: string;
  late: boolean;
  photos: Photo[];
}

export interface DayCount {
  day: string;
  here: number;
  all: number;
}

export interface Photo {
  id: string;
  owner_id: string;
  role: string;
  thumb: string;
  image: string;
}

export interface Diary {
  id: string;
  site_id: string;
  day: string;
  weather: string;
  body: string;
  trouble: string;
  by: string;
  at: string;
}

export interface Checked {
  kind: string;
  label: string;
  required: boolean;
  state: PaperState;
  paper: Paper | null;
}

export interface Stay {
  site_name: string;
  day: string;
  until: string;
  by: string;
}

export interface Presence {
  day: string;
  person_id: string;
  site_id: string;
  here: boolean;
  hours: number;
  lost: number;
  briefed: boolean;
  reason: string;
  by: string;
}

export interface Breakdown {
  id: string;
  number: string;
  machine_id: string;
  site_id: string;
  problem: string;
  stopped: boolean;
  reported_by: string;
  reported_at: string;
  state: RepairState;
  cause: string;
  method: Method;
  vendor: string;
  due_day: string;
  estimate: number;
  progress: number;
  done_at: string;
  cost: number;
  result: string;
}

export interface MachineCheck {
  id: string;
  machine_id: string;
  site_id: string;
  day: string;
  hours: number;
  bad: string;
  note: string;
  by: string;
  at: string;
}

export interface BreakdownRow {
  id: string;
  number: string;
  machine_id: string;
  site_id: string;
  problem: string;
  stopped: boolean;
  reported_by: string;
  reported_at: string;
  state: RepairState;
  cause: string;
  method: Method;
  vendor: string;
  due_day: string;
  estimate: number;
  progress: number;
  done_at: string;
  cost: number;
  result: string;
  machine: string;
  code: string;
  kind: MachineKind;
  site_name: string;
  down: number;
  late: boolean;
  photos: Photo[];
}

export interface RollRow {
  person_id: string;
  name: string;
  code: string;
  trade: string;
  company: string;
  lacking: string[];
  presence: Presence | null;
  else: string;
}

export interface DiaryWork {
  id: string;
  site_id: string;
  name: string;
  unit: string;
  planned: number;
  weight: number;
  position: number;
  done: number;
  quantity: number;
}

export interface Count {
  label: string;
  count: number;
}

export interface ReportRow {
  id: string;
  name: string;
  kind: SiteKind;
  progress: number;
  expected: number;
  behind: boolean;
  days: number;
  hours: number;
  lost: number;
  logs: number;
  found: number;
  closed: number;
  overdue: number;
  breakdowns: number;
  down: number;
  repair_cost: number;
}

export interface DayHours {
  day: string;
  hours: number;
  lost: number;
}

export interface PaperKind {
  id: string;
  label: string;
  required: boolean;
}

export interface CareStep {
  days: number;
  kind: string;
  title: string;
}

export interface Paper {
  id: string;
  owner_id: string;
  kind: string;
  number: string;
  issued: string;
  expires: string;
  created_at: string;
}
