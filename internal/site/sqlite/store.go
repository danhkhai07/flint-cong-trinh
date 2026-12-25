package sqlite

import (
	"context"
	"fmt"
	"strings"

	"flintsoftware.vn/flint-cong-trinh/internal/platform/database"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/numbering"
	"flintsoftware.vn/flint-cong-trinh/internal/site/domain"
)

type Store struct {
	*database.DB
	Numbers numbering.Numbering
}

func (s Store) exec(ctx context.Context, query string, args ...any) error {
	_, err := s.Exec(ctx, query, args...)
	return err
}

// put writes a whole row: a new one, or over the one with the same key.
func (s Store) put(ctx context.Context, table, key, columns string, args ...any) error {
	keys, set := strings.Split(key, ","), []string{}
	for c := range strings.SplitSeq(columns, ",") {
		if !strings.Contains(","+key+",", ","+c+",") {
			set = append(set, c+"=excluded."+c)
		}
	}
	return s.exec(ctx, fmt.Sprintf("INSERT INTO %s(%s) VALUES (%s) ON CONFLICT(%s) DO UPDATE SET %s", table, columns, strings.TrimSuffix(strings.Repeat("?,", len(args)), ","), strings.Join(keys, ","), strings.Join(set, ",")), args...)
}

func (s Store) drop(ctx context.Context, table, id string) error {
	return s.exec(ctx, "DELETE FROM "+table+" WHERE id=?", id)
}

var series = map[string]numbering.Series{
	"site": {Key: "site", Table: "st_sites", Column: "code", Width: 3}, "person": {Key: "person", Table: "st_people", Column: "code", Width: 4}, "machine": {Key: "machine", Table: "st_machines", Column: "code", Width: 3},
	"breakdown": {Key: "breakdown", Table: "st_breakdowns", Column: "number", Width: 4}, "finding": {Key: "finding", Table: "st_findings", Column: "number", Width: 4},
}

func (s Store) Next(ctx context.Context, what string) (string, error) {
	return s.Numbers.Next(ctx, series[what])
}

// ---------- sites and what has to be built ----------

const siteColumns = "id,code,name,kind,address,client,start_day,due_day,manager_id,state,token,created_at"

func (s Store) Sites(ctx context.Context) ([]domain.Site, error) {
	return database.All[domain.Site](ctx, s.DB, "SELECT "+siteColumns+" FROM st_sites ORDER BY CASE state WHEN 'running' THEN 0 WHEN 'paused' THEN 1 ELSE 2 END, created_at, code")
}
func (s Store) SaveSite(ctx context.Context, x domain.Site) error {
	return s.put(ctx, "st_sites", "id", siteColumns, x.ID, x.Code, x.Name, string(x.Kind), x.Address, x.Client, x.StartDay, x.DueDay, x.ManagerID, string(x.State), x.Token, x.CreatedAt)
}
func (s Store) Works(ctx context.Context, site string) ([]domain.Work, error) {
	return database.All[domain.Work](ctx, s.DB, `SELECT w.id,w.site_id,w.name,w.unit,w.planned,w.weight,w.position,coalesce((SELECT sum(quantity) FROM st_diary_lines l WHERE l.work_id=w.id),0) AS done
		FROM st_works w WHERE ?1='' OR site_id=?1 ORDER BY site_id,position,rowid`, site)
}
func (s Store) SaveWork(ctx context.Context, w domain.Work) error {
	return s.put(ctx, "st_works", "id", "id,site_id,name,unit,planned,weight,position", w.ID, w.SiteID, w.Name, w.Unit, w.Planned, w.Weight, w.Position)
}
func (s Store) DropWork(ctx context.Context, id string) error { return s.drop(ctx, "st_works", id) }

// ---------- people, machines, moves and papers ----------

const personColumns = "id,code,name,citizen_id,phone,trade,company,site_id,user_id,start_day,end_day,note,created_at"

