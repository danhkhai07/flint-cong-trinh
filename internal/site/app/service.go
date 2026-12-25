package app

import (
	"cmp"
	"context"
	"math"
	"regexp"
	"slices"
	"strings"

	"flintsoftware.vn/flint-cong-trinh/internal/kernel"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/config"
	"flintsoftware.vn/flint-cong-trinh/internal/site/domain"
)

func (s *Service) today() string { return s.Config.Get().Clock().Today() }

func (s *Service) site(ctx context.Context, id string) (*domain.Site, error) {
	all, err := s.Sites(ctx)
	return find(all, err, "công trình", func(x domain.Site) bool { return x.ID == id })
}
func (s *Service) person(ctx context.Context, id string) (*domain.Person, error) {
	all, err := s.People(ctx)
	return find(all, err, "người này", func(x domain.Person) bool { return x.ID == id })
}
func (s *Service) machine(ctx context.Context, id string) (*domain.Machine, error) {
	all, err := s.Machines(ctx)
	return find(all, err, "máy này", func(x domain.Machine) bool { return x.ID == id })
}
func (s *Service) breakdown(ctx context.Context, id string) (*domain.Breakdown, error) {
	all, err := s.Breakdowns(ctx, "", "")
	return find(all, err, "phiếu sửa máy", func(x domain.Breakdown) bool { return x.ID == id })
}
func find[T any](all []T, err error, what string, is func(T) bool) (*T, error) {
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(all, is); i >= 0 {
		return &all[i], nil
	}
	return nil, kernel.NotFound(what)
}

// working is a site that is not over: nothing is written on a site that is.
func (s *Service) working(ctx context.Context, id string) (*domain.Site, error) {
	if id == "" {
		return nil, kernel.Invalid("Chọn công trình.")
	}
	x, err := s.site(ctx, id)
	if err == nil && x.State == domain.Over {
		err = kernel.Invalid("%s đã hoàn thành, không ghi thêm được.", x.Name)
	}
	return x, err
}

// written reads a day that work is written down for: today or before.
func (s *Service) written(day string) (string, error) {
	if day == "" {
		return s.today(), nil
	}
	d := kernel.DayOr(day)
	if d == "" {
		return "", kernel.Invalid("Ngày không hợp lệ.")
	}
	if d > s.today() {
		return "", kernel.Invalid("Chưa tới ngày này, chưa ghi được.")
	}
	return d, nil
}

func day(value, label string) (string, error) {
	d := kernel.DayOr(value)
	if value != "" && d == "" {
		return "", kernel.Invalid("%s không hợp lệ.", label)
	}
	return d, nil
}

func amount(value kernel.Num, label string, most float64) (float64, error) {
	if !value.Filled() {
		return 0, nil
	}
	v, ok := value.Within(0, most)
	if !ok {
		return 0, kernel.Invalid("%s không hợp lệ.", label)
	}
	return math.Round(v*1000) / 1000, nil
}

// ---------- photos ----------

// PhotoInput is a photo as the phone sends it, already made small.
type PhotoInput struct {
	Thumb string `json:"thumb"`
	Image string `json:"image"`
}

// What photos show.
const (
	Before = "before"
	After  = "after"
	Shot   = "shot"
)

var picture = regexp.MustCompile(`^data:image/(jpeg|png|webp);base64,[A-Za-z0-9+/]+=*$`)
var sample = regexp.MustCompile(`^/samples/[a-z0-9-]+\.webp$`) // the photos of the demo

func (s *Service) keep(ctx context.Context, owner, role string, photos []PhotoInput) error {
	if len(photos) > 6 {
		return kernel.Invalid("Mỗi lần gửi tối đa 6 ảnh.")
	}
	for _, p := range photos {
		for text, most := range map[string]int{p.Thumb: 60_000, p.Image: 480_000} {
			if len(text) > most || !picture.MatchString(text) && !sample.MatchString(text) {
				return kernel.Invalid("Không đọc được ảnh, hãy chụp lại.")
			}
		}
		if err := s.SavePhoto(ctx, domain.Photo{ID: kernel.NewID(), OwnerID: owner, Role: role, Thumb: p.Thumb, Image: p.Image}); err != nil {
			return err
		}
	}
	return nil
}

// ---------- sites ----------

type SiteInput struct {
	Name      string           `json:"name"`
	Kind      domain.SiteKind  `json:"kind"`
	Address   string           `json:"address"`
	Client    string           `json:"client"`
	StartDay  string           `json:"start_day"`
	DueDay    string           `json:"due_day"`
	ManagerID string           `json:"manager_id"`
	State     domain.SiteState `json:"state"`
}

