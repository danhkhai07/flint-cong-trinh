package suite

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"flintsoftware.vn/flint-cong-trinh/internal/access"
	"flintsoftware.vn/flint-cong-trinh/internal/kernel"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/config"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/database"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/settings"
	"flintsoftware.vn/flint-cong-trinh/internal/site"
	build "flintsoftware.vn/flint-cong-trinh/internal/site/app"
)

// Site is running construction sites.
type Site struct {
	*build.Service
	suite *Suite
}

func (s *Suite) addSite(ctx context.Context, file []byte) error {
	if err := s.migrate(ctx, part{site.Name, site.Migrations}); err != nil {
		return err
	}
	s.Site = &Site{site.New(s.DB, s.Config, s.numbers, accounts{s}, func(ctx context.Context) build.Viewer {
		p := access.Asker(ctx)
		if p == nil {
			return build.Viewer{Name: "Hệ thống", Can: func(string) bool { return true }}
		}
		return build.Viewer{ID: p.ID, Name: p.Name, Can: func(permission string) bool { return access.May(p, permission) }}
	}), s}
	if err := s.addAccess(ctx, file, s.sitePolicy(), siteSettings); err != nil {
		return err
	}
	s.tables = append(slices.Clone(site.Tables), s.tables...)
	site.Routes(s.Router, s.Site.Service)
	s.public = s.Site.openToPassers()
	return nil
}

// accounts tells the site module who can sign in.
type accounts struct{ *Suite }

func (s accounts) Accounts(ctx context.Context) ([]build.Account, error) {
	return database.All[build.Account](ctx, s.DB, "SELECT id,name,active FROM users ORDER BY active DESC, created_at")
}

// ---------- settings ----------

func readPapers(raw json.RawMessage) (any, bool) {
	var list []config.PaperKind
	if json.Unmarshal(raw, &list) != nil || len(list) > 30 {
		return nil, false
	}
	out := []config.PaperKind{}
	for _, k := range list {
		k.Label = kernel.Clip(k.Label, 60)
		if k.Label == "" {
			return nil, false
		}
		if k.ID = settings.ID(k.ID); k.ID == "" {
			k.ID = kernel.NewID()
		}
		if slices.ContainsFunc(out, func(o config.PaperKind) bool { return o.ID == k.ID }) {
			return nil, false
		}
		out = append(out, k)
	}
	return out, true
}

var siteSettings = []settings.Definition{{Key: "site", Name: "Quy định công trường", Check: settings.Shape(map[string]settings.Check{
	"trades": settings.Words(1), "units": settings.Words(1), "weathers": settings.Words(1), "hazards": settings.Words(1), "topics": settings.Words(0), "checklist": settings.Words(1),
	"personPapers": readPapers, "machinePapers": readPapers, "dayHours": settings.Number(1, 24), "warnDays": settings.Number(0, 365), "slack": settings.Number(0, 100)})},
	{Key: "layout", Name: "Vị trí menu", Check: settings.OneOf("side", "top")}}

// ---------- who may do what ----------

const staff = "site|safety|machine"

