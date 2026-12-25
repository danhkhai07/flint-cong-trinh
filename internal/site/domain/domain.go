// Package domain holds the rules of running construction sites: how far a site has come, who and what may work on it,
// and how a hazard or a broken machine gets from being reported to being settled.
package domain

import (
	"math"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-cong-trinh/internal/kernel"
)

// SiteKind is what is being built. It picks the picture of the site.
type SiteKind string

var SiteKinds = []SiteKind{"tower", "pit", "bridge", "factory", "road", "house"}

type SiteState string

const (
	Running SiteState = "running"
	Paused  SiteState = "paused"
	Over    SiteState = "done"
)

var SiteStates = []SiteState{Running, Paused, Over}

type Site struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Kind      SiteKind  `json:"kind"`
	Address   string    `json:"address"`
	Client    string    `json:"client"`
	StartDay  string    `json:"start_day"`
	DueDay    string    `json:"due_day"`
	ManagerID string    `json:"manager_id"` // the person in charge on site
	State     SiteState `json:"state"`
	Token     string    `json:"token"` // of the link behind the QR code for reporting hazards
	CreatedAt string    `json:"created_at"`
}

// Work is one item of what has to be built (hạng mục), measured in its own unit.
type Work struct {
	ID       string  `json:"id"`
	SiteID   string  `json:"site_id"`
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	Planned  float64 `json:"planned"`
	Weight   float64 `json:"weight"` // its share of the site
	Position int     `json:"position"`
	Done     float64 `json:"done"` // the sum of the daily logs
}

// Share is how much of an item is done, in percent. Doing more than planned does not make up for another item.
func (w Work) Share() float64 {
	if w.Planned <= 0 {
		return 0
	}
	return math.Min(100, w.Done/w.Planned*100)
}

// Progress is how far a site has come, in percent: its items by their weight.
func Progress(works []Work) float64 {
	var done, all float64
	for _, w := range works {
		done, all = done+w.Weight*w.Share(), all+w.Weight
	}
	if all == 0 {
		return 0
	}
	return math.Round(done/all*10) / 10
}

// Expected is how far a site should have come if the work were spread evenly over its time.
func (s Site) Expected(today string) float64 {
	if s.StartDay == "" || s.DueDay == "" || s.DueDay <= s.StartDay {
		return 0
	}
	gone := float64(kernel.DaysBetween(s.StartDay, today)) / float64(kernel.DaysBetween(s.StartDay, s.DueDay))
	return math.Round(math.Max(0, math.Min(1, gone))*1000) / 10
}

// Behind reports whether a site is late: past its day, or further behind the even pace than is overlooked.
func (s Site) Behind(progress, slack float64, today string) bool {
	return s.State == Running && progress < 100 && (s.DueDay != "" && today > s.DueDay || progress < s.Expected(today)-slack)
}

// Person is a worker or an engineer, on the payroll or of a subcontractor. The citizen number names a person for good:
// whoever comes back is the same person with the same history.
type Person struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	CitizenID string `json:"citizen_id"` // số CCCD
	Phone     string `json:"phone"`
	Trade     string `json:"trade"`
	Company   string `json:"company"` // the subcontractor; empty: our own
	SiteID    string `json:"site_id"`
	UserID    string `json:"user_id"`
	StartDay  string `json:"start_day"`
	EndDay    string `json:"end_day"` // the last day of work
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

// Gone reports whether somebody has stopped working here.
func (p Person) Gone(today string) bool { return p.EndDay != "" && p.EndDay < today }

// CitizenID reads a citizen number: twelve digits, or the nine of an old card.
func CitizenID(value string) (string, error) {
	digits := strings.NewReplacer(" ", "", ".", "", "-", "").Replace(strings.TrimSpace(value))
	if (len(digits) != 12 && len(digits) != 9) || strings.Trim(digits, "0123456789") != "" {
		return "", kernel.Invalid("Số CCCD gồm 12 chữ số.")
	}
	return digits, nil
}

// MachineKind picks the picture of a machine.
type MachineKind string

var MachineKinds = []MachineKind{"excavator", "drill", "grab", "crawler", "tower", "dozer", "loader", "roller", "dump", "mixer", "pump", "generator"}

type Machine struct {
	ID           string      `json:"id"`
	Code         string      `json:"code"`
	Name         string      `json:"name"`
	Kind         MachineKind `json:"kind"`
	Model        string      `json:"model"`
	Plate        string      `json:"plate"`
	Owner        string      `json:"owner"` // whom it is rented from; empty: our own
	RentedUntil  string      `json:"rented_until"`
	SiteID       string      `json:"site_id"`
	Hours        float64     `json:"hours"`         // on the meter
	ServiceEvery float64     `json:"service_every"` // hours between services; zero: none
	ServicedAt   float64     `json:"serviced_at"`   // on the meter, at the last service
	Note         string      `json:"note"`
	Active       bool        `json:"active"`
	CreatedAt    string      `json:"created_at"`
}