func (s *Service) PutSite(ctx context.Context, id string, in SiteInput) (string, error) {
	x := &domain.Site{ID: id, State: domain.Running, CreatedAt: kernel.Now()}
	var err error
	if id != "" {
		if x, err = s.site(ctx, id); err != nil {
			return "", err
		}
	}
	var f kernel.Fields
	x.Name, x.Address, x.Client = f.Required(in.Name, "tên công trình", 160), f.Text(in.Address, "Địa chỉ", 240), f.Text(in.Client, "Chủ đầu tư", 160)
	if f.Err != nil {
		return "", f.Err
	}
	if !slices.Contains(domain.SiteKinds, in.Kind) {
		return "", kernel.Invalid("Chọn loại công trình.")
	}
	x.Kind = in.Kind
	if x.StartDay, err = day(in.StartDay, "Ngày khởi công"); err != nil {
		return "", err
	}
	x.StartDay = cmp.Or(x.StartDay, s.today())
	if x.DueDay, err = day(in.DueDay, "Ngày hoàn thành"); err != nil {
		return "", err
	}
	if x.DueDay != "" && x.DueDay <= x.StartDay {
		return "", kernel.Invalid("Ngày hoàn thành phải sau ngày khởi công.")
	}
	if in.ManagerID != "" {
		if _, err := s.person(ctx, in.ManagerID); err != nil {
			return "", err
		}
	}
	x.ManagerID = in.ManagerID
	if in.State != "" {
		if !slices.Contains(domain.SiteStates, in.State) {
			return "", kernel.Invalid("Trạng thái không hợp lệ.")
		}
		if in.State == domain.Over && x.State != domain.Over {
			if err := s.empty(ctx, x); err != nil {
				return "", err
			}
		}
		x.State = in.State
	}
	if id == "" {
		x.ID, x.Token = kernel.NewID(), strings.ReplaceAll(kernel.NewID(), "-", "")[:16]
		if x.Code, err = s.Next(ctx, "site"); err != nil {
			return "", err
		}
	}
	return x.ID, s.SaveSite(ctx, *x)
}

// empty refuses to finish a site while people or machines are still counted there.
func (s *Service) empty(ctx context.Context, x *domain.Site) error {
	people, err := s.People(ctx)
	if err != nil {
		return err
	}
	machines, err := s.Machines(ctx)
	if err != nil {
		return err
	}
	nPeople, nMachines := 0, 0
	for _, p := range people {
		if p.SiteID == x.ID && !p.Gone(s.today()) {
			nPeople++
		}
	}
	for _, m := range machines {
		if m.SiteID == x.ID && m.Active {
			nMachines++
		}
	}
	if nPeople+nMachines > 0 {
		return kernel.Invalid("Công trình còn %d người và %d máy. Chuyển đi hết rồi mới kết thúc được.", nPeople, nMachines)
	}
	return nil
}

type WorkInput struct {
	SiteID  string     `json:"site_id"`
	Name    string     `json:"name"`
	Unit    string     `json:"unit"`
	Planned kernel.Num `json:"planned"`
	Weight  kernel.Num `json:"weight"`
}

func (s *Service) PutWork(ctx context.Context, id string, in WorkInput) (string, error) {
	all, err := s.Works(ctx, "")
	if err != nil {
		return "", err
	}
	w := &domain.Work{ID: kernel.NewID(), SiteID: in.SiteID}
	if id != "" {
		if w, err = find(all, nil, "hạng mục", func(x domain.Work) bool { return x.ID == id }); err != nil {
			return "", err
		}
	} else {
		for _, x := range all {
			if x.SiteID == in.SiteID {
				w.Position = max(w.Position, x.Position+1)
			}
		}
	}
	if _, err := s.working(ctx, w.SiteID); err != nil {
		return "", err
	}
	var f kernel.Fields
	w.Name, w.Unit = f.Required(in.Name, "tên hạng mục", 160), f.Required(in.Unit, "đơn vị", 20)
	if f.Err != nil {
		return "", f.Err
	}
	if w.Planned, err = amount(in.Planned, "Khối lượng", 1e9); err != nil || w.Planned == 0 {
		return "", cmp.Or(err, kernel.Invalid("Nhập khối lượng phải làm."))
	}
	if w.Weight, err = amount(in.Weight.Or(1), "Tỷ trọng", 1000); err != nil || w.Weight == 0 {
		return "", cmp.Or(err, kernel.Invalid("Tỷ trọng phải lớn hơn 0."))
	}
	return w.ID, s.SaveWork(ctx, *w)
}

func (s *Service) RemoveWork(ctx context.Context, id string) error {
	all, err := s.Works(ctx, "")
	w, err := find(all, err, "hạng mục", func(x domain.Work) bool { return x.ID == id })
	if err != nil {
		return err
	}
	if w.Done > 0 {
		return kernel.Invalid("Hạng mục đã có khối lượng trong nhật ký, không xóa được.")
	}
	return s.DropWork(ctx, id)
}

// ---------- people ----------

type PersonInput struct {
	Name      string `json:"name"`
	CitizenID string `json:"citizen_id"`
	Phone     string `json:"phone"`
	Trade     string `json:"trade"`
	Company   string `json:"company"`
	SiteID    string `json:"site_id"`
	UserID    string `json:"user_id"`
	StartDay  string `json:"start_day"`
	EndDay    string `json:"end_day"`
	Note      string `json:"note"`
}