var siteRules = []access.Rule{
	{Route: "GET /api/site/me /api/site/findings/{id}", Can: access.Anyone}, // each looks at who is asking
	{Route: "POST /api/site/findings", Can: access.Anyone, Label: "Báo mối nguy", Event: "finding.created"},
	{Route: "POST /api/site/findings/{id}/fix", Can: access.Anyone, Label: "Báo đã xử lý mối nguy", Event: "finding.changed"},
	{Route: "POST /api/site/machines/{id}/check", Can: access.Anyone, Event: "machine.checked"},
	{Route: "POST /api/site/repairs", Can: access.Anyone, Label: "Báo hỏng máy", Event: "repair.created"},

	{Route: "GET /api/site/overview /api/site/choices /api/site/sites /api/site/sites/{id} /api/site/machines /api/site/machines/{id} /api/site/findings /api/site/diary /api/site/report /api/site/report.csv", Can: staff},
	{Route: "GET /api/site/people /api/site/people/{id} /api/site/roll", Can: "site|safety"},
	{Route: "GET /api/site/repairs /api/site/repairs/{id}", Can: "site|machine"},

	{Route: "POST /api/site/sites", Can: "site", Label: "Thêm công trình", Event: "site.changed"},
	{Route: "PUT /api/site/sites/{id}", Can: "site", Label: "Sửa công trình", Event: "site.changed"},
	{Route: "POST /api/site/works", Can: "site", Label: "Thêm hạng mục", Event: "site.changed"},
	{Route: "PUT /api/site/works/{id}", Can: "site", Label: "Sửa hạng mục", Event: "site.changed"},
	{Route: "DELETE /api/site/works/{id}", Can: "site", Label: "Xóa hạng mục", Event: "site.changed"},
	{Route: "POST /api/site/people", Can: "site|safety", Label: "Thêm người", Event: "person.changed"},
	{Route: "PUT /api/site/people/{id}", Can: "site|safety", Label: "Sửa hồ sơ người", Event: "person.changed"},
	{Route: "POST /api/site/people-papers", Can: "site|safety", Label: "Thêm giấy tờ của người", Event: "person.changed"},
	{Route: "DELETE /api/site/people-papers/{id}", Can: "site|safety", Label: "Xóa giấy tờ của người", Event: "person.changed"},
	{Route: "POST /api/site/moves", Event: "site.moved", Choose: func(a *access.Action) (can, label string) {
		var in build.MoveInput
		if a.Decode(&in); len(in.People) > 0 {
			return "site", "Điều người, máy"
		}
		return "site|machine", "Điều máy"
	}},
	{Route: "POST /api/site/roll", Can: "site", Label: "Điểm danh", Event: "roll.called"},
	{Route: "POST /api/site/diary", Can: "site", Label: "Ghi nhật ký thi công", Event: "diary.written"},

	{Route: "POST /api/site/machines", Can: "machine", Label: "Thêm máy", Event: "machine.changed"},
	{Route: "PUT /api/site/machines/{id}", Can: "machine", Label: "Sửa hồ sơ máy", Event: "machine.changed"},
	{Route: "POST /api/site/machines/{id}/service", Can: "machine", Label: "Ghi bảo dưỡng", Event: "machine.changed"},
	{Route: "POST /api/site/machine-papers", Can: "machine", Label: "Thêm giấy tờ máy", Event: "machine.changed"},
	{Route: "DELETE /api/site/machine-papers/{id}", Can: "machine", Label: "Xóa giấy tờ máy", Event: "machine.changed"},
	{Route: "POST /api/site/repairs/{id}/plan", Can: "machine", Label: "Cập nhật sửa máy", Event: "repair.changed"},
	{Route: "POST /api/site/repairs/{id}/done", Can: "machine", Label: "Sửa xong máy", Event: "repair.done"},

	{Route: "POST /api/site/findings/{id}/assign", Event: "finding.changed", Choose: func(a *access.Action) (can, label string) {
		var in build.AssignInput
		if a.Decode(&in); in.Refuse {
			return "safety", "Không xử lý phản ánh"
		}
		return "safety", "Giao xử lý mối nguy"
	}},
	{Route: "POST /api/site/findings/{id}/close", Can: "safety", Label: "Xác nhận đã an toàn", Event: "finding.closed"},
}

func (s *Suite) sitePolicy() *access.Policy {
	permissions := []config.Option{{ID: "site", Label: "Công trình, nhân lực, điểm danh, nhật ký"}, {ID: "safety", Label: "Giao việc và xác nhận an toàn"}, {ID: "machine", Label: "Máy móc và sửa máy"}, {ID: "cost", Label: "Xem chi phí sửa máy"},
		{ID: "settings", Label: "Cấu hình, nhật ký, sao lưu"}, {ID: "users", Label: "Quản lý tài khoản"}}
	return &access.Policy{Place: "công ty", Permissions: permissions, Secret: []string{"estimate", "cost", "repair_cost"}, Rules: slices.Concat(siteRules, accountRules),
		Roles: []config.Role{{ID: access.Owner, Label: "Giám đốc", MaxDiscount: 100, Can: allBut(permissions)}, {ID: "manager", Label: "Chỉ huy trưởng", Can: []string{"site", "safety", "machine"}},
			{ID: "safety", Label: "Cán bộ an toàn", Can: []string{"safety"}}, {ID: "machine", Label: "Quản lý thiết bị", Can: []string{"machine", "cost"}}, {ID: "operator", Label: "Thợ vận hành", Can: []string{}}},
		Targets: []access.Target{{Prefix: "users", Table: "users", Column: "name"}, {Prefix: "site/sites", Table: "st_sites", Column: "name"}, {Prefix: "site/works", Table: "st_works", Column: "name"}, {Prefix: "site/people", Table: "st_people", Column: "name"},
			{Prefix: "site/machines", Table: "st_machines", Column: "name"}, {Prefix: "site/repairs", Table: "st_breakdowns", Column: "number"}, {Prefix: "site/findings", Table: "st_findings", Column: "number"}},
		Detail: s.siteDetail}
}

// siteDetail tells the log which site and day something was written for.
func (s *Suite) siteDetail(ctx context.Context, a *access.Action) (string, error) {
	if !about(a, "site/roll", "site/diary", "site/moves") {
		return s.describe(a), nil
	}
	var in struct {
		SiteID   string   `json:"site_id"`
		Day      string   `json:"day"`
		People   []string `json:"person_ids"`
		Machines []string `json:"machine_ids"`
	}
	a.Decode(&in)
	parts := []string{}
	if n := len(in.People); n > 0 {
		parts = append(parts, fmt.Sprintf("%d người", n))
	}
	if n := len(in.Machines); n > 0 {
		parts = append(parts, fmt.Sprintf("%d máy", n))
	}
	name, err := database.One[string](ctx, s.DB, "SELECT name FROM st_sites WHERE id=?", in.SiteID)
	if name != nil {
		parts = append(parts, *name)
	}
	if d := kernel.DayOr(in.Day); d != "" {
		parts = append(parts, "ngày "+d[8:]+"/"+d[5:7])
	}
	return strings.Join(parts, ", "), err
}
