import { api, save, withParams, type Query } from '../../shared/api';
import type { App, AssignInput, BreakdownInput, BreakdownList, BreakdownRow, CheckInput, DiaryInput, DiaryView, DoneReply, FindingInput, FindingList, FindingRow, FixInput, Gate, Home, IDReply, Lists, MachineDetail, MachineInput, MachineList, Mine, MoveInput, PaperInput, PersonDetail, PersonInput, PersonList, RepairedInput, RepairInput, Report, RollInput, RollView, SentReply, Site, SiteDetail, SiteInput, SiteList, WorkInput } from '../../shared/types.gen';
import { saveSettings } from '../access/api';

const root = '/api/site/';
const post = (path: string, data: object = {}) => api<DoneReply>(root + path, 'POST', data);
const make = (path: string, data: object) => api<IDReply>(root + path, 'POST', data);
const gone = (path: string) => api<DoneReply>(root + path, 'DELETE');

export const mine: Query<Mine> = root + 'me';
export const home: Query<Home> = root + 'overview';
export const choices: Query<Lists> = root + 'choices';

export const sites: Query<SiteList> = root + 'sites';
export const site = (id: string): Query<SiteDetail> => root + 'sites/' + id;
export const saveSite = (id: string | undefined, data: SiteInput) => save<IDReply>(root + 'sites', id, data);
export const saveWork = (id: string | undefined, data: WorkInput) => save<IDReply>(root + 'works', id, data);
export const removeWork = (id: string) => gone('works/' + id);
export const move = (data: MoveInput) => post('moves', data);

export const people: Query<PersonList> = root + 'people';
export const person = (id: string): Query<PersonDetail> => root + 'people/' + id;
export const savePerson = (id: string | undefined, data: PersonInput) => save<IDReply>(root + 'people', id, data);
/** Papers of people and of machines are kept apart, because other people look after them. */
export const savePaper = (of: 'people' | 'machine', data: PaperInput) => make(of + '-papers', data);
export const removePaper = (of: 'people' | 'machine', id: string) => gone(`${of}-papers/${id}`);

export const machines: Query<MachineList> = root + 'machines';
export const machine = (id: string): Query<MachineDetail> => root + 'machines/' + id;
export const saveMachine = (id: string | undefined, data: MachineInput) => save<IDReply>(root + 'machines', id, data);
export const serviced = (id: string, hours: number | string) => post(`machines/${id}/service`, { hours });
export const checkMachine = (id: string, data: CheckInput) => post(`machines/${id}/check`, data);

export const repairs: Query<BreakdownList> = root + 'repairs';
export const repair = (id: string): Query<BreakdownRow> => root + 'repairs/' + id;
export const breakDown = (data: BreakdownInput) => make('repairs', data);
export const planRepair = (id: string, data: RepairInput) => post(`repairs/${id}/plan`, data);
export const finishRepair = (id: string, data: RepairedInput) => post(`repairs/${id}/done`, data);

export const findings: Query<FindingList> = root + 'findings';
export const finding = (id: string): Query<FindingRow> => root + 'findings/' + id;
export const reportHazard = (data: FindingInput) => make('findings', data);
export const assign = (id: string, data: AssignInput) => post(`findings/${id}/assign`, data);
export const fix = (id: string, data: FixInput) => post(`findings/${id}/fix`, data);
export const settle = (id: string) => post(`findings/${id}/close`);

export const roll = (site: string, day: string) => withParams<RollView>(root + 'roll', { site, day });
export const saveRoll = (data: RollInput) => post('roll', data);
export const diary = (site: string, day: string) => withParams<DiaryView>(root + 'diary', { site, day });
export const saveDiary = (data: DiaryInput) => make('diary', data);

export const report = (month: string) => withParams<Report>(root + 'report', { month });
export const reportCsv = (month: string) => withParams<string>(root + 'report.csv', { month });

// behind the QR code of a site, for everybody
export const gate = (token: string): Query<Gate> => '/api/report/' + encodeURIComponent(token);
export const sendReport = (token: string, data: FindingInput) => api<SentReply>(gate(token), 'POST', data);

/** The server takes any part of these settings and leaves the rest as it is. */
export const saveRules = (changes: Partial<Site>) => saveSettings({ site: changes } as Partial<App>);