// PutPerson saves somebody. A citizen number that is already known is the same person: who left before comes back to
// their old file instead of getting a second one.
func (s *Service) PutPerson(ctx context.Context, id string, in PersonInput) (string, error) {
	citizen, err := domain.CitizenID(in.CitizenID)
	if err != nil {
		return "", err
	}
	all, err := s.People(ctx)
	if err != nil {
		return "", err
	}
	p := &domain.Person{ID: kernel.NewID(), CreatedAt: kernel.Now()}
	isNew := id == ""
	for i := range all {
		if all[i].CitizenID == citizen && all[i].ID != id {
			if !isNew || !all[i].Gone(s.today()) {
				return "", kernel.Invalid("Số CCCD này là của %s, mã %s.", all[i].Name, all[i].Code)
			}
			p, isNew, in.EndDay = &all[i], false, ""
		}
	}
	if id != "" {
		if p, err = find(all, nil, "người này", func(x domain.Person) bool { return x.ID == id }); err != nil {
			return "", err
		}
	}
	var f kernel.Fields
	p.CitizenID, p.Name, p.Phone, p.Trade, p.Company, p.Note = citizen, f.Required(in.Name, "họ tên", 120), f.Text(in.Phone, "Điện thoại", 30), f.Text(in.Trade, "Nghề", 80), f.Text(in.Company, "Nhà thầu", 120), f.Text(in.Note, "Ghi chú", 500)
	if f.Err != nil {
		return "", f.Err
	}
	if p.StartDay, err = day(in.StartDay, "Ngày vào làm"); err != nil {
		return "", err
	}
	p.StartDay = cmp.Or(p.StartDay, s.today())
	if p.EndDay, err = day(in.EndDay, "Ngày nghỉ"); err != nil {
		return "", err
	}
	if p.EndDay != "" && p.EndDay < p.StartDay {
		return "", kernel.Invalid("Ngày nghỉ phải sau ngày vào làm.")
	}
	if in.UserID != "" && slices.ContainsFunc(all, func(x domain.Person) bool { return x.UserID == in.UserID && x.ID != p.ID }) {
		return "", kernel.Invalid("Tài khoản này đã gắn với người khác.")
	}
	p.UserID = in.UserID
	if isNew {
		if p.Code, err = s.Next(ctx, "person"); err != nil {
			return "", err
		}
	}
	if err := s.SavePerson(ctx, *p); err != nil {
		return "", err
	}
	if p.EndDay != "" { // whoever leaves gives the machine back
		if err := s.DropOperator(ctx, p.ID); err != nil {
			return "", err
		}
	}
	if isNew || id == "" || in.SiteID != p.SiteID {
		return p.ID, s.movePerson(ctx, p, in.SiteID, max(p.StartDay, min(s.today(), cmp.Or(p.EndDay, ever))))
	}
	return p.ID, nil
}

func (s *Service) movePerson(ctx context.Context, p *domain.Person, site, on string) error {
	if p.SiteID == site {
		return nil
	}
	if site != "" {
		if _, err := s.working(ctx, site); err != nil {
			return err
		}
	}
	p.SiteID = site
	if err := s.SavePerson(ctx, *p); err != nil {
		return err
	}
	return s.moved(ctx, p.ID, site, on)
}
func (s *Service) moved(ctx context.Context, owner, site, on string) error {
	return s.SaveMove(ctx, domain.Move{ID: kernel.NewID(), OwnerID: owner, SiteID: site, Day: on, By: s.Asker(ctx).Name, CreatedAt: kernel.Now()})
}

// MoveInput sends people or machines to another site; an empty site takes them back to the yard.
type MoveInput struct {
	People   []string `json:"person_ids"`
	Machines []string `json:"machine_ids"`
	SiteID   string   `json:"site_id"`
	Day      string   `json:"day"`
}

func (s *Service) Move(ctx context.Context, in MoveInput) error {
	if len(in.People)+len(in.Machines) == 0 {
		return kernel.Invalid("Chọn người hoặc máy cần chuyển.")
	}
	on, err := s.written(in.Day)
	if err != nil {
		return err
	}
	for _, id := range in.People {
		p, err := s.person(ctx, id)
		if err != nil {
			return err
		}
		if p.Gone(s.today()) {
			return kernel.Invalid("%s đã nghỉ việc.", p.Name)
		}
		if err := s.movePerson(ctx, p, in.SiteID, on); err != nil {
			return err
		}
	}
	for _, id := range in.Machines {
		m, err := s.machine(ctx, id)
		if err != nil {
			return err
		}
		if err := s.moveMachine(ctx, m, in.SiteID, on); err != nil {
			return err
		}
	}
	return nil
}

// ---------- papers ----------

