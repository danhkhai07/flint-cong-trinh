package suite

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"flintsoftware.vn/flint-cong-trinh/internal/kernel"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/config"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/database"
	build "flintsoftware.vn/flint-cong-trinh/internal/site/app"
	"flintsoftware.vn/flint-cong-trinh/internal/site/domain"
)

// siteSeed is the part "site" of the sample data. Sites, people and machines go by a key; days are counted from today.
// The daily work of the last month is made up around them.
type siteSeed struct {
	Sites []struct {
		Key     string  `json:"key"`
		Start   int     `json:"start"` // days ago
		Due     int     `json:"due"`   // days from now
		Manager string  `json:"manager"`
		Quiet   bool    `json:"quiet"` // no roll call yet today
		Rain    []int   `json:"rain"`  // days ago
		Log     []entry `json:"log"`   // what the daily log says, over and over
		build.SiteInput
		Works []struct {
			build.WorkInput
			Done float64 `json:"done"` // percent, today
			Live bool    `json:"live"` // still being worked on
		} `json:"works"`
	} `json:"sites"`
	People []struct {
		Key  string `json:"key"`
		Site string `json:"site"`
		User string `json:"user"`
		Ago  int    `json:"ago"`  // came so many days ago
		Away bool   `json:"away"` // today
		papers
		build.PersonInput
	} `json:"people"`
	Machines []struct {
		Key  string   `json:"key"`
		Site string   `json:"site"`
		From string   `json:"from"` // the site it was on before
		Crew []string `json:"crew"`
		Rent int      `json:"rent"` // days left
		Skip bool     `json:"skip"` // not looked at today
		papers
		build.MachineInput
	} `json:"machines"`
	Breakdowns []struct {
		Machine string  `json:"machine"`
		Hours   float64 `json:"hours"` // ago
		Took    float64 `json:"took"`  // hours; zero: not mended yet
		Due     int     `json:"due"`
		Photo   string  `json:"photo"`
		domain.Breakdown
	} `json:"breakdowns"`
	Findings []struct {
		Site     string  `json:"site"`
		Hours    float64 `json:"hours"` // ago
		Assignee string  `json:"assignee"`
		Due      int     `json:"due"`
		Before   string  `json:"before"`
		After    string  `json:"after"`
		domain.Finding
	} `json:"findings"`
	Lost struct {
		Person string  `json:"person"`
		Ago    int     `json:"ago"`
		Hours  float64 `json:"hours"`
	} `json:"lost"`
}
type entry struct {
	Body    string `json:"body"`
	Trouble string `json:"trouble"`
	Photo   string `json:"photo"`
}
type papers struct {
	Lack    []string `json:"lack"`
	Soon    []string `json:"soon"`
	Expired []string `json:"expired"`
}