func (s Store) People(ctx context.Context) ([]domain.Person, error) {
	return database.All[domain.Person](ctx, s.DB, "SELECT "+personColumns+" FROM st_people ORDER BY end_day<>'', created_at, code")
}
func (s Store) SavePerson(ctx context.Context, p domain.Person) error {
	return s.put(ctx, "st_people", "id", personColumns, p.ID, p.Code, p.Name, p.CitizenID, p.Phone, p.Trade, p.Company, p.SiteID, p.UserID, p.StartDay, p.EndDay, p.Note, p.CreatedAt)
}

const machineColumns = "id,code,name,kind,model,plate,owner,rented_until,site_id,hours,service_every,serviced_at,note,active,created_at"

func (s Store) Machines(ctx context.Context) ([]domain.Machine, error) {
	return database.All[domain.Machine](ctx, s.DB, "SELECT "+machineColumns+" FROM st_machines ORDER BY active DESC, created_at, code")
}
func (s Store) SaveMachine(ctx context.Context, m domain.Machine) error {
	return s.put(ctx, "st_machines", "id", machineColumns, m.ID, m.Code, m.Name, string(m.Kind), m.Model, m.Plate, m.Owner, m.RentedUntil, m.SiteID, m.Hours, m.ServiceEvery, m.ServicedAt, m.Note, m.Active, m.CreatedAt)
}
func (s Store) Operators(ctx context.Context) (map[string][]string, error) {
	rows, err := database.All[struct {
		Machine string `json:"machine_id"`
		Person  string `json:"person_id"`
	}](ctx, s.DB, "SELECT o.machine_id,o.person_id FROM st_operators o JOIN st_people p ON p.id=o.person_id ORDER BY o.machine_id,p.name")
	out := map[string][]string{}
	for _, r := range rows {
		out[r.Machine] = append(out[r.Machine], r.Person)
	}
	return out, err
}
func (s Store) SetOperators(ctx context.Context, machine string, people []string) error {
	if err := s.exec(ctx, "DELETE FROM st_operators WHERE machine_id=?", machine); err != nil {
		return err
	}
	for _, p := range people {
		if err := s.exec(ctx, "INSERT INTO st_operators(machine_id,person_id) VALUES (?,?)", machine, p); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) DropOperator(ctx context.Context, person string) error {
	return s.exec(ctx, "DELETE FROM st_operators WHERE person_id=?", person)
}

func (s Store) Moves(ctx context.Context, owner string) ([]domain.Move, error) {
	return database.All[domain.Move](ctx, s.DB, "SELECT id,owner_id,site_id,day,by,created_at FROM st_moves WHERE owner_id=? ORDER BY day DESC,created_at DESC,rowid DESC", owner)
}
func (s Store) SaveMove(ctx context.Context, m domain.Move) error {
	return s.put(ctx, "st_moves", "id", "id,owner_id,site_id,day,by,created_at", m.ID, m.OwnerID, m.SiteID, m.Day, m.By, m.CreatedAt)
}

const paperColumns = "id,owner_id,kind,number,issued,expires,created_at"

// Papers reads those of one owner, or everybody's.
func (s Store) Papers(ctx context.Context, owner string) ([]domain.Paper, error) {
	return database.All[domain.Paper](ctx, s.DB, "SELECT "+paperColumns+" FROM st_papers WHERE ?1='' OR owner_id=?1 ORDER BY issued DESC,created_at DESC", owner)
}
func (s Store) SavePaper(ctx context.Context, p domain.Paper) error {
	return s.put(ctx, "st_papers", "id", paperColumns, p.ID, p.OwnerID, p.Kind, p.Number, p.Issued, p.Expires, p.CreatedAt)
}
func (s Store) DropPaper(ctx context.Context, id string) error { return s.drop(ctx, "st_papers", id) }

// ---------- machines at work ----------

func (s Store) Checks(ctx context.Context, machine, from, to string) ([]domain.MachineCheck, error) {
	return database.All[domain.MachineCheck](ctx, s.DB, "SELECT id,machine_id,site_id,day,hours,bad,note,by,at FROM st_checks WHERE (?1='' OR machine_id=?1) AND day BETWEEN ?2 AND ?3 ORDER BY day DESC,at DESC", machine, from, to)
}
func (s Store) SaveCheck(ctx context.Context, c domain.MachineCheck) error {
	return s.put(ctx, "st_checks", "machine_id,day", "id,machine_id,site_id,day,hours,bad,note,by,at", c.ID, c.MachineID, c.SiteID, c.Day, c.Hours, c.Bad, c.Note, c.By, c.At)
}

const breakdownColumns = "id,number,machine_id,site_id,problem,stopped,reported_by,reported_at,state,cause,method,vendor,due_day,estimate,progress,done_at,cost,result"

// Breakdowns reads all that are open and those finished since a moment, the newest first.
func (s Store) Breakdowns(ctx context.Context, machine, since string) ([]domain.Breakdown, error) {
	return database.All[domain.Breakdown](ctx, s.DB, "SELECT "+breakdownColumns+" FROM st_breakdowns WHERE (?1='' OR machine_id=?1) AND (state<>'done' OR done_at>=?2) ORDER BY reported_at DESC", machine, since)
}
func (s Store) SaveBreakdown(ctx context.Context, b domain.Breakdown) error {
	return s.put(ctx, "st_breakdowns", "id", breakdownColumns, b.ID, b.Number, b.MachineID, b.SiteID, b.Problem, b.Stopped, b.ReportedBy, b.ReportedAt, string(b.State), b.Cause, string(b.Method), b.Vendor, b.DueDay, b.Estimate, b.Progress, b.DoneAt, b.Cost, b.Result)
}

// ---------- hazards ----------

const findingColumns = "id,number,site_id,kind,place,what,danger,reporter,phone,by_link,state,assignee_id,due_day,fix,fixed_by,fixed_at,answer,closed_by,closed_at,created_at"

// Findings reads all that are open and those that came in or were settled since a moment, the newest first.
func (s Store) Findings(ctx context.Context, site, since string) ([]domain.Finding, error) {
	return database.All[domain.Finding](ctx, s.DB, "SELECT "+findingColumns+" FROM st_findings WHERE (?1='' OR site_id=?1) AND (state IN ('new','fixing','fixed') OR created_at>=?2 OR closed_at>=?2) ORDER BY created_at DESC", site, since)
}
func (s Store) Finding(ctx context.Context, id string) (*domain.Finding, error) {
	return database.One[domain.Finding](ctx, s.DB, "SELECT "+findingColumns+" FROM st_findings WHERE id=?", id)
}
func (s Store) SaveFinding(ctx context.Context, f domain.Finding) error {
	return s.put(ctx, "st_findings", "id", findingColumns, f.ID, f.Number, f.SiteID, f.Kind, f.Place, f.What, f.Danger, f.Reporter, f.Phone, f.ByLink, string(f.State), f.AssigneeID, f.DueDay, f.Fix, f.FixedBy, f.FixedAt, f.Answer, f.ClosedBy, f.ClosedAt, f.CreatedAt)
}

// ---------- the day ----------

func (s Store) Presence(ctx context.Context, site, person, from, to string) ([]domain.Presence, error) {
	return database.All[domain.Presence](ctx, s.DB, "SELECT day,person_id,site_id,here,hours,lost,briefed,reason,by FROM st_presence WHERE (?1='' OR site_id=?1) AND (?2='' OR person_id=?2) AND day BETWEEN ?3 AND ?4 ORDER BY day DESC", site, person, from, to)
}
func (s Store) SavePresence(ctx context.Context, p domain.Presence) error {
	return s.put(ctx, "st_presence", "day,person_id", "day,person_id,site_id,here,hours,lost,briefed,reason,by", p.Day, p.PersonID, p.SiteID, p.Here, p.Hours, p.Lost, p.Briefed, p.Reason, p.By)
}

// SafeHours is how many hours were worked since the last day an accident cost working time, and that day.
func (s Store) SafeHours(ctx context.Context, site string) (hours float64, since string, err error) {
	last, err := database.One[string](ctx, s.DB, "SELECT coalesce(max(day),'') FROM st_presence WHERE lost>0 AND (?1='' OR site_id=?1)", site)
	if err != nil {
		return 0, "", err
	}
	sum, err := database.One[float64](ctx, s.DB, "SELECT coalesce(sum(hours),0.0) FROM st_presence WHERE day>?2 AND (?1='' OR site_id=?1)", site, *last)
	if err != nil {
		return 0, "", err
	}
	if *last == "" { // never an accident: safe since the first roll
		if last, err = database.One[string](ctx, s.DB, "SELECT coalesce(min(day),'') FROM st_presence WHERE ?1='' OR site_id=?1", site); err != nil {
			return 0, "", err
		}
	}
	return *sum, *last, nil
}
func (s Store) Briefings(ctx context.Context, site, from, to string) ([]domain.Briefing, error) {
	return database.All[domain.Briefing](ctx, s.DB, "SELECT site_id,day,topic,by,at FROM st_briefings WHERE (?1='' OR site_id=?1) AND day BETWEEN ?2 AND ?3 ORDER BY day DESC", site, from, to)
}
func (s Store) SaveBriefing(ctx context.Context, b domain.Briefing) error {
	return s.put(ctx, "st_briefings", "site_id,day", "site_id,day,topic,by,at", b.SiteID, b.Day, b.Topic, b.By, b.At)
}

func (s Store) Diaries(ctx context.Context, site, from, to string) ([]domain.Diary, error) {
	return database.All[domain.Diary](ctx, s.DB, "SELECT id,site_id,day,weather,body,trouble,by,at FROM st_diaries WHERE (?1='' OR site_id=?1) AND day BETWEEN ?2 AND ?3 ORDER BY day DESC,at DESC", site, from, to)
}
func (s Store) DiaryLines(ctx context.Context, diary string) ([]domain.DiaryLine, error) {
	return database.All[domain.DiaryLine](ctx, s.DB, "SELECT l.work_id,l.quantity FROM st_diary_lines l JOIN st_works w ON w.id=l.work_id WHERE diary_id=? ORDER BY w.position", diary)
}
func (s Store) SaveDiary(ctx context.Context, d domain.Diary, lines []domain.DiaryLine) error {
	if err := s.put(ctx, "st_diaries", "id", "id,site_id,day,weather,body,trouble,by,at", d.ID, d.SiteID, d.Day, d.Weather, d.Body, d.Trouble, d.By, d.At); err != nil {
		return err
	}
	if err := s.exec(ctx, "DELETE FROM st_diary_lines WHERE diary_id=?", d.ID); err != nil {
		return err
	}
	for _, l := range lines {
		if err := s.exec(ctx, "INSERT INTO st_diary_lines(diary_id,work_id,quantity) VALUES (?,?,?)", d.ID, l.WorkID, l.Quantity); err != nil {
			return err
		}
	}
	return nil
}

// ---------- photos ----------

// Thumbs reads the small photos of a kind of thing, by whom they belong to.
func (s Store) Thumbs(ctx context.Context, owners []string) (map[string][]domain.Photo, error) {
	out := map[string][]domain.Photo{}
	for len(owners) > 0 { // SQLite takes only so many values at once
		n := min(len(owners), 400)
		args := make([]any, n)
		for i, id := range owners[:n] {
			args[i] = id
		}
		rows, err := database.All[domain.Photo](ctx, s.DB, "SELECT id,owner_id,role,thumb FROM st_photos WHERE owner_id IN (?"+strings.Repeat(",?", n-1)+") ORDER BY rowid", args...)
		if err != nil {
			return nil, err
		}
		for _, p := range rows {
			out[p.OwnerID] = append(out[p.OwnerID], p)
		}
		owners = owners[n:]
	}
	return out, nil
}
func (s Store) Photos(ctx context.Context, owner string) ([]domain.Photo, error) {
	return database.All[domain.Photo](ctx, s.DB, "SELECT id,owner_id,role,thumb,image FROM st_photos WHERE owner_id=? ORDER BY rowid", owner)
}
func (s Store) SavePhoto(ctx context.Context, p domain.Photo) error {
	return s.exec(ctx, "INSERT INTO st_photos(id,owner_id,role,thumb,image) VALUES (?,?,?,?,?)", p.ID, p.OwnerID, p.Role, p.Thumb, p.Image)
}
func (s Store) DropPhoto(ctx context.Context, id string) error { return s.drop(ctx, "st_photos", id) }