type PaperInput struct {
	OwnerID string `json:"owner_id"`
	Kind    string `json:"kind"`
	Number  string `json:"number"`
	Issued  string `json:"issued"`
	Expires string `json:"expires"`
}

// PutPaper adds a paper of a person or a machine.
func (s *Service) PutPaper(ctx context.Context, in PaperInput, ofMachine bool) (string, error) {
	kinds, err := s.Config.Get().Site.PersonPapers, error(nil)
	if ofMachine {
		kinds = s.Config.Get().Site.MachinePapers
		_, err = s.machine(ctx, in.OwnerID)
	} else {
		_, err = s.person(ctx, in.OwnerID)
	}
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(kinds, func(k config.PaperKind) bool { return k.ID == in.Kind }) {
		return "", kernel.Invalid("Chọn loại giấy tờ.")
	}
	p := domain.Paper{ID: kernel.NewID(), OwnerID: in.OwnerID, Kind: in.Kind, CreatedAt: kernel.Now()}
	if p.Number, err = kernel.Text(in.Number, "Số giấy", 80); err != nil {
		return "", err
	}
	if p.Issued, err = day(in.Issued, "Ngày cấp"); err != nil {
		return "", err
	}
	p.Issued = cmp.Or(p.Issued, s.today())
	if p.Expires, err = day(in.Expires, "Ngày hết hạn"); err != nil {
		return "", err
	}
	if p.Expires != "" && p.Expires <= p.Issued {
		return "", kernel.Invalid("Ngày hết hạn phải sau ngày cấp.")
	}
	return p.ID, s.SavePaper(ctx, p)
}

func kinds(list []config.PaperKind) []domain.Kind {
	out := []domain.Kind{}
	for _, k := range list {
		out = append(out, domain.Kind{ID: k.ID, Label: k.Label, Required: k.Required})
	}
	return out
}

// ---------- machines ----------

type MachineInput struct {
	Name         string             `json:"name"`
	Kind         domain.MachineKind `json:"kind"`
	Model        string             `json:"model"`
	Plate        string             `json:"plate"`
	Owner        string             `json:"owner"`
	RentedUntil  string             `json:"rented_until"`
	SiteID       string             `json:"site_id"`
	Hours        kernel.Num         `json:"hours"`
	ServiceEvery kernel.Num         `json:"service_every"`
	ServicedAt   kernel.Num         `json:"serviced_at"`
	Operators    []string           `json:"operator_ids"`
	Note         string             `json:"note"`
	Active       bool               `json:"active"`
}

func (s *Service) PutMachine(ctx context.Context, id string, in MachineInput) (string, error) {
	m := &domain.Machine{ID: kernel.NewID(), CreatedAt: kernel.Now(), Active: true}
	var err error
	if id != "" {
		if m, err = s.machine(ctx, id); err != nil {
			return "", err
		}
	}
	var f kernel.Fields
	m.Name, m.Model, m.Plate, m.Owner, m.Note = f.Required(in.Name, "tên máy", 120), f.Text(in.Model, "Đời máy", 80), f.Text(in.Plate, "Biển số", 40), f.Text(in.Owner, "Bên cho thuê", 120), f.Text(in.Note, "Ghi chú", 500)
	if f.Err != nil {
		return "", f.Err
	}
	if !slices.Contains(domain.MachineKinds, in.Kind) {
		return "", kernel.Invalid("Chọn loại máy.")
	}
	m.Kind = in.Kind
	if m.RentedUntil, err = day(in.RentedUntil, "Ngày hết hạn thuê"); err != nil {
		return "", err
	}
	if m.Owner == "" {
		m.RentedUntil = ""
	}
	if m.Hours, err = amount(in.Hours, "Số giờ máy", 1e6); err != nil {
		return "", err
	}
	if m.ServiceEvery, err = amount(in.ServiceEvery, "Chu kỳ bảo dưỡng", 1e5); err != nil {
		return "", err
	}
	if m.ServicedAt, err = amount(in.ServicedAt, "Số giờ lúc bảo dưỡng", 1e6); err != nil {
		return "", err
	}
	if m.ServicedAt > m.Hours {
		return "", kernel.Invalid("Số giờ lúc bảo dưỡng không thể lớn hơn số giờ hiện tại.")
	}
	if id != "" {
		m.Active = in.Active
	} else if m.Code, err = s.Next(ctx, "machine"); err != nil {
		return "", err
	}
	people := slices.Clone(in.Operators)
	slices.Sort(people)
	if people = slices.Compact(people); len(people) > domain.MostOperators {
		return "", kernel.Invalid("Mỗi máy tối đa %d thợ vận hành.", domain.MostOperators)
	}
	for _, p := range people {
		who, err := s.person(ctx, p)
		if err != nil {
			return "", err
		}
		if who.Gone(s.today()) {
			return "", kernel.Invalid("%s đã nghỉ việc.", who.Name)
		}
	}
	if err := s.SaveMachine(ctx, *m); err != nil {
		return "", err
	}
	if err := s.SetOperators(ctx, m.ID, people); err != nil {
		return "", err
	}
	if !m.Active {
		in.SiteID = ""
	}
	return m.ID, s.moveMachine(ctx, m, in.SiteID, s.today())
}