// ServiceIn is how many hours are left until the next service, below zero when it is overdue.
func (m Machine) ServiceIn() (float64, bool) {
	return m.ServicedAt + m.ServiceEvery - m.Hours, m.ServiceEvery > 0
}

// MostOperators is how many people can be put on one machine.
const MostOperators = 4

// Move is one stay of a person or a machine on a site, from a day until the next move.
type Move struct {
	ID        string `json:"id"`
	OwnerID   string `json:"owner_id"`
	SiteID    string `json:"site_id"`
	Day       string `json:"day"`
	By        string `json:"by"`
	CreatedAt string `json:"created_at"`
}

// Paper is a document that a person or a machine has to carry. A new one of the same kind takes the place of the old.
type Paper struct {
	ID        string `json:"id"`
	OwnerID   string `json:"owner_id"`
	Kind      string `json:"kind"`
	Number    string `json:"number"`
	Issued    string `json:"issued"`
	Expires   string `json:"expires"` // empty: never
	CreatedAt string `json:"created_at"`
}

type PaperState string

const (
	Valid   PaperState = "valid"
	Soon    PaperState = "soon" // runs out within the days of warning
	Expired PaperState = "expired"
	Missing PaperState = "missing"
)

var PaperStates = []PaperState{Valid, Soon, Expired, Missing}

// Kind is a sort of paper the client works with.
type Kind struct {
	ID, Label string
	Required  bool
}

// Checked is one sort of paper with what somebody has of it.
type Checked struct {
	Kind     string     `json:"kind"`
	Label    string     `json:"label"`
	Required bool       `json:"required"`
	State    PaperState `json:"state"`
	Paper    *Paper     `json:"paper"`
}

// Check holds somebody's papers against what is asked for. The newest of each kind counts.
func Check(kinds []Kind, papers []Paper, today string, warn int) []Checked {
	out := []Checked{}
	for _, k := range kinds {
		c := Checked{Kind: k.ID, Label: k.Label, Required: k.Required, State: Missing}
		for _, p := range papers {
			if p.Kind == k.ID && (c.Paper == nil || newer(p, *c.Paper)) {
				c.Paper = &p
			}
		}
		if p := c.Paper; p != nil {
			switch {
			case p.Expires != "" && p.Expires < today:
				c.State = Expired
			case p.Expires != "" && p.Expires <= kernel.AddDays(today, warn):
				c.State = Soon
			default:
				c.State = Valid
			}
		}
		out = append(out, c)
	}
	return out
}
func newer(a, b Paper) bool {
	if a.Issued != b.Issued {
		return a.Issued > b.Issued
	}
	return a.CreatedAt >= b.CreatedAt
}

// Lacking names the required papers that are not there or have run out: nobody with an entry here may work.
func Lacking(list []Checked) []string {
	out := []string{}
	for _, c := range list {
		if c.Required && (c.State == Missing || c.State == Expired) {
			out = append(out, c.Label)
		}
	}
	return out
}

// RunningOut names the required papers that will soon have to be renewed.
func RunningOut(list []Checked) []string {
	out := []string{}
	for _, c := range list {
		if c.Required && c.State == Soon {
			out = append(out, c.Label)
		}
	}
	return out
}

// ---------- machines that break ----------

type RepairState string

const (
	Waiting   RepairState = "waiting" // reported, nobody has looked at it yet
	Repairing RepairState = "repairing"
	Repaired  RepairState = "done"
)

var RepairStates = []RepairState{Waiting, Repairing, Repaired}

// Method is who mends it: our own people, a mechanic who is called in, or a workshop that takes all of it on.
type Method string

var Methods = []Method{"own", "mechanic", "workshop"}

type Breakdown struct {
	ID         string      `json:"id"`
	Number     string      `json:"number"`
	MachineID  string      `json:"machine_id"`
	SiteID     string      `json:"site_id"`
	Problem    string      `json:"problem"`
	Stopped    bool        `json:"stopped"` // the machine cannot work
	ReportedBy string      `json:"reported_by"`
	ReportedAt string      `json:"reported_at"`
	State      RepairState `json:"state"`
	Cause      string      `json:"cause"`
	Method     Method      `json:"method"`
	Vendor     string      `json:"vendor"`
	DueDay     string      `json:"due_day"`
	Estimate   int64       `json:"estimate"`
	Progress   int         `json:"progress"`
	DoneAt     string      `json:"done_at"`
	Cost       int64       `json:"cost"`
	Result     string      `json:"result"`
}