func (data siteSeed) load(ctx context.Context, s *Site) error {
	cfg := s.Config.Get()
	clock, now := cfg.Clock(), time.Now()
	today := clock.Today()
	ago := func(n int) string { return kernel.AddDays(today, -n) }
	before := func(hours float64) string { return kernel.Stamp(now.Add(-time.Duration(hours * float64(time.Hour)))) }
	shot := func(owner, role, name string) error {
		if name == "" {
			return nil
		}
		return s.SavePhoto(ctx, domain.Photo{ID: kernel.NewID(), OwnerID: owner, Role: role, Thumb: "/samples/" + name + "-s.webp", Image: "/samples/" + name + ".webp"})
	}
	users := map[string]string{"": ""}
	accounts, err := database.All[struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	}](ctx, s.suite.DB, "SELECT id,username FROM users")
	if err != nil {
		return err
	}
	for _, u := range accounts {
		users[u.Username] = u.ID
	}
	documents := func(owner string, list []config.PaperKind, p papers, i int) error {
		for n, k := range list {
			if slices.Contains(p.Lack, k.ID) || !k.Required && i%3 > 0 {
				continue
			}
			from := 40 + (i*37+n*53)%200
			x := domain.Paper{ID: kernel.NewID(), OwnerID: owner, Kind: k.ID, Number: fmt.Sprintf("%02d%04d", n+1, 1200+i*17+n), Issued: ago(from), Expires: ago(from - 365), CreatedAt: kernel.Stamp(now)}
			if slices.Contains(p.Soon, k.ID) {
				x.Issued, x.Expires = ago(365-9-n), kernel.AddDays(today, 9+n)
			}
			if slices.Contains(p.Expired, k.ID) {
				x.Issued, x.Expires = ago(365+6+n), ago(6+n)
			}
			if err := s.SavePaper(ctx, x); err != nil {
				return err
			}
		}
		return nil
	}

	sites, people, machines, names := map[string]string{"": ""}, map[string]string{"": ""}, map[string]string{}, map[string]string{}
	for i, x := range data.Sites {
		in := x.SiteInput
		in.StartDay, in.DueDay = ago(x.Start), kernel.AddDays(today, x.Due)
		if sites[x.Key], err = s.PutSite(ctx, "", in); err != nil {
			return fmt.Errorf("sample site %s: %w", in.Name, err)
		}
		all, err := s.Sites(ctx)
		if err != nil {
			return err
		}
		for _, one := range all { // the order of the sample, and a link that can be printed in a guide
			if one.ID == sites[x.Key] {
				one.CreatedAt, one.Token = kernel.Stamp(now.Add(time.Duration(i-1000)*time.Hour)), fmt.Sprintf("mau-%s", x.Key)
				if err := s.SaveSite(ctx, one); err != nil {
					return err
				}
			}
		}
	}
	for i, x := range data.People {
		in := x.PersonInput
		in.CitizenID, in.Phone, in.UserID, in.StartDay, in.SiteID = fmt.Sprintf("0000000%05d", 10101+i*7), fmt.Sprintf("0900 000 %03d", 100+i), users[x.User], ago(cmp.Or(x.Ago, 60+i*7%150)), sites[x.Site]
		id, err := s.PutPerson(ctx, "", in)
		if err != nil {
			return fmt.Errorf("sample person %s: %w", in.Name, err)
		}
		people[cmp.Or(x.Key, in.Name)], names[id] = id, in.Name
		if err := documents(id, cfg.Site.PersonPapers, x.papers, i); err != nil {
			return err
		}
	}
	for _, x := range data.Sites {
		in := x.SiteInput
		in.StartDay, in.DueDay, in.ManagerID = ago(x.Start), kernel.AddDays(today, x.Due), people[x.Manager]
		if _, err := s.PutSite(ctx, sites[x.Key], in); err != nil {
			return err
		}
	}
	for i, x := range data.Machines {
		in := x.MachineInput
		in.SiteID, in.Active = sites[cmp.Or(x.From, x.Site)], true
		for _, k := range x.Crew {
			if people[k] == "" {
				return fmt.Errorf("sample machine %s: nobody called %s", in.Name, k)
			}
			in.Operators = append(in.Operators, people[k])
		}
		if x.Rent != 0 {
			in.RentedUntil = kernel.AddDays(today, x.Rent)
		}
		id, err := s.PutMachine(ctx, "", in)
		if err != nil {
			return fmt.Errorf("sample machine %s: %w", in.Name, err)
		}
		machines[x.Key] = id
		moves, err := s.Moves(ctx, id)
		if err != nil {
			return err
		}
		for _, m := range moves {
			m.Day = ago(90 + i*3)
			if err := s.SaveMove(ctx, m); err != nil {
				return err
			}
		}
		if x.From != "" {
			if err := s.Move(ctx, build.MoveInput{Machines: []string{id}, SiteID: sites[x.Site], Day: ago(18 + i)}); err != nil {
				return err
			}
		}
		if err := documents(id, cfg.Site.MachinePapers, x.papers, i); err != nil {
			return err
		}
	}

	if err := data.month(ctx, s, sites, people, machines); err != nil {
		return err
	}
	for i, x := range data.Breakdowns {
		b := x.Breakdown
		b.ID, b.MachineID, b.Number, b.ReportedAt = kernel.NewID(), machines[x.Machine], fmt.Sprintf("%s%04d", s.suite.numbers.Prefix("breakdown"), i+1), before(x.Hours)
		all, err := s.Machines(ctx)
		if err != nil {
			return err
		}
		for _, m := range all {
			if m.ID == b.MachineID {
				b.SiteID = m.SiteID
			}
		}
		if b.State != domain.Waiting {
			b.DueDay = kernel.AddDays(today, x.Due)
		}
		if x.Took > 0 {
			b.DoneAt, b.Progress = before(x.Hours-x.Took), 100
		}
		b.Method = cmp.Or(b.Method, "own")
		if err := s.SaveBreakdown(ctx, b); err != nil {
			return err
		}
		if err := shot(b.ID, build.Before, x.Photo); err != nil {
			return err
		}
	}
	for i, x := range data.Findings {
		f := x.Finding
		f.ID, f.SiteID, f.Number, f.CreatedAt, f.AssigneeID = kernel.NewID(), sites[x.Site], fmt.Sprintf("%s%04d", s.suite.numbers.Prefix("finding"), i+1), before(x.Hours), people[x.Assignee]
		if f.AssigneeID != "" {
			f.DueDay = kernel.AddDays(today, x.Due)
		}
		if f.State == domain.Fixed || f.State == domain.Settled {
			f.FixedBy, f.FixedAt = names[f.AssigneeID], before(x.Hours*.3)
		}
		if f.State == domain.Settled || f.State == domain.Refused {
			f.ClosedAt = before(x.Hours * .2)
		}
		if err := s.SaveFinding(ctx, f); err != nil {
			return err
		}
		if err := shot(f.ID, build.Before, x.Before); err != nil {
			return err
		}
		if err := shot(f.ID, build.After, x.After); err != nil {
			return err
		}
	}
	return nil
}