func (s *Service) moveMachine(ctx context.Context, m *domain.Machine, site, on string) error {
	if m.SiteID == site {
		return nil
	}
	if site != "" {
		if !m.Active {
			return kernel.Invalid("%s đã ngừng dùng.", m.Name)
		}
		if _, err := s.working(ctx, site); err != nil {
			return err
		}
	}
	m.SiteID = site
	if err := s.SaveMachine(ctx, *m); err != nil {
		return err
	}
	return s.moved(ctx, m.ID, site, on)
}

// ServiceInput says that a machine has been serviced, at so many hours on the meter.
type ServiceInput struct {
	Hours kernel.Num `json:"hours"`
}

func (s *Service) Serviced(ctx context.Context, id string, in ServiceInput) error {
	m, err := s.machine(ctx, id)
	if err != nil {
		return err
	}
	at, err := amount(in.Hours.Or(m.Hours), "Số giờ máy", 1e6)
	if err != nil {
		return err
	}
	if at < m.ServicedAt {
		return kernel.Invalid("Lần bảo dưỡng trước đã ở %s giờ.", kernel.FormatVN(m.ServicedAt))
	}
	m.Hours, m.ServicedAt = max(m.Hours, at), at
	return s.SaveMachine(ctx, *m)
}

type CheckInput struct {
	Day    string       `json:"day"`
	Hours  kernel.Num   `json:"hours"`
	Bad    []string     `json:"bad"`
	Note   string       `json:"note"`
	Photos []PhotoInput `json:"photos"`
}

// CheckMachine writes down the look at a machine before it starts. A second one on the same day takes the place of the first.
func (s *Service) CheckMachine(ctx context.Context, id string, in CheckInput) error {
	m, err := s.mayRun(ctx, id)
	if err != nil {
		return err
	}
	on, err := s.written(in.Day)
	if err != nil {
		return err
	}
	hours, err := amount(in.Hours.Or(m.Hours), "Số giờ máy", 1e6)
	if err != nil {
		return err
	}
	list, err := s.Checks(ctx, id, "", ever)
	if err != nil {
		return err
	}
	c := domain.MachineCheck{ID: kernel.NewID(), MachineID: id, SiteID: m.SiteID, Day: on, Hours: hours, By: s.Asker(ctx).Name, At: kernel.Now()}
	for _, x := range list { // the meter only goes up
		if x.Day == on {
			c.ID, c.SiteID = x.ID, x.SiteID
		} else if x.Day < on && hours < x.Hours || x.Day > on && hours > x.Hours {
			return kernel.Invalid("Ngày %s/%s đồng hồ đã ở %s giờ, xem lại số giờ.", x.Day[8:], x.Day[5:7], kernel.FormatVN(x.Hours))
		}
	}
	var f kernel.Fields
	c.Bad, c.Note = f.Text(strings.Join(in.Bad, ", "), "Mục không đạt", 400), f.Text(in.Note, "Ghi chú", 500)
	if f.Err != nil {
		return f.Err
	}
	if err := s.SaveCheck(ctx, c); err != nil {
		return err
	}
	if hours > m.Hours {
		m.Hours = hours
		if err := s.SaveMachine(ctx, *m); err != nil {
			return err
		}
	}
	return s.keep(ctx, c.ID, Shot, in.Photos)
}

// mayRun is a machine that the asker works on, or any machine for who looks after them.
func (s *Service) mayRun(ctx context.Context, id string) (*domain.Machine, error) {
	m, err := s.machine(ctx, id)
	if err != nil {
		return nil, err
	}
	who := s.Asker(ctx)
	if who.Can("machine") || who.Can("site") {
		return m, nil
	}
	me, err := s.asPerson(ctx)
	if err != nil {
		return nil, err
	}
	operators, err := s.Operators(ctx)
	if err == nil && (me == nil || !slices.Contains(operators[id], me.ID)) {
		err = kernel.Refuse(kernel.KindForbidden, "Bạn không phụ trách máy này.")
	}
	return m, err
}

// asPerson is the file of whoever is asking, or nil.
func (s *Service) asPerson(ctx context.Context) (*domain.Person, error) {
	who := s.Asker(ctx)
	all, err := s.People(ctx)
	if err != nil || who.ID == "" {
		return nil, err
	}
	p, _ := find(all, nil, "", func(x domain.Person) bool { return x.UserID == who.ID })
	return p, nil
}

type BreakdownInput struct {
	MachineID string       `json:"machine_id"`
	Problem   string       `json:"problem"`
	Stopped   bool         `json:"stopped"`
	Photos    []PhotoInput `json:"photos"`
}

