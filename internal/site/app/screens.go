package app

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"flintsoftware.vn/flint-cong-trinh/internal/kernel"
	"flintsoftware.vn/flint-cong-trinh/internal/site/domain"
)

// MachineState is what a machine is doing. The first that fits counts.
type MachineState string

const (
	Broken  MachineState = "broken"  // stands still until it is mended
	Limping MachineState = "limping" // works, but something has to be mended
	Lacks   MachineState = "lacks"   // without a paper that it needs to work
	Ready   MachineState = "ready"
	Parked  MachineState = "parked" // on no site
)

var MachineStates = []MachineState{Broken, Limping, Lacks, Ready, Parked}

type MachineRow struct {
	domain.Machine
	SiteName  string            `json:"site_name"`
	State     MachineState      `json:"state"`
	Lacking   []string          `json:"lacking"`
	Soon      []string          `json:"soon"`
	Operators []Ref             `json:"operators"`
	Checked   bool              `json:"checked"` // looked at today
	Bad       string            `json:"bad"`     // what was not in order today
	ServiceIn *float64          `json:"service_in"`
	Breakdown *domain.Breakdown `json:"breakdown"`
}
type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Note string `json:"note"`
}
type PersonRow struct {
	domain.Person
	SiteName string   `json:"site_name"`
	Gone     bool     `json:"gone"`
	Lacking  []string `json:"lacking"`
	Soon     []string `json:"soon"`
	Machines []Ref    `json:"machines"`
	Here     *bool    `json:"here"` // today; nothing before the roll call
}
type FindingRow struct {
	domain.Finding
	SiteName string         `json:"site_name"`
	Assignee string         `json:"assignee"`
	Late     bool           `json:"late"`
	Photos   []domain.Photo `json:"photos"`
}
type BreakdownRow struct {
	domain.Breakdown
	Machine  string             `json:"machine"`
	Code     string             `json:"code"`
	Kind     domain.MachineKind `json:"kind"`
	SiteName string             `json:"site_name"`
	Down     float64            `json:"down"`
	Late     bool               `json:"late"`
	Photos   []domain.Photo     `json:"photos"`
}
type SiteRow struct {
	domain.Site
	Manager  string         `json:"manager"`
	Phone    string         `json:"phone"`
	Progress float64        `json:"progress"`
	Expected float64        `json:"expected"`
	Behind   bool           `json:"behind"`
	People   int            `json:"people"`
	Here     int            `json:"here"`
	Called   bool           `json:"called"`  // the roll call of today is done
	Written  bool           `json:"written"` // so is the log
	Findings int            `json:"findings"`
	Danger   int            `json:"danger"`
	Machines []MachineBrief `json:"machines"`
}
type MachineBrief struct {
	ID    string             `json:"id"`
	Kind  domain.MachineKind `json:"kind"`
	Name  string             `json:"name"`
	Code  string             `json:"code"`
	State MachineState       `json:"state"`
}

// book is everything about one moment, read once. The tables of people, machines and papers are small.
type book struct {
	today    string
	now      string
	sites    []domain.Site
	people   []domain.Person
	machines []domain.Machine
	name     map[string]string // of sites
	who      map[string]domain.Person
	what     map[string]domain.Machine
	here     map[string]domain.Presence
	rows     []MachineRow
	persons  []PersonRow
	repairs  []domain.Breakdown // open
}

func (s *Service) read(ctx context.Context) (*book, error) {
	cfg := s.Config.Get()
	b := &book{today: s.today(), now: kernel.Now(), name: map[string]string{}, who: map[string]domain.Person{}, what: map[string]domain.Machine{}, here: map[string]domain.Presence{}}
	var err error
	keep := func(e error) { err = cmp.Or(err, e) }
	var e error
	b.sites, e = s.Sites(ctx)
	keep(e)
	b.people, e = s.People(ctx)
	keep(e)
	b.machines, e = s.Machines(ctx)
	keep(e)
	b.repairs, e = s.Breakdowns(ctx, "", ever)
	keep(e)
	papers, e := s.Papers(ctx, "")
	keep(e)
	operators, e := s.Operators(ctx)
	keep(e)
	checks, e := s.Checks(ctx, "", b.today, b.today)
	keep(e)
	present, e := s.Presence(ctx, "", "", b.today, b.today)
	keep(e)
	if err != nil {
		return nil, err
	}
	for _, x := range b.sites {
		b.name[x.ID] = x.Name
	}
	for _, p := range present {
		b.here[p.PersonID] = p
	}
	owned := map[string][]domain.Paper{}
	for _, p := range papers {
		owned[p.OwnerID] = append(owned[p.OwnerID], p)
	}
	for _, p := range b.people {
		b.who[p.ID] = p
	}
	runs := map[string][]Ref{}
	forMachine, forPerson := kinds(cfg.Site.MachinePapers), kinds(cfg.Site.PersonPapers)
	for _, m := range b.machines {
		b.what[m.ID] = m
		has := domain.Check(forMachine, owned[m.ID], b.today, int(cfg.Site.WarnDays))
		r := MachineRow{Machine: m, SiteName: b.name[m.SiteID], State: Ready, Lacking: domain.Lacking(has), Soon: domain.RunningOut(has), Operators: []Ref{}}
		if left, on := m.ServiceIn(); on {
			r.ServiceIn = &left
		}
		for _, id := range operators[m.ID] {
			r.Operators = append(r.Operators, Ref{id, b.who[id].Name, b.who[id].Phone})
			runs[id] = append(runs[id], Ref{m.ID, m.Name, m.Code})
		}
		if i := slices.IndexFunc(checks, func(c domain.MachineCheck) bool { return c.MachineID == m.ID }); i >= 0 {
			r.Checked, r.Bad = true, checks[i].Bad
		}
		if i := slices.IndexFunc(b.repairs, func(x domain.Breakdown) bool { return x.MachineID == m.ID }); i >= 0 {
			r.Breakdown = &b.repairs[i]
		}
		switch {
		case r.Breakdown != nil && r.Breakdown.Stopped:
			r.State = Broken
		case r.Breakdown != nil:
			r.State = Limping
		case m.SiteID == "":
			r.State = Parked
		case len(r.Lacking) > 0:
			r.State = Lacks
		}
		b.rows = append(b.rows, r)
	}
	for _, p := range b.people {
		has := domain.Check(forPerson, owned[p.ID], b.today, int(cfg.Site.WarnDays))
		r := PersonRow{Person: p, SiteName: b.name[p.SiteID], Gone: p.Gone(b.today), Lacking: domain.Lacking(has), Soon: domain.RunningOut(has), Machines: append([]Ref{}, runs[p.ID]...)}
		if x, ok := b.here[p.ID]; ok {
			r.Here = &x.Here
		}
		b.persons = append(b.persons, r)
	}
	return b, nil
}