// days is how far back the sample goes, day by day.
const days = 34

// month writes the roll calls, talks, looks at machines and daily logs. What was built before that is one entry, the way
// a client starts halfway through a site.
func (data siteSeed) month(ctx context.Context, s *Site, sites, people, machines map[string]string) error {
	cfg := s.Config.Get()
	clock := cfg.Clock()
	today, now := clock.Today(), kernel.Now()
	workday := func(day string) bool { t, _ := time.Parse("2006-01-02", day); return t.Weekday() != time.Sunday }
	list := []string{}
	for n := days; n >= 0; n-- {
		if d := kernel.AddDays(today, -n); workday(d) || n == 0 {
			list = append(list, d)
		}
	}
	for si, x := range data.Sites {
		id := sites[x.Key]
		works, err := s.Works(ctx, id)
		if err != nil {
			return err
		}
		if len(works) == 0 {
			for _, w := range x.Works {
				in := w.WorkInput
				in.SiteID = id
				if _, err := s.PutWork(ctx, "", in); err != nil {
					return err
				}
			}
			if works, err = s.Works(ctx, id); err != nil {
				return err
			}
		}
		opening := []domain.DiaryLine{}
		for i, w := range x.Works {
			share := w.Done / 100
			if w.Live { // the last month did part of it
				share *= .78
			}
			if q := math.Round(works[i].Planned * share); q > 0 {
				opening = append(opening, domain.DiaryLine{WorkID: works[i].ID, Quantity: q})
			}
		}
		by := ""
		all, err := s.People(ctx)
		if err != nil {
			return err
		}
		for _, p := range all {
			if p.ID == people[x.Manager] {
				by = p.Name
			}
		}
		first := kernel.AddDays(today, -days-1)
		if err := s.SaveDiary(ctx, domain.Diary{ID: kernel.NewID(), SiteID: id, Day: first, Weather: "Nắng", Body: "Khối lượng đã làm trước khi dùng phần mềm.", By: by, At: clock.At(first, "17:00:00")}, opening); err != nil {
			return err
		}
		for di, day := range list {
			if day == today && (x.Quiet || x.State == domain.Paused) {
				continue
			}
			if x.State == domain.Paused && di > 8 {
				break
			}
			here := 0
			for pi, p := range data.People {
				if p.Site != x.Key || cmp.Or(p.Ago, 99) < kernel.DaysBetween(day, today) {
					continue
				}
				r := domain.Presence{Day: day, PersonID: people[cmp.Or(p.Key, p.Name)], SiteID: id, Here: (pi*7+di*5)%23 != 0, Hours: cfg.Site.DayHours, By: by}
				if day == today {
					r.Here = !p.Away
				}
				if (pi+di)%9 == 0 {
					r.Hours += 2
				}
				if r.Briefed = r.Here && (pi+di)%17 != 0; !r.Here {
					r.Hours, r.Reason = 0, []string{"Nghỉ phép", "Ốm", "Việc nhà"}[(pi+di)%3]
				}
				if cmp.Or(p.Key, p.Name) == data.Lost.Person && kernel.DaysBetween(day, today) == data.Lost.Ago {
					r.Here, r.Reason, r.Hours, r.Lost = true, "Trượt chân, sơ cứu tại chỗ", r.Hours-data.Lost.Hours, data.Lost.Hours
				}
				if err := s.SavePresence(ctx, r); err != nil {
					return err
				}
				here++
			}
			if here > 0 && len(cfg.Site.Topics) > 0 {
				if err := s.SaveBriefing(ctx, domain.Briefing{SiteID: id, Day: day, Topic: cfg.Site.Topics[(di+si)%len(cfg.Site.Topics)], By: by, At: clock.At(day, "06:45:00")}); err != nil {
					return err
				}
			}
			if day == today && si != 0 || len(x.Log) == 0 { // the logs of today are still to be written, but for one
				continue
			}
			e := x.Log[di%len(x.Log)]
			d := domain.Diary{ID: kernel.NewID(), SiteID: id, Day: day, Weather: cfg.Site.Weathers[(di*3+si)%2], Body: e.Body, By: by, At: min(clock.At(day, "17:20:00"), now)}
			if slices.Contains(x.Rain, kernel.DaysBetween(day, today)) {
				d.Weather = "Mưa to"
				d.Trouble = "Mưa to từ trưa, dừng việc ngoài trời hai giờ."
			}
			if di%len(x.Log) == di%7 && e.Trouble != "" {
				d.Trouble = e.Trouble
			}
			lines := []domain.DiaryLine{}
			for i, w := range x.Works {
				if w.Live && (di+i)%2 == 0 {
					each := works[i].Planned * w.Done / 100 * .22 / (float64(len(list)) / 2)
					if q := math.Round(each * (.8 + float64((di*7+i*3)%5)/10)); q > 0 {
						lines = append(lines, domain.DiaryLine{WorkID: works[i].ID, Quantity: q})
					}
				}
			}
			if err := s.SaveDiary(ctx, d, lines); err != nil {
				return err
			}
			if e.Photo != "" && len(list)-di < 14 {
				if err := s.SavePhoto(ctx, domain.Photo{ID: kernel.NewID(), OwnerID: d.ID, Role: build.Shot, Thumb: "/samples/" + e.Photo + "-s.webp", Image: "/samples/" + e.Photo + ".webp"}); err != nil {
					return err
				}
			}
		}
	}
	all, err := s.Machines(ctx)
	if err != nil {
		return err
	}
	for i, x := range data.Machines {
		for _, m := range all {
			if m.ID != machines[x.Key] || m.SiteID == "" {
				continue
			}
			for di, day := range list {
				if day == today && x.Skip || (di+i*2)%19 == 5 && day != today {
					continue
				}
				c := domain.MachineCheck{ID: kernel.NewID(), MachineID: m.ID, SiteID: m.SiteID, Day: day, Hours: math.Max(0, m.Hours-float64(len(list)-1-di)*7), By: "Ca vận hành", At: min(clock.At(day, "06:30:00"), now)}
				if len(x.Crew) > 0 {
					for _, p := range data.People {
						if cmp.Or(p.Key, p.Name) == x.Crew[di%len(x.Crew)] {
							c.By = p.Name
						}
					}
				}
				if (di*5+i)%37 == 0 && day != today {
					c.Bad = cfg.Site.Checklist[(di+i)%len(cfg.Site.Checklist)]
				}
				if err := s.SaveCheck(ctx, c); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