func (s *Service) Break(ctx context.Context, in BreakdownInput) (string, error) {
	m, err := s.mayRun(ctx, in.MachineID)
	if err != nil {
		return "", err
	}
	open, err := s.Breakdowns(ctx, m.ID, ever)
	if err != nil {
		return "", err
	}
	if len(open) > 0 {
		return "", kernel.Invalid("%s đang có phiếu sửa %s chưa xong.", m.Name, open[0].Number)
	}
	b := domain.Breakdown{ID: kernel.NewID(), MachineID: m.ID, SiteID: m.SiteID, Stopped: in.Stopped, ReportedBy: s.Asker(ctx).Name, ReportedAt: kernel.Now(), State: domain.Waiting, Method: "own"}
	if b.Problem, err = kernel.RequiredText(in.Problem, "máy bị gì", 500); err != nil {
		return "", err
	}
	if b.Number, err = s.Next(ctx, "breakdown"); err != nil {
		return "", err
	}
	if err := s.SaveBreakdown(ctx, b); err != nil {
		return "", err
	}
	return b.ID, s.keep(ctx, b.ID, Before, in.Photos)
}

// RepairInput is what was found and how it will be mended. It also starts the repair.
type RepairInput struct {
	Cause    string        `json:"cause"`
	Method   domain.Method `json:"method"`
	Vendor   string        `json:"vendor"`
	DueDay   string        `json:"due_day"`
	Estimate *kernel.Num   `json:"estimate"` // nothing: leave it as it is, for people who may not see costs
	Progress int           `json:"progress"`
	Stopped  bool          `json:"stopped"`
}

func (s *Service) Repair(ctx context.Context, id string, in RepairInput) error {
	b, err := s.breakdown(ctx, id)
	if err != nil {
		return err
	}
	if b.State == domain.Repaired {
		return kernel.Invalid("Phiếu này đã sửa xong.")
	}
	if err := domain.Step(in.Progress); err != nil {
		return err
	}
	if !slices.Contains(domain.Methods, in.Method) {
		return kernel.Invalid("Chọn cách sửa.")
	}
	var f kernel.Fields
	b.Cause, b.Vendor = f.Required(in.Cause, "nguyên nhân", 500), f.Text(in.Vendor, "Bên sửa", 160)
	if in.Estimate != nil {
		b.Estimate = f.Money(*in.Estimate, "Chi phí dự kiến")
	}
	if f.Err != nil {
		return f.Err
	}
	if b.DueDay, err = day(in.DueDay, "Ngày hẹn xong"); err != nil {
		return err
	}
	if b.DueDay == "" {
		return kernel.Invalid("Chọn ngày hẹn xong.")
	}
	if in.Method == "own" {
		b.Vendor = ""
	}
	b.Method, b.Progress, b.Stopped, b.State = in.Method, in.Progress, in.Stopped, domain.Repairing
	return s.SaveBreakdown(ctx, *b)
}

type RepairedInput struct {
	Cost   *kernel.Num  `json:"cost"`
	Result string       `json:"result"`
	Photos []PhotoInput `json:"photos"`
}

func (s *Service) Repaired(ctx context.Context, id string, in RepairedInput) error {
	b, err := s.breakdown(ctx, id)
	if err != nil {
		return err
	}
	if b.State != domain.Repairing {
		return kernel.Invalid("Ghi nguyên nhân và cách sửa trước khi báo sửa xong.")
	}
	var f kernel.Fields
	b.Result = f.Text(in.Result, "Kết quả", 500)
	if in.Cost != nil {
		b.Cost = f.Money(*in.Cost, "Chi phí")
	}
	if f.Err != nil {
		return f.Err
	}
	b.State, b.Progress, b.DoneAt = domain.Repaired, 100, kernel.Now()
	if err := s.SaveBreakdown(ctx, *b); err != nil {
		return err
	}
	return s.keep(ctx, b.ID, After, in.Photos)
}

// ---------- hazards ----------

type FindingInput struct {
	SiteID   string       `json:"site_id"`
	Kind     string       `json:"kind"`
	Place    string       `json:"place"`
	What     string       `json:"what"`
	Danger   bool         `json:"danger"`
	Reporter string       `json:"reporter"` // only from people without an account
	Phone    string       `json:"phone"`
	Photos   []PhotoInput `json:"photos"`
}

// Report takes in a hazard from somebody who has signed in.
func (s *Service) Report(ctx context.Context, in FindingInput) (string, error) {
	who := s.Asker(ctx)
	if !who.Can("site") && !who.Can("safety") && !who.Can("machine") { // a worker reports where they work
		me, err := s.asPerson(ctx)
		if err != nil {
			return "", err
		}
		if me != nil {
			in.SiteID = me.SiteID
		}
	}
	in.Reporter, in.Phone = who.Name, ""
	f, err := s.found(ctx, in, false)
	return f.ID, err
}