// Down is how many hours a machine stood still, until now while it is not mended.
func (b Breakdown) Down(now string) float64 {
	if !b.Stopped {
		return 0
	}
	from, _ := time.Parse(time.RFC3339, b.ReportedAt)
	end := b.DoneAt
	if end == "" {
		end = now
	}
	to, _ := time.Parse(time.RFC3339, end)
	return math.Round(math.Max(0, to.Sub(from).Hours())*10) / 10
}

// Step reads how far a repair has come. Mended is said by finishing the repair, with what it cost.
func Step(percent int) error {
	if !slices.Contains([]int{0, 25, 50, 75}, percent) {
		return kernel.Invalid("Tiến độ sửa là 0, 25, 50 hoặc 75%%. Xong hẳn thì bấm Sửa xong.")
	}
	return nil
}

// ---------- hazards ----------

type FindingState string

const (
	Reported FindingState = "new"
	Fixing   FindingState = "fixing"
	Fixed    FindingState = "fixed"  // says who was asked to; somebody else has to look
	Settled  FindingState = "closed" // looked at and found good
	Refused  FindingState = "refused"
)

var FindingStates = []FindingState{Reported, Fixing, Fixed, Settled, Refused}

type Finding struct {
	ID         string       `json:"id"`
	Number     string       `json:"number"`
	SiteID     string       `json:"site_id"`
	Kind       string       `json:"kind"`
	Place      string       `json:"place"`
	What       string       `json:"what"`
	Danger     bool         `json:"danger"` // work there has to stop
	Reporter   string       `json:"reporter"`
	Phone      string       `json:"phone"`
	ByLink     bool         `json:"by_link"` // sent by the QR code, without an account
	State      FindingState `json:"state"`
	AssigneeID string       `json:"assignee_id"`
	DueDay     string       `json:"due_day"`
	Fix        string       `json:"fix"`
	FixedBy    string       `json:"fixed_by"`
	FixedAt    string       `json:"fixed_at"`
	Answer     string       `json:"answer"`
	ClosedBy   string       `json:"closed_by"`
	ClosedAt   string       `json:"closed_at"`
	CreatedAt  string       `json:"created_at"`
}

// Open reports whether something still has to be done about a hazard.
func (f Finding) Open() bool { return f.State == Reported || f.State == Fixing || f.State == Fixed }

// Late reports whether whoever was asked to has not dealt with it in time.
func (f Finding) Late(today string) bool {
	return f.State == Fixing && f.DueDay != "" && f.DueDay < today
}

var moves = map[FindingState][]FindingState{Reported: {Fixing, Refused}, Fixing: {Fixing, Fixed}, Fixed: {Fixing, Settled}}

// Move takes a hazard one step on. A hazard cannot be closed before somebody says that it is dealt with.
func (f *Finding) Move(to FindingState) error {
	if !slices.Contains(moves[f.State], to) {
		return kernel.Invalid("Phản ánh này đã được xử lý ở bước khác, hãy tải lại trang.")
	}
	f.State = to
	return nil
}

// ---------- the day ----------

// Presence is one person on one day.
type Presence struct {
	Day      string  `json:"day"`
	PersonID string  `json:"person_id"`
	SiteID   string  `json:"site_id"`
	Here     bool    `json:"here"`
	Hours    float64 `json:"hours"`
	Lost     float64 `json:"lost"` // hours lost to an accident
	Briefed  bool    `json:"briefed"`
	Reason   string  `json:"reason"`
	By       string  `json:"by"`
}

// Briefing is the talk about safety before work starts (TBM, họp đầu giờ).
type Briefing struct {
	SiteID string `json:"site_id"`
	Day    string `json:"day"`
	Topic  string `json:"topic"`
	By     string `json:"by"`
	At     string `json:"at"`
}

// MachineCheck is the look at a machine before it starts.
type MachineCheck struct {
	ID        string  `json:"id"`
	MachineID string  `json:"machine_id"`
	SiteID    string  `json:"site_id"`
	Day       string  `json:"day"`
	Hours     float64 `json:"hours"`
	Bad       string  `json:"bad"` // what was not in order, empty when all was
	Note      string  `json:"note"`
	By        string  `json:"by"`
	At        string  `json:"at"`
}

// Diary is the log of one site on one day (nhật ký thi công).
type Diary struct {
	ID      string `json:"id"`
	SiteID  string `json:"site_id"`
	Day     string `json:"day"`
	Weather string `json:"weather"`
	Body    string `json:"body"`
	Trouble string `json:"trouble"`
	By      string `json:"by"`
	At      string `json:"at"`
}
type DiaryLine struct {
	WorkID   string  `json:"work_id"`
	Quantity float64 `json:"quantity"`
}

// Photo is kept twice: small for lists, large to look at.
type Photo struct {
	ID      string `json:"id"`
	OwnerID string `json:"owner_id"`
	Role    string `json:"role"` // what it shows: see Roles of photos in app
	Thumb   string `json:"thumb"`
	Image   string `json:"image"`
}