func (b *book) finding(f domain.Finding, photos map[string][]domain.Photo) FindingRow {
	return FindingRow{Finding: f, SiteName: b.name[f.SiteID], Assignee: b.who[f.AssigneeID].Name, Late: f.Late(b.today), Photos: append([]domain.Photo{}, photos[f.ID]...)}
}
func (b *book) breakdown(x domain.Breakdown, photos map[string][]domain.Photo) BreakdownRow {
	m := b.what[x.MachineID]
	return BreakdownRow{Breakdown: x, Machine: m.Name, Code: m.Code, Kind: m.Kind, SiteName: b.name[x.SiteID], Down: x.Down(b.now), Late: x.State == domain.Repairing && x.DueDay < b.today, Photos: append([]domain.Photo{}, photos[x.ID]...)}
}

func (s *Service) findingRows(ctx context.Context, b *book, list []domain.Finding) ([]FindingRow, error) {
	ids, out := []string{}, []FindingRow{}
	for _, f := range list {
		ids = append(ids, f.ID)
	}
	photos, err := s.Thumbs(ctx, ids)
	for _, f := range list {
		out = append(out, b.finding(f, photos))
	}
	return out, err
}

// siteRows sums up every site as it stands today.
func (s *Service) siteRows(ctx context.Context, b *book, findings []domain.Finding) ([]SiteRow, error) {
	works, err := s.Works(ctx, "")
	if err != nil {
		return nil, err
	}
	diaries, err := s.Diaries(ctx, "", b.today, b.today)
	if err != nil {
		return nil, err
	}
	slack, out := s.Config.Get().Site.Slack, []SiteRow{}
	for _, x := range b.sites {
		mine := []domain.Work{}
		for _, w := range works {
			if w.SiteID == x.ID {
				mine = append(mine, w)
			}
		}
		r := SiteRow{Site: x, Manager: b.who[x.ManagerID].Name, Phone: b.who[x.ManagerID].Phone, Progress: domain.Progress(mine), Expected: x.Expected(b.today), Machines: []MachineBrief{}}
		r.Behind = len(mine) > 0 && x.Behind(r.Progress, slack, b.today)
		for _, p := range b.people {
			if p.SiteID == x.ID && !p.Gone(b.today) {
				r.People++
			}
		}
		for _, p := range b.here {
			if p.SiteID == x.ID {
				r.Called = true
				if p.Here {
					r.Here++
				}
			}
		}
		r.Written = slices.ContainsFunc(diaries, func(d domain.Diary) bool { return d.SiteID == x.ID })
		for _, f := range findings {
			if f.SiteID == x.ID && f.Open() {
				r.Findings++
				if f.Danger && f.State != domain.Fixed {
					r.Danger++
				}
			}
		}
		for _, m := range b.rows {
			if m.SiteID == x.ID {
				r.Machines = append(r.Machines, MachineBrief{m.ID, m.Kind, m.Name, m.Code, m.State})
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// ---------- today ----------

// TodoKind is what has to be done, and by it the button that does it.
type TodoKind string

var TodoKinds = []TodoKind{"finding", "late", "verify", "repair", "roll", "diary", "person_paper", "machine_paper", "service", "rent", "behind"}

type Todo struct {
	Kind   TodoKind           `json:"kind"`
	ID     string             `json:"id"`
	Title  string             `json:"title"`
	Note   string             `json:"note"`
	Site   string             `json:"site"`
	Urgent bool               `json:"urgent"`
	Thumb  string             `json:"thumb"`
	Shape  domain.MachineKind `json:"shape"`
	Count  int                `json:"count"`
}
type Home struct {
	Today     string    `json:"today"`
	Sites     []SiteRow `json:"sites"`
	Todos     []Todo    `json:"todos"`
	People    int       `json:"people"` // on running sites
	Here      int       `json:"here"`
	Called    int       `json:"called"` // sites with a roll call today
	Running   int       `json:"running"`
	Machines  int       `json:"machines"`
	Working   int       `json:"working"`
	Standing  int       `json:"standing"`
	Open      int       `json:"open"`
	Late      int       `json:"late"`
	SafeHours float64   `json:"safe_hours"`
	SafeSince string    `json:"safe_since"`
}

// Home is the first page: every site, and what cannot wait.
func (s *Service) Home(ctx context.Context) (Home, error) {
	out := Home{Todos: []Todo{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	findings, err := s.Findings(ctx, "", ever)
	if err != nil {
		return out, err
	}
	if out.Sites, err = s.siteRows(ctx, b, findings); err != nil {
		return out, err
	}
	out.Today = b.today
	if out.SafeHours, out.SafeSince, err = s.SafeHours(ctx, ""); err != nil {
		return out, err
	}
	rows, err := s.findingRows(ctx, b, findings)
	if err != nil {
		return out, err
	}
	who := s.Asker(ctx)
	add := func(can string, t Todo) {
		if who.Can(can) {
			out.Todos = append(out.Todos, t)
		}
	}
	short := func(day string) string { return day[8:] + "/" + day[5:7] }
	out.Open = len(rows)
	for _, f := range rows {
		t := Todo{Kind: "finding", ID: f.ID, Title: f.What, Site: f.SiteName, Urgent: f.Danger}
		if len(f.Photos) > 0 {
			t.Thumb = f.Photos[0].Thumb
		}
		switch {
		case f.State == domain.Reported:
			t.Note = "Chưa giao ai xử lý"
			add("safety", t)
		case f.State == domain.Fixed:
			t.Kind, t.Note, t.Urgent = "verify", f.FixedBy+" báo đã xử lý, chờ kiểm tra lại", false
			if i := slices.IndexFunc(f.Photos, func(p domain.Photo) bool { return p.Role == After }); i >= 0 {
				t.Thumb = f.Photos[i].Thumb
			}
			add("safety", t)
		case f.Late:
			out.Late++
			t.Kind = "late"
			t.Note, t.Urgent = fmt.Sprintf("%s xử lý, hạn %s", f.Assignee, short(f.DueDay)), true
			add("safety", t)
		}
	}
	for _, r := range b.repairs {
		x := b.breakdown(r, nil)
		t := Todo{Kind: "repair", ID: x.ID, Title: x.Machine + ": " + x.Problem, Site: x.SiteName, Urgent: x.Stopped, Shape: x.Kind}
		switch {
		case x.State == domain.Waiting:
			t.Note = "Chưa có người xem máy"
			if x.Stopped {
				t.Note = fmt.Sprintf("Máy dừng %s, chưa có người xem", spell(x.Down))
			}
			add("machine", t)
		case x.Late:
			t.Note, t.Urgent = "Quá hẹn sửa xong "+short(x.DueDay), true
			add("machine", t)
		}
	}
	for _, x := range out.Sites {
		if x.State != domain.Running {
			continue
		}
		out.Running++
		out.People += x.People
		out.Here += x.Here
		if x.Called {
			out.Called++
		} else if x.People > 0 {
			add("site", Todo{Kind: "roll", ID: x.ID, Title: "Chưa điểm danh hôm nay", Note: fmt.Sprintf("%d người", x.People), Site: x.Name, Count: x.People})
		}
		if x.Called && !x.Written && s.Config.Get().Clock().Hour(b.now) >= "15:00" { // written at the end of the day
			add("site", Todo{Kind: "diary", ID: x.ID, Title: "Chưa ghi nhật ký hôm nay", Site: x.Name})
		}
		if x.Behind {
			add("site", Todo{Kind: "behind", ID: x.ID, Title: fmt.Sprintf("Chậm tiến độ %s%%", kernel.FormatVN(math.Round(x.Expected-x.Progress))), Note: fmt.Sprintf("Đạt %s%%, đáng ra %s%%", kernel.FormatVN(x.Progress), kernel.FormatVN(x.Expected)), Site: x.Name, Urgent: true})
		}
	}
	lacking := map[string][]string{} // on a site without the papers to be there
	for _, p := range b.persons {
		if !p.Gone && p.SiteID != "" && len(p.Lacking) > 0 {
			lacking[p.SiteID] = append(lacking[p.SiteID], p.Name)
		}
	}
	for _, x := range b.sites {
		if names := lacking[x.ID]; len(names) > 0 {
			n := names
			if len(n) > 2 {
				n = n[:2]
			}
			note := strings.Join(n, ", ")
			if len(names) > 2 {
				note += fmt.Sprintf(" và %d người khác", len(names)-2)
			}
			t := Todo{Kind: "person_paper", ID: x.ID, Title: fmt.Sprintf("%d người thiếu giấy tờ", len(names)), Note: note, Site: x.Name, Count: len(names)}
			if who.Can("safety") {
				add("safety", t)
			} else {
				add("site", t)
			}
		}
	}
	for _, m := range b.rows {
		if !m.Active {
			continue
		}
		out.Machines++
		switch {
		case m.State == Broken:
			out.Standing++
		case m.SiteID != "":
			out.Working++
		}
		t := Todo{ID: m.ID, Site: m.SiteName, Shape: m.Kind}
		if m.SiteID != "" && len(m.Lacking) > 0 {
			t.Kind, t.Title, t.Note, t.Urgent = "machine_paper", m.Name+" thiếu giấy tờ", strings.Join(m.Lacking, ", "), true
			add("machine", t)
		} else if m.SiteID != "" && len(m.Soon) > 0 {
			t.Kind, t.Title, t.Note = "machine_paper", m.Name+" sắp hết hạn giấy tờ", strings.Join(m.Soon, ", ")
			add("machine", t)
		}
		if m.ServiceIn != nil && *m.ServiceIn <= 20 {
			t.Kind, t.Title, t.Note, t.Urgent = "service", m.Name+" tới kỳ bảo dưỡng", fmt.Sprintf("Còn %s giờ máy", kernel.FormatVN(*m.ServiceIn)), false
			if *m.ServiceIn < 0 {
				t.Note, t.Urgent = fmt.Sprintf("Quá %s giờ máy", kernel.FormatVN(-*m.ServiceIn)), true
			}
			add("machine", t)
		}
		if m.RentedUntil != "" && m.RentedUntil <= kernel.AddDays(b.today, 7) {
			t.Kind, t.Title, t.Note, t.Urgent = "rent", m.Name+" sắp hết hạn thuê", "Đến "+short(m.RentedUntil)+", thuê của "+m.Owner, m.RentedUntil < b.today
			if t.Urgent {
				t.Title = m.Name + " đã hết hạn thuê"
			}
			add("machine", t)
		}
	}
	slices.SortStableFunc(out.Todos, func(a, b Todo) int {
		if a.Urgent == b.Urgent {
			return 0
		}
		if a.Urgent {
			return -1
		}
		return 1
	})
	return out, nil
}

// spell puts hours the way people say them.
func spell(hours float64) string {
	if hours < 1 {
		return "chưa tới 1 giờ"
	}
	if hours < 48 {
		return fmt.Sprintf("%d giờ", int(hours))
	}
	return fmt.Sprintf("%d ngày", int(hours/24))
}

// ---------- lists ----------

// Lists is what forms choose from.
type Lists struct {
	Sites     []Ref     `json:"sites"` // not over
	People    []Ref     `json:"people"`
	Accounts  []Account `json:"accounts"`
	Companies []string  `json:"companies"`
}

func (s *Service) Choices(ctx context.Context) (Lists, error) {
	out := Lists{Sites: []Ref{}, People: []Ref{}, Accounts: []Account{}, Companies: []string{}}
	sites, err := s.Sites(ctx)
	if err != nil {
		return out, err
	}
	people, err := s.People(ctx)
	if err != nil {
		return out, err
	}
	names := map[string]string{}
	for _, x := range sites {
		names[x.ID] = x.Name
		if x.State != domain.Over {
			out.Sites = append(out.Sites, Ref{x.ID, x.Name, x.Code})
		}
	}
	for _, p := range people {
		if !p.Gone(s.today()) {
			out.People = append(out.People, Ref{p.ID, p.Name, strings.Trim(p.Trade+", "+names[p.SiteID], ", ")})
		}
		if p.Company != "" && !slices.Contains(out.Companies, p.Company) {
			out.Companies = append(out.Companies, p.Company)
		}
	}
	out.Accounts, err = s.Users.Accounts(ctx)
	return out, err
}

type SiteList struct {
	Rows []SiteRow `json:"rows"`
}

func (s *Service) SiteList(ctx context.Context) (SiteList, error) {
	b, err := s.read(ctx)
	if err != nil {
		return SiteList{}, err
	}
	findings, err := s.Findings(ctx, "", ever)
	if err != nil {
		return SiteList{}, err
	}
	rows, err := s.siteRows(ctx, b, findings)
	return SiteList{rows}, err
}

type WorkRow struct {
	domain.Work
	Share float64 `json:"share"`
	Today float64 `json:"today"`
}
type DayCount struct {
	Day  string `json:"day"`
	Here int    `json:"here"`
	All  int    `json:"all"`
}
type SiteDetail struct {
	SiteRow
	Today     string         `json:"today"`
	Works     []WorkRow      `json:"works"`
	Crew      []PersonRow    `json:"crew"`
	Fleet     []MachineRow   `json:"fleet"`
	Hazards   []FindingRow   `json:"hazards"`
	Days      []DayCount     `json:"days"` // two weeks, the oldest first
	Topic     string         `json:"topic"`
	SafeHours float64        `json:"safe_hours"`
	Pictures  []domain.Photo `json:"pictures"` // the last ones of the log
	Diary     []domain.Diary `json:"diary"`
}

func (s *Service) SiteDetail(ctx context.Context, id string) (SiteDetail, error) {
	out := SiteDetail{Works: []WorkRow{}, Crew: []PersonRow{}, Fleet: []MachineRow{}, Days: []DayCount{}, Pictures: []domain.Photo{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	findings, err := s.Findings(ctx, id, ever)
	if err != nil {
		return out, err
	}
	all, err := s.siteRows(ctx, b, findings)
	row, err := find(all, err, "công trình", func(x SiteRow) bool { return x.ID == id })
	if err != nil {
		return out, err
	}
	out.SiteRow, out.Today = *row, b.today
	works, err := s.Works(ctx, id)
	if err != nil {
		return out, err
	}
	if out.Diary, err = s.Diaries(ctx, id, kernel.AddDays(b.today, -30), b.today); err != nil {
		return out, err
	}
	built := map[string]float64{}
	ids := []string{}
	for _, d := range out.Diary {
		ids = append(ids, d.ID)
	}
	if len(ids) > 0 && out.Diary[0].Day == b.today {
		lines, err := s.DiaryLines(ctx, ids[0])
		if err != nil {
			return out, err
		}
		for _, l := range lines {
			built[l.WorkID] = l.Quantity
		}
	}
	for _, w := range works {
		out.Works = append(out.Works, WorkRow{w, math.Round(w.Share()*10) / 10, built[w.ID]})
	}
	who := s.Asker(ctx)
	for _, p := range b.persons {
		if p.SiteID == id && !p.Gone {
			if !who.Can("site") && !who.Can("safety") {
				p.CitizenID, p.Note = "", ""
			}
			out.Crew = append(out.Crew, p)
		}
	}
	for _, m := range b.rows {
		if m.SiteID == id {
			out.Fleet = append(out.Fleet, m)
		}
	}
	if out.Hazards, err = s.findingRows(ctx, b, findings); err != nil {
		return out, err
	}
	from := kernel.AddDays(b.today, -13)
	present, err := s.Presence(ctx, id, "", from, b.today)
	if err != nil {
		return out, err
	}
	for day := from; day <= b.today; day = kernel.AddDays(day, 1) {
		c := DayCount{Day: day}
		for _, p := range present {
			if p.Day == day {
				c.All++
				if p.Here {
					c.Here++
				}
			}
		}
		out.Days = append(out.Days, c)
	}
	talks, err := s.Briefings(ctx, id, b.today, b.today)
	if err != nil {
		return out, err
	}
	if len(talks) > 0 {
		out.Topic = talks[0].Topic
	}
	if out.SafeHours, _, err = s.SafeHours(ctx, id); err != nil {
		return out, err
	}
	photos, err := s.Thumbs(ctx, ids)
	if err != nil {
		return out, err
	}
	for _, d := range ids {
		if len(out.Pictures) < 8 {
			out.Pictures = append(out.Pictures, photos[d]...)
		}
	}
	return out, nil
}

type PersonList struct {
	Rows []PersonRow `json:"rows"`
}

func (s *Service) PersonList(ctx context.Context) (PersonList, error) {
	b, err := s.read(ctx)
	if err != nil {
		return PersonList{}, err
	}
	return PersonList{append([]PersonRow{}, b.persons...)}, nil
}

type Stay struct {
	SiteName string `json:"site_name"`
	Day      string `json:"day"`
	Until    string `json:"until"`
	By       string `json:"by"`
}
type PersonDetail struct {
	PersonRow
	Papers  []domain.Checked  `json:"papers"`
	Stays   []Stay            `json:"stays"`
	Days    []domain.Presence `json:"days"` // this month
	Account string            `json:"account"`
}

func (s *Service) stays(ctx context.Context, b *book, owner string) ([]Stay, error) {
	moves, err := s.Moves(ctx, owner)
	out := []Stay{}
	until := ""
	for _, m := range moves {
		out = append(out, Stay{cmp.Or(b.name[m.SiteID], "Bãi công ty"), m.Day, until, m.By})
		until = m.Day
	}
	return out, err
}

func (s *Service) PersonDetail(ctx context.Context, id string) (PersonDetail, error) {
	out := PersonDetail{}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	row, err := find(b.persons, nil, "người này", func(x PersonRow) bool { return x.ID == id })
	if err != nil {
		return out, err
	}
	out.PersonRow = *row
	papers, err := s.Papers(ctx, id)
	if err != nil {
		return out, err
	}
	out.Papers = domain.Check(kinds(s.Config.Get().Site.PersonPapers), papers, b.today, int(s.Config.Get().Site.WarnDays))
	if out.Stays, err = s.stays(ctx, b, id); err != nil {
		return out, err
	}
	if out.Days, err = s.Presence(ctx, "", id, b.today[:7]+"-01", b.today); err != nil {
		return out, err
	}
	accounts, err := s.Users.Accounts(ctx)
	for _, a := range accounts {
		if a.ID == row.UserID {
			out.Account = a.Name
		}
	}
	return out, err
}

type MachineList struct {
	Rows []MachineRow `json:"rows"`
}

func (s *Service) MachineList(ctx context.Context) (MachineList, error) {
	b, err := s.read(ctx)
	if err != nil {
		return MachineList{}, err
	}
	return MachineList{append([]MachineRow{}, b.rows...)}, nil
}

type MachineDetail struct {
	MachineRow
	Papers  []domain.Checked      `json:"papers"`
	Stays   []Stay                `json:"stays"`
	Checks  []domain.MachineCheck `json:"checks"` // of the last month
	Repairs []BreakdownRow        `json:"repairs"`
}

func (s *Service) MachineDetail(ctx context.Context, id string) (MachineDetail, error) {
	out := MachineDetail{Repairs: []BreakdownRow{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	row, err := find(b.rows, nil, "máy này", func(x MachineRow) bool { return x.ID == id })
	if err != nil {
		return out, err
	}
	out.MachineRow = *row
	papers, err := s.Papers(ctx, id)
	if err != nil {
		return out, err
	}
	out.Papers = domain.Check(kinds(s.Config.Get().Site.MachinePapers), papers, b.today, int(s.Config.Get().Site.WarnDays))
	if out.Stays, err = s.stays(ctx, b, id); err != nil {
		return out, err
	}
	if out.Checks, err = s.Checks(ctx, id, kernel.AddDays(b.today, -29), b.today); err != nil {
		return out, err
	}
	repairs, err := s.Breakdowns(ctx, id, "")
	for _, r := range repairs {
		out.Repairs = append(out.Repairs, b.breakdown(r, nil))
	}
	return out, err
}

// ---------- hazards and repairs ----------

type FindingList struct {
	Rows []FindingRow `json:"rows"`
}

func (s *Service) FindingList(ctx context.Context) (FindingList, error) {
	b, err := s.read(ctx)
	if err != nil {
		return FindingList{}, err
	}
	list, err := s.Findings(ctx, "", s.since(60))
	if err != nil {
		return FindingList{}, err
	}
	rows, err := s.findingRows(ctx, b, list)
	return FindingList{rows}, err
}
func (s *Service) since(days int) string {
	return s.Config.Get().Clock().Start(kernel.AddDays(s.today(), -days))
}

func (s *Service) FindingDetail(ctx context.Context, id string) (FindingRow, error) {
	b, err := s.read(ctx)
	if err != nil {
		return FindingRow{}, err
	}
	f, err := s.Finding(ctx, id)
	if err != nil {
		return FindingRow{}, err
	}
	if f == nil {
		return FindingRow{}, kernel.NotFound("phản ánh")
	}
	who := s.Asker(ctx)
	if !who.Can("site") && !who.Can("safety") && !who.Can("machine") {
		if me, err := s.asPerson(ctx); err != nil || me == nil || f.AssigneeID != me.ID && f.Reporter != who.Name {
			return FindingRow{}, cmp.Or(err, kernel.NotFound("phản ánh"))
		}
	}
	photos, err := s.Photos(ctx, id)
	return b.finding(*f, map[string][]domain.Photo{id: photos}), err
}

type BreakdownList struct {
	Rows []BreakdownRow `json:"rows"`
}

func (s *Service) BreakdownList(ctx context.Context) (BreakdownList, error) {
	out := BreakdownList{[]BreakdownRow{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	list, err := s.Breakdowns(ctx, "", s.since(60))
	if err != nil {
		return out, err
	}
	ids := []string{}
	for _, x := range list {
		ids = append(ids, x.ID)
	}
	photos, err := s.Thumbs(ctx, ids)
	for _, x := range list {
		out.Rows = append(out.Rows, b.breakdown(x, photos))
	}
	return out, err
}

func (s *Service) BreakdownDetail(ctx context.Context, id string) (BreakdownRow, error) {
	b, err := s.read(ctx)
	if err != nil {
		return BreakdownRow{}, err
	}
	x, err := s.breakdown(ctx, id)
	if err != nil {
		return BreakdownRow{}, err
	}
	photos, err := s.Photos(ctx, id)
	return b.breakdown(*x, map[string][]domain.Photo{id: photos}), err
}

// ---------- the day ----------

type RollRow struct {
	PersonID string           `json:"person_id"`
	Name     string           `json:"name"`
	Code     string           `json:"code"`
	Trade    string           `json:"trade"`
	Company  string           `json:"company"`
	Lacking  []string         `json:"lacking"`
	Presence *domain.Presence `json:"presence"`
	Else     string           `json:"else"` // counted on another site that day
}
type RollView struct {
	Day      string    `json:"day"`
	Today    string    `json:"today"`
	SiteID   string    `json:"site_id"`
	Sites    []Ref     `json:"sites"`
	Topic    string    `json:"topic"`
	TopicBy  string    `json:"topic_by"`
	Rows     []RollRow `json:"rows"`
	DayHours float64   `json:"day_hours"`
}

// RollCall is who should be on a site on a day: everybody who belongs there now, and whoever was counted that day.
func (s *Service) RollCall(ctx context.Context, site, on string) (RollView, error) {
	out := RollView{Sites: []Ref{}, Rows: []RollRow{}, DayHours: s.Config.Get().Site.DayHours}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	out.Today = b.today
	out.Day = cmp.Or(kernel.DayOr(on), b.today)
	for _, x := range b.sites {
		if x.State == domain.Running {
			out.Sites = append(out.Sites, Ref{x.ID, x.Name, x.Code})
		}
	}
	if out.SiteID = site; site == "" && len(out.Sites) > 0 {
		out.SiteID = out.Sites[0].ID
	}
	present, err := s.Presence(ctx, "", "", out.Day, out.Day)
	if err != nil {
		return out, err
	}
	was := map[string]domain.Presence{}
	for _, p := range present {
		was[p.PersonID] = p
	}
	for _, p := range b.persons {
		x, counted := was[p.ID]
		if counted && x.SiteID == out.SiteID || p.SiteID == out.SiteID && p.StartDay <= out.Day && !p.Person.Gone(out.Day) {
			r := RollRow{PersonID: p.ID, Name: p.Name, Code: p.Code, Trade: p.Trade, Company: p.Company, Lacking: p.Lacking}
			if counted && x.SiteID == out.SiteID {
				r.Presence = &x
			} else if counted && x.Here {
				r.Else = b.name[x.SiteID]
			}
			out.Rows = append(out.Rows, r)
		}
	}
	slices.SortStableFunc(out.Rows, func(a, b RollRow) int { return strings.Compare(a.Company, b.Company) })
	talks, err := s.Briefings(ctx, out.SiteID, out.Day, out.Day)
	if len(talks) > 0 {
		out.Topic, out.TopicBy = talks[0].Topic, talks[0].By
	}
	return out, err
}

type DiaryWork struct {
	domain.Work
	Quantity float64 `json:"quantity"` // on this day
}
type Count struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}
type DiaryView struct {
	Day      string         `json:"day"`
	Today    string         `json:"today"`
	SiteID   string         `json:"site_id"`
	Site     *SiteRow       `json:"site"`
	Sites    []Ref          `json:"sites"`
	Entry    *domain.Diary  `json:"entry"` // nothing: not written yet
	Works    []DiaryWork    `json:"works"`
	Photos   []domain.Photo `json:"photos"`
	People   []Count        `json:"people"`   // who was there, by trade
	Machines []Count        `json:"machines"` // that were looked at that day, by name
	Topic    string         `json:"topic"`
	Hazards  []FindingRow   `json:"hazards"` // that came in that day
	Written  []string       `json:"written"` // the days of the month with a log
}

// DiaryOf is the log of a site on a day. Who and what was there is counted, not typed again.
func (s *Service) DiaryOf(ctx context.Context, site, on string) (DiaryView, error) {
	out := DiaryView{Sites: []Ref{}, Works: []DiaryWork{}, Photos: []domain.Photo{}, People: []Count{}, Machines: []Count{}, Written: []string{}, Hazards: []FindingRow{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	out.Today = b.today
	out.Day = cmp.Or(kernel.DayOr(on), b.today)
	for _, x := range b.sites {
		out.Sites = append(out.Sites, Ref{x.ID, x.Name, x.Code})
	}
	if out.SiteID = site; site == "" && len(out.Sites) > 0 {
		out.SiteID = out.Sites[0].ID
	}
	if out.SiteID == "" {
		return out, nil
	}
	rows, err := s.siteRows(ctx, b, nil)
	if out.Site, err = find(rows, err, "công trình", func(x SiteRow) bool { return x.ID == out.SiteID }); err != nil {
		return out, err
	}
	month, err := s.Diaries(ctx, out.SiteID, out.Day[:7]+"-01", out.Day[:7]+"-31")
	if err != nil {
		return out, err
	}
	amounts := map[string]float64{}
	for _, d := range month {
		out.Written = append(out.Written, d.Day)
		if d.Day == out.Day {
			out.Entry = &d
			lines, err := s.DiaryLines(ctx, d.ID)
			if err != nil {
				return out, err
			}
			for _, l := range lines {
				amounts[l.WorkID] = l.Quantity
			}
			if out.Photos, err = s.Photos(ctx, d.ID); err != nil {
				return out, err
			}
		}
	}
	works, err := s.Works(ctx, out.SiteID)
	if err != nil {
		return out, err
	}
	for _, w := range works {
		out.Works = append(out.Works, DiaryWork{w, amounts[w.ID]})
	}
	present, err := s.Presence(ctx, out.SiteID, "", out.Day, out.Day)
	if err != nil {
		return out, err
	}
	for _, p := range present {
		if p.Here {
			out.People = count(out.People, cmp.Or(b.who[p.PersonID].Trade, "Khác"))
		}
	}
	checks, err := s.Checks(ctx, "", out.Day, out.Day)
	if err != nil {
		return out, err
	}
	for _, c := range checks {
		if c.SiteID == out.SiteID {
			out.Machines = count(out.Machines, b.what[c.MachineID].Name)
		}
	}
	talks, err := s.Briefings(ctx, out.SiteID, out.Day, out.Day)
	if err != nil {
		return out, err
	}
	if len(talks) > 0 {
		out.Topic = talks[0].Topic
	}
	clock := s.Config.Get().Clock()
	came, err := s.Findings(ctx, out.SiteID, clock.Start(out.Day))
	if err != nil {
		return out, err
	}
	came = slices.DeleteFunc(came, func(f domain.Finding) bool { return clock.Day(f.CreatedAt) != out.Day })
	out.Hazards, err = s.findingRows(ctx, b, came)
	return out, err
}

func count(list []Count, label string) []Count {
	if i := slices.IndexFunc(list, func(c Count) bool { return c.Label == label }); i >= 0 {
		list[i].Count++
	} else {
		list = append(list, Count{label, 1})
	}
	slices.SortStableFunc(list, func(a, b Count) int { return b.Count - a.Count })
	return list
}

// ---------- the month ----------

type ReportRow struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Kind       domain.SiteKind `json:"kind"`
	Progress   float64         `json:"progress"`
	Expected   float64         `json:"expected"`
	Behind     bool            `json:"behind"`
	Days       int             `json:"days"`  // days of work people put in
	Hours      float64         `json:"hours"` // man-hours
	Lost       float64         `json:"lost"`
	Logs       int             `json:"logs"` // days with a log
	Found      int             `json:"found"`
	Closed     int             `json:"closed"`
	Overdue    int             `json:"overdue"`
	Breakdowns int             `json:"breakdowns"`
	Down       float64         `json:"down"`
	RepairCost int64           `json:"repair_cost"`
}
type Report struct {
	Month     string      `json:"month"`
	Rows      []ReportRow `json:"rows"`
	Total     ReportRow   `json:"total"`
	Hours     []DayHours  `json:"hours"`
	SafeHours float64     `json:"safe_hours"`
	SafeSince string      `json:"safe_since"`
}
type DayHours struct {
	Day   string  `json:"day"`
	Hours float64 `json:"hours"`
	Lost  float64 `json:"lost"`
}

func (s *Service) Monthly(ctx context.Context, month string) (Report, error) {
	out := Report{Rows: []ReportRow{}, Hours: []DayHours{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	if kernel.DayOr(month+"-01") == "" {
		month = b.today[:7]
	}
	out.Month = month
	first, clock := month+"-01", s.Config.Get().Clock()
	last := kernel.AddDays(kernel.AddMonths(month, 1)+"-01", -1)
	start, end := clock.Start(first), min(clock.End(last), b.now)
	findings, err := s.Findings(ctx, "", start)
	if err != nil {
		return out, err
	}
	sites, err := s.siteRows(ctx, b, findings)
	if err != nil {
		return out, err
	}
	present, err := s.Presence(ctx, "", "", first, last)
	if err != nil {
		return out, err
	}
	logs, err := s.Diaries(ctx, "", first, last)
	if err != nil {
		return out, err
	}
	repairs, err := s.Breakdowns(ctx, "", start)
	if err != nil {
		return out, err
	}
	at := map[string]*ReportRow{}
	rows := []*ReportRow{}
	for _, x := range sites {
		r := &ReportRow{ID: x.ID, Name: x.Name, Kind: x.Kind, Progress: x.Progress, Expected: x.Expected, Behind: x.Behind}
		at[x.ID], rows = r, append(rows, r)
	}
	yard := &ReportRow{Name: "Bãi công ty"} // machines that broke down on no site
	of := func(id string) *ReportRow {
		if r := at[id]; r != nil {
			return r
		}
		return yard
	}
	days := map[string]*DayHours{}
	for d := first; d <= min(last, b.today); d = kernel.AddDays(d, 1) {
		out.Hours = append(out.Hours, DayHours{Day: d})
	}
	for i := range out.Hours {
		days[out.Hours[i].Day] = &out.Hours[i]
	}
	for _, p := range present {
		r := of(p.SiteID)
		if p.Here {
			r.Days++
		}
		r.Hours, r.Lost = r.Hours+p.Hours, r.Lost+p.Lost
		if d := days[p.Day]; d != nil {
			d.Hours, d.Lost = d.Hours+p.Hours, d.Lost+p.Lost
		}
	}
	for _, d := range logs {
		of(d.SiteID).Logs++
	}
	within := func(stamp string) bool { return stamp >= start && stamp <= end }
	for _, f := range findings {
		r := of(f.SiteID)
		if within(f.CreatedAt) {
			r.Found++
		}
		if f.State == domain.Settled && within(f.ClosedAt) {
			r.Closed++
		}
		if f.Late(b.today) {
			r.Overdue++
		}
	}
	for _, x := range repairs {
		if x.ReportedAt > end {
			continue
		}
		r := of(x.SiteID)
		if within(x.ReportedAt) {
			r.Breakdowns++
		}
		cut := x // only the part of the standstill that lies in this month
		cut.ReportedAt = max(x.ReportedAt, start)
		if cut.DoneAt == "" || cut.DoneAt > end {
			cut.DoneAt = end
		}
		r.Down += cut.Down(b.now)
		if within(x.DoneAt) {
			r.RepairCost += x.Cost
		}
	}
	if yard.Breakdowns > 0 || yard.Down > 0 {
		rows = append(rows, yard)
	}
	t := &out.Total
	for _, r := range rows {
		r.Down = math.Round(r.Down*10) / 10
		out.Rows = append(out.Rows, *r)
		t.Days, t.Hours, t.Lost, t.Logs, t.Found, t.Closed, t.Overdue = t.Days+r.Days, t.Hours+r.Hours, t.Lost+r.Lost, t.Logs+r.Logs, t.Found+r.Found, t.Closed+r.Closed, t.Overdue+r.Overdue
		t.Breakdowns, t.Down, t.RepairCost = t.Breakdowns+r.Breakdowns, math.Round((t.Down+r.Down)*10)/10, t.RepairCost+r.RepairCost
	}
	out.SafeHours, out.SafeSince, err = s.SafeHours(ctx, "")
	return out, err
}

func (s *Service) MonthlyCSV(ctx context.Context, month string) (string, error) {
	r, err := s.Monthly(ctx, month)
	if err != nil {
		return "", err
	}
	costs := s.Asker(ctx).Can("cost")
	head := []any{"Công trình", "Tiến độ (%)", "Kế hoạch (%)", "Ngày công", "Giờ công", "Giờ mất", "Ngày có nhật ký", "Phản ánh an toàn", "Đã đóng", "Quá hạn", "Lần hỏng máy", "Giờ máy dừng"}
	if costs {
		head = append(head, "Chi phí sửa máy")
	}
	var out strings.Builder
	out.WriteString(kernel.CSVRow(head...))
	for _, x := range r.Rows {
		cells := []any{x.Name, x.Progress, x.Expected, x.Days, x.Hours, x.Lost, x.Logs, x.Found, x.Closed, x.Overdue, x.Breakdowns, x.Down}
		if costs {
			cells = append(cells, x.RepairCost)
		}
		out.WriteString(kernel.CSVRow(cells...))
	}
	return out.String(), nil
}

// ---------- about oneself ----------

type Mine struct {
	Today    string            `json:"today"`
	Me       *PersonRow        `json:"me"` // nothing: the account belongs to nobody in the files
	Papers   []domain.Checked  `json:"papers"`
	Machines []MachineRow      `json:"machines"`
	Tasks    []FindingRow      `json:"tasks"`    // hazards to deal with
	Reported []FindingRow      `json:"reported"` // by me
	Topic    string            `json:"topic"`
	Day      *domain.Presence  `json:"day"`
	Days     []domain.Presence `json:"days"`
	Sites    []Ref             `json:"sites"`
}

// Mine is the page of a worker: their machine, what they have to deal with, and their papers.
func (s *Service) Mine(ctx context.Context) (Mine, error) {
	out := Mine{Papers: []domain.Checked{}, Machines: []MachineRow{}, Tasks: []FindingRow{}, Reported: []FindingRow{}, Days: []domain.Presence{}, Sites: []Ref{}}
	b, err := s.read(ctx)
	if err != nil {
		return out, err
	}
	out.Today = b.today
	who := s.Asker(ctx)
	i := slices.IndexFunc(b.persons, func(p PersonRow) bool { return p.UserID == who.ID && who.ID != "" })
	findings, err := s.Findings(ctx, "", s.since(30))
	if err != nil {
		return out, err
	}
	rows, err := s.findingRows(ctx, b, findings)
	if err != nil {
		return out, err
	}
	for _, f := range rows {
		if !f.ByLink && f.Reporter == who.Name {
			out.Reported = append(out.Reported, f)
		}
	}
	if i < 0 {
		return out, nil
	}
	me := b.persons[i]
	out.Me = &me
	if me.SiteID != "" {
		out.Sites = append(out.Sites, Ref{me.SiteID, me.SiteName, ""})
	}
	for _, f := range rows {
		if f.AssigneeID == me.ID && f.State == domain.Fixing {
			out.Tasks = append(out.Tasks, f)
		}
	}
	for _, m := range b.rows {
		if slices.ContainsFunc(m.Operators, func(r Ref) bool { return r.ID == me.ID }) {
			out.Machines = append(out.Machines, m)
		}
	}
	papers, err := s.Papers(ctx, me.ID)
	if err != nil {
		return out, err
	}
	out.Papers = domain.Check(kinds(s.Config.Get().Site.PersonPapers), papers, b.today, int(s.Config.Get().Site.WarnDays))
	if out.Days, err = s.Presence(ctx, "", me.ID, b.today[:7]+"-01", b.today); err != nil {
		return out, err
	}
	if len(out.Days) > 0 && out.Days[0].Day == b.today {
		out.Day = &out.Days[0]
	}
	talks, err := s.Briefings(ctx, me.SiteID, b.today, b.today)
	if me.SiteID != "" && len(talks) > 0 {
		out.Topic = talks[0].Topic
	}
	return out, err
}

// ---------- behind the QR code of a site ----------

// Gate is what somebody without an account sees after scanning the code.
type Gate struct {
	Site  string          `json:"site"`
	Kind  domain.SiteKind `json:"kind"`
	Kinds []string        `json:"kinds"`
	Phone string          `json:"phone"`
}

func (s *Service) byToken(ctx context.Context, token string) (*domain.Site, error) {
	all, err := s.Sites(ctx)
	return find(all, err, "công trình", func(x domain.Site) bool { return x.Token == token && x.State != domain.Over })
}
func (s *Service) GateOf(ctx context.Context, token string) (Gate, error) {
	x, err := s.byToken(ctx, token)
	if err != nil {
		return Gate{}, err
	}
	return Gate{x.Name, x.Kind, s.Config.Get().Site.Hazards, s.Config.Get().Company.Phone}, nil
}

// SentReply tells the sender the number of their report, and nothing about anyone else's.
type SentReply struct {
	Number string `json:"number"`
}

func (s *Service) ReportByLink(ctx context.Context, token string, in FindingInput) (SentReply, error) {
	x, err := s.byToken(ctx, token)
	if err != nil {
		return SentReply{}, err
	}
	if len(in.Photos) > 3 {
		return SentReply{}, kernel.Invalid("Gửi tối đa 3 ảnh.")
	}
	in.SiteID = x.ID
	f, err := s.found(ctx, in, true)
	return SentReply{f.Number}, err
}