func (s *Service) found(ctx context.Context, in FindingInput, byLink bool) (domain.Finding, error) {
	out := domain.Finding{ID: kernel.NewID(), State: domain.Reported, Danger: in.Danger, ByLink: byLink, CreatedAt: kernel.Now()}
	site, err := s.working(ctx, in.SiteID)
	if err != nil {
		return out, err
	}
	var f kernel.Fields
	out.SiteID, out.Kind, out.Place, out.What, out.Reporter, out.Phone = site.ID, f.Text(in.Kind, "Loại", 60), f.Text(in.Place, "Vị trí", 160), f.Required(in.What, "bạn thấy gì", 600), f.Text(in.Reporter, "Tên", 80), f.Text(in.Phone, "Điện thoại", 30)
	if f.Err != nil {
		return out, f.Err
	}
	if out.Number, err = s.Next(ctx, "finding"); err != nil {
		return out, err
	}
	if err := s.SaveFinding(ctx, out); err != nil {
		return out, err
	}
	return out, s.keep(ctx, out.ID, Before, in.Photos)
}

// AssignInput asks somebody to deal with a hazard, or refuses it with a reason.
type AssignInput struct {
	AssigneeID string `json:"assignee_id"`
	DueDay     string `json:"due_day"`
	Answer     string `json:"answer"`
	Refuse     bool   `json:"refuse"`
}

func (s *Service) step(ctx context.Context, id string, to domain.FindingState, do func(f *domain.Finding) error) error {
	f, err := s.Finding(ctx, id)
	if err != nil {
		return err
	}
	if f == nil {
		return kernel.NotFound("phản ánh")
	}
	if err := f.Move(to); err != nil {
		return err
	}
	if err := do(f); err != nil {
		return err
	}
	return s.SaveFinding(ctx, *f)
}

func (s *Service) Assign(ctx context.Context, id string, in AssignInput) error {
	answer, err := kernel.Text(in.Answer, "Lời nhắn", 500)
	if err != nil {
		return err
	}
	if in.Refuse {
		return s.step(ctx, id, domain.Refused, func(f *domain.Finding) error {
			if answer == "" {
				return kernel.Invalid("Ghi lý do không xử lý.")
			}
			f.Answer, f.ClosedBy, f.ClosedAt = answer, s.Asker(ctx).Name, kernel.Now()
			return nil
		})
	}
	return s.step(ctx, id, domain.Fixing, func(f *domain.Finding) error {
		who, err := s.person(ctx, cmp.Or(in.AssigneeID, f.AssigneeID))
		if in.AssigneeID == "" && f.AssigneeID == "" {
			return kernel.Invalid("Chọn người xử lý.")
		}
		if err != nil {
			return err
		}
		if who.Gone(s.today()) {
			return kernel.Invalid("%s đã nghỉ việc.", who.Name)
		}
		due, err := day(in.DueDay, "Hạn xử lý")
		if err != nil {
			return err
		}
		if due == "" || due < s.today() {
			return kernel.Invalid("Chọn hạn xử lý từ hôm nay trở đi.")
		}
		f.AssigneeID, f.DueDay, f.Answer, f.FixedAt, f.FixedBy = who.ID, due, answer, "", ""
		return nil
	})
}

type FixInput struct {
	Fix    string       `json:"fix"`
	Photos []PhotoInput `json:"photos"`
}

// Fix says that a hazard has been dealt with. Whoever was asked to may say so, and the people who run the site.
func (s *Service) Fix(ctx context.Context, id string, in FixInput) error {
	who := s.Asker(ctx)
	me, err := s.asPerson(ctx)
	if err != nil {
		return err
	}
	err = s.step(ctx, id, domain.Fixed, func(f *domain.Finding) (err error) {
		if !who.Can("site") && !who.Can("safety") && (me == nil || me.ID != f.AssigneeID) {
			return kernel.Refuse(kernel.KindForbidden, "Phản ánh này được giao cho người khác.")
		}
		f.Fix, err = kernel.RequiredText(in.Fix, "đã xử lý thế nào", 500)
		f.FixedBy, f.FixedAt = who.Name, kernel.Now()
		return err
	})
	if err != nil {
		return err
	}
	return s.keep(ctx, id, After, in.Photos)
}

func (s *Service) Settle(ctx context.Context, id string) error {
	return s.step(ctx, id, domain.Settled, func(f *domain.Finding) error {
		f.ClosedBy, f.ClosedAt = s.Asker(ctx).Name, kernel.Now()
		return nil
	})
}

// ---------- the day ----------

type PresenceInput struct {
	PersonID string     `json:"person_id"`
	Here     bool       `json:"here"`
	Hours    kernel.Num `json:"hours"`
	Lost     kernel.Num `json:"lost"`
	Briefed  bool       `json:"briefed"`
	Reason   string     `json:"reason"`
}

// RollInput is the roll call of a site on a day, with the talk before work.
type RollInput struct {
	SiteID string          `json:"site_id"`
	Day    string          `json:"day"`
	Topic  string          `json:"topic"`
	People []PresenceInput `json:"people"`
}

func (s *Service) Roll(ctx context.Context, in RollInput) (int, error) {
	site, err := s.working(ctx, in.SiteID)
	if err != nil {
		return 0, err
	}
	on, err := s.written(in.Day)
	if err != nil {
		return 0, err
	}
	by := s.Asker(ctx).Name
	topic, err := kernel.Text(in.Topic, "Nội dung họp đầu giờ", 300)
	if err != nil {
		return 0, err
	}
	if topic != "" {
		if err := s.SaveBriefing(ctx, domain.Briefing{SiteID: site.ID, Day: on, Topic: topic, By: by, At: kernel.Now()}); err != nil {
			return 0, err
		}
	}
	there, err := s.Presence(ctx, "", "", on, on)
	if err != nil {
		return 0, err
	}
	for _, x := range in.People {
		who, err := s.person(ctx, x.PersonID)
		if err != nil {
			return 0, err
		}
		if i := slices.IndexFunc(there, func(p domain.Presence) bool { return p.PersonID == who.ID && p.SiteID != site.ID && p.Here }); i >= 0 {
			return 0, kernel.Invalid("%s đã được điểm danh ở công trình khác trong ngày này.", who.Name)
		}
		p := domain.Presence{Day: on, PersonID: who.ID, SiteID: site.ID, Here: x.Here, By: by}
		if p.Reason, err = kernel.Text(x.Reason, "Lý do vắng", 160); err != nil {
			return 0, err
		}
		if x.Here {
			if p.Hours, err = amount(x.Hours.Or(s.Config.Get().Site.DayHours), "Số giờ làm", 24); err != nil {
				return 0, err
			}
			p.Briefed = x.Briefed
		}
		if p.Lost, err = amount(x.Lost, "Số giờ mất", 24); err != nil {
			return 0, err
		}
		if p.Hours+p.Lost > 24 {
			return 0, kernel.Invalid("%s: tổng số giờ quá 24.", who.Name)
		}
		if err := s.SavePresence(ctx, p); err != nil {
			return 0, err
		}
	}
	return len(in.People), nil
}

type DiaryLineInput struct {
	WorkID   string     `json:"work_id"`
	Quantity kernel.Num `json:"quantity"`
}
type DiaryInput struct {
	SiteID  string           `json:"site_id"`
	Day     string           `json:"day"`
	Weather string           `json:"weather"`
	Body    string           `json:"body"`
	Trouble string           `json:"trouble"`
	Lines   []DiaryLineInput `json:"lines"`
	Photos  []PhotoInput     `json:"photos"`
	Drop    []string         `json:"drop_photo_ids"`
}

// WriteDiary keeps the log of a site for a day. What was built that day is added to the site.
func (s *Service) WriteDiary(ctx context.Context, in DiaryInput) (string, error) {
	site, err := s.working(ctx, in.SiteID)
	if err != nil {
		return "", err
	}
	on, err := s.written(in.Day)
	if err != nil {
		return "", err
	}
	old, err := s.Diaries(ctx, site.ID, on, on)
	if err != nil {
		return "", err
	}
	d := domain.Diary{ID: kernel.NewID(), SiteID: site.ID, Day: on, By: s.Asker(ctx).Name, At: kernel.Now()}
	if len(old) > 0 {
		d.ID = old[0].ID
	}
	var f kernel.Fields
	d.Weather, d.Body, d.Trouble = f.Text(in.Weather, "Thời tiết", 60), f.Text(in.Body, "Nội dung", 4000), f.Text(in.Trouble, "Vướng mắc", 2000)
	if f.Err != nil {
		return "", f.Err
	}
	works, err := s.Works(ctx, site.ID)
	if err != nil {
		return "", err
	}
	lines, seen := []domain.DiaryLine{}, map[string]bool{}
	for _, l := range in.Lines {
		w, err := find(works, nil, "hạng mục", func(x domain.Work) bool { return x.ID == l.WorkID })
		if err != nil {
			return "", err
		}
		q, err := amount(l.Quantity, w.Name, 1e9)
		if err != nil {
			return "", err
		}
		if q > 0 && !seen[w.ID] {
			lines, seen[w.ID] = append(lines, domain.DiaryLine{WorkID: w.ID, Quantity: q}), true
		}
	}
	if d.Body == "" && len(lines) == 0 {
		return "", kernel.Invalid("Ghi nội dung công việc hoặc khối lượng làm được.")
	}
	if err := s.SaveDiary(ctx, d, lines); err != nil {
		return "", err
	}
	photos, err := s.Photos(ctx, d.ID)
	if err != nil {
		return "", err
	}
	left := 0
	for _, p := range photos {
		if slices.Contains(in.Drop, p.ID) {
			if err := s.DropPhoto(ctx, p.ID); err != nil {
				return "", err
			}
		} else {
			left++
		}
	}
	if left+len(in.Photos) > 12 {
		return "", kernel.Invalid("Mỗi ngày tối đa 12 ảnh.")
	}
	return d.ID, s.keep(ctx, d.ID, Shot, in.Photos)
}
