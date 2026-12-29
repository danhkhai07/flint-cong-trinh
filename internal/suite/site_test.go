package suite

import (
	"context"
	"os"
	"strings"
	"testing"

	"flintsoftware.vn/flint-cong-trinh/internal/kernel"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/router"
)

func building(t *testing.T) *shop {
	s := &shop{T: t, Suite: openProduct(t, "cong-trinh", memory(t), nil, nil), ids: map[string]string{}}
	s.people([][2]string{{"chu", "owner"}, {"chihuy", "manager"}, {"antoan", "safety"}, {"thietbi", "machine"}, {"tai", "operator"}})
	return s
}
func (s *shop) made(who, path string, body M) string {
	s.Helper()
	return s.ok(who, "POST", "/api/site/"+path, body)["id"].(string)
}
func (s *shop) get(who, path string) M { s.Helper(); return s.ok(who, "GET", "/api/site/"+path, nil) }

func (s *shop) today() string   { return s.Config.Get().Clock().Today() }
func (s *shop) in(n int) string { return kernel.AddDays(s.today(), n) }

var tiny = M{"thumb": "data:image/png;base64,iVBORw0KGgo=", "image": "data:image/png;base64,iVBORw0KGgo="}

func TestPeopleAndSites(t *testing.T) {
	s := building(t)
	a := s.made("chihuy", "sites", M{"name": "Nhà A", "kind": "tower", "start_day": s.in(-10), "due_day": s.in(10)})
	b := s.made("chihuy", "sites", M{"name": "Cầu B", "kind": "bridge"})
	s.no(400, "loại", "chihuy", "POST", "/api/site/sites", M{"name": "X", "kind": "boat"})
	s.no(403, "", "antoan", "POST", "/api/site/sites", M{"name": "X", "kind": "tower"})
	s.no(403, "", "tai", "GET", "/api/site/overview", nil)

	an := s.made("chihuy", "people", M{"name": "An", "citizen_id": "079000000001", "site_id": a})
	s.no(400, "là của An", "chihuy", "POST", "/api/site/people", M{"name": "An hai", "citizen_id": "079 000 000 001"})
	s.no(403, "", "thietbi", "GET", "/api/site/people", nil)
	s.no(403, "", "antoan", "POST", "/api/site/moves", M{"person_ids": L{an}, "site_id": b})
	s.ok("chihuy", "POST", "/api/site/moves", M{"person_ids": L{an}, "site_id": b})
	d := s.get("chihuy", "people/"+an)
	s.same("site", d["site_name"], "Cầu B")
	s.same("stays", len(d["stays"].(L)), 2)
	s.same("lacking", len(d["lacking"].(L)), 4)
	s.ok("antoan", "POST", "/api/site/people-papers", M{"owner_id": an, "kind": "safety", "issued": s.in(-5), "expires": s.in(300)})
	s.no(400, "loại giấy", "antoan", "POST", "/api/site/people-papers", M{"owner_id": an, "kind": "inspection"})
	s.same("lacking", len(s.get("chihuy", "people/"+an)["lacking"].(L)), 3)

	// Whoever leaves and comes back is the same person.
	s.ok("chihuy", "PUT", "/api/site/people/"+an, M{"name": "An", "citizen_id": "079000000001", "start_day": s.in(-9), "end_day": s.in(-1), "site_id": b})
	s.same("again", s.made("chihuy", "people", M{"name": "Văn An", "citizen_id": "079000000001", "site_id": a}), an)
	d = s.get("chihuy", "people/"+an)
	s.same("back", []any{d["gone"], d["site_name"], d["name"]}, []any{false, "Nhà A", "Văn An"})
	s.same("papers kept", len(d["lacking"].(L)), 3)

	// A site is only finished when everybody has left, and then nothing is written there.
	s.no(400, "còn 1 người", "chihuy", "PUT", "/api/site/sites/"+a, M{"name": "Nhà A", "kind": "tower", "state": "done"})
	s.ok("chihuy", "PUT", "/api/site/sites/"+b, M{"name": "Cầu B", "kind": "bridge", "state": "done"})
	s.no(400, "đã hoàn thành", "chihuy", "POST", "/api/site/roll", M{"site_id": b})
	s.no(400, "đã hoàn thành", "chihuy", "POST", "/api/site/moves", M{"person_ids": L{an}, "site_id": b})
}

func TestMenuPlace(t *testing.T) {
	s := building(t)
	s.ok("chu", "PUT", "/api/settings", M{"layout": "top"})
	s.no(400, "", "chu", "PUT", "/api/settings", M{"layout": "grid"})
	s.no(403, "", "chihuy", "PUT", "/api/settings", M{"layout": "side"})
}

func TestDayOfWork(t *testing.T) {
	s := building(t)
	a := s.made("chihuy", "sites", M{"name": "Nhà A", "kind": "tower", "start_day": s.in(-50), "due_day": s.in(50)})
	b := s.made("chihuy", "sites", M{"name": "Nhà B", "kind": "house"})
	an := s.made("chihuy", "people", M{"name": "An", "citizen_id": "079000000001", "site_id": a, "trade": "Thợ sắt", "start_day": s.in(-30)})
	bi := s.made("chihuy", "people", M{"name": "Bi", "citizen_id": "079000000002", "site_id": a, "start_day": s.in(-30)})
	w := s.made("chihuy", "works", M{"site_id": a, "name": "Bê tông", "unit": "m³", "planned": "200", "weight": 1})
	s.no(400, "khối lượng", "chihuy", "POST", "/api/site/works", M{"site_id": a, "name": "Thép", "unit": "tấn", "planned": 0})

	s.same("due", s.get("chihuy", "overview")["todos"].(L)[0].(M)["kind"], "behind")
	s.ok("chihuy", "POST", "/api/site/roll", M{"site_id": a, "topic": "Đeo dây an toàn", "people": L{M{"person_id": an, "here": true, "hours": 10, "briefed": true}, M{"person_id": bi, "here": false, "hours": 8, "reason": "Ốm"}}})
	s.no(400, "công trình khác", "chihuy", "POST", "/api/site/roll", M{"site_id": b, "people": L{M{"person_id": an, "here": true}}})
	s.no(400, "quá 24", "chihuy", "POST", "/api/site/roll", M{"site_id": a, "people": L{M{"person_id": an, "here": true, "hours": 20, "lost": 8}}})
	s.no(400, "Chưa tới", "chihuy", "POST", "/api/site/roll", M{"site_id": a, "day": s.in(1)})
	s.ok("chihuy", "POST", "/api/site/roll", M{"site_id": a, "day": s.in(-1), "people": L{M{"person_id": an, "here": true, "lost": 2, "hours": 6}, M{"person_id": bi, "here": true}}})

	s.no(400, "nội dung", "chihuy", "POST", "/api/site/diary", M{"site_id": a})
	s.no(400, "ảnh", "chihuy", "POST", "/api/site/diary", M{"site_id": a, "body": "x", "photos": L{M{"thumb": "javascript:alert(1)", "image": "x"}}})
	s.ok("chihuy", "POST", "/api/site/diary", M{"site_id": a, "body": "Đổ sàn", "lines": L{M{"work_id": w, "quantity": 40}}, "photos": L{tiny}})
	s.ok("chihuy", "POST", "/api/site/diary", M{"site_id": a, "body": "Đổ sàn tầng 2", "lines": L{M{"work_id": w, "quantity": 50}}}) // the same day again does not count twice
	s.ok("chihuy", "POST", "/api/site/diary", M{"site_id": a, "day": s.in(-1), "lines": L{M{"work_id": w, "quantity": 60}}})
	d := s.get("chihuy", "diary?site="+a)
	s.same("diary", []any{d["entry"].(M)["body"], len(d["photos"].(L)), d["people"].(L)[0].(M)["label"], d["topic"]}, []any{"Đổ sàn tầng 2", 1, "Thợ sắt", "Đeo dây an toàn"})
	x := s.get("chihuy", "sites/"+a)
	s.same("progress", []any{x["progress"], x["behind"], x["here"], x["written"]}, []any{55.0, false, 1.0, true})
	s.no(400, "không xóa được", "chihuy", "DELETE", "/api/site/works/"+w, M{})

	month := s.today()[:7]
	if s.in(-1)[:7] == month {
		r := s.get("chihuy", "report?month="+month)["total"].(M)
		s.same("month", []any{r["days"], r["hours"], r["lost"], r["logs"]}, []any{3.0, 24.0, 2.0, 2.0})
	}
	s.same("safe hours", s.get("chu", "overview")["safe_hours"], 10) // since the accident of yesterday
}

func TestMachines(t *testing.T) {
	s := building(t)
	a := s.made("chihuy", "sites", M{"name": "Nhà A", "kind": "pit"})
	tai := s.made("chihuy", "people", M{"name": "Tài", "citizen_id": "079000000001", "site_id": a, "user_id": s.ids["tai"]})
	machine := M{"name": "Máy đào 1", "kind": "excavator", "hours": 1000, "service_every": 250, "serviced_at": 760, "operator_ids": L{tai}, "site_id": a, "active": true}
	m := s.made("thietbi", "machines", machine)
	other := s.made("thietbi", "machines", M{"name": "Lu", "kind": "roller"})
	s.no(403, "", "tai", "GET", "/api/site/machines", nil)
	s.same("service", s.get("thietbi", "machines/"+m)["service_in"], 10)
	s.same("state", s.get("thietbi", "machines/"+m)["state"], "lacks")

	s.ok("tai", "POST", "/api/site/machines/"+m+"/check", M{"hours": 1015, "bad": L{"Còi báo lùi"}})
	s.no(403, "không phụ trách", "tai", "POST", "/api/site/machines/"+other+"/check", M{"hours": 5})
	s.no(400, "đồng hồ", "tai", "POST", "/api/site/machines/"+m+"/check", M{"day": s.in(-1), "hours": 1020})
	mine := s.get("tai", "me")
	s.same("mine", []any{mine["machines"].(L)[0].(M)["hours"], mine["machines"].(L)[0].(M)["bad"]}, []any{1015.0, "Còi báo lùi"})
	s.same("overdue", s.get("thietbi", "machines/"+m)["service_in"], -5)
	s.ok("thietbi", "POST", "/api/site/machines/"+m+"/service", M{"hours": 1015})
	s.same("serviced", s.get("thietbi", "machines/"+m)["service_in"], 250)

	b := s.made("tai", "repairs", M{"machine_id": m, "problem": "Rò dầu", "stopped": true, "photos": L{tiny}})
	s.no(400, "chưa xong", "tai", "POST", "/api/site/repairs", M{"machine_id": m, "problem": "Rò dầu"})
	s.no(403, "", "tai", "GET", "/api/site/repairs", nil)
	s.no(400, "nguyên nhân", "thietbi", "POST", "/api/site/repairs/"+b+"/done", M{})
	plan := M{"cause": "Đứt ống", "method": "workshop", "vendor": "Xưởng X", "due_day": s.in(2), "estimate": 5000000, "progress": 25, "stopped": true}
	s.ok("thietbi", "POST", "/api/site/repairs/"+b+"/plan", plan)
	s.no(400, "Tiến độ", "thietbi", "POST", "/api/site/repairs/"+b+"/plan", with(M{"cause": "x", "method": "own", "due_day": s.in(1)}, M{"progress": 60}))
	seen := s.get("chihuy", "repairs/"+b)
	if _, there := seen["estimate"]; there {
		t.Error("the site manager sees what a repair costs")
	}
	delete(plan, "estimate") // somebody who does not see the cost does not wipe it
	s.ok("chihuy", "POST", "/api/site/repairs/"+b+"/plan", with(plan, M{"progress": 75}))
	s.same("cost kept", s.get("thietbi", "repairs/"+b)["estimate"], 5000000)
	s.same("broken", s.get("thietbi", "machines/"+m)["state"], "broken")
	s.ok("thietbi", "POST", "/api/site/repairs/"+b+"/done", M{"cost": 4800000, "result": "Thay ống"})
	s.same("mended", s.get("thietbi", "machines/"+m)["state"], "lacks")
	s.same("cost", s.get("chu", "report")["total"].(M)["repair_cost"], 4800000)
	status, csv := s.ask("chihuy", "GET", "/api/site/report.csv", nil)
	if status != 200 || strings.Contains(csv.(string), "Chi phí") {
		t.Error("costs in the file of somebody who may not see them", csv)
	}
}

func TestHazards(t *testing.T) {
	s := building(t)
	a := s.made("chihuy", "sites", M{"name": "Nhà A", "kind": "pit"})
	tai := s.made("chihuy", "people", M{"name": "Tài", "citizen_id": "079000000001", "site_id": a, "user_id": s.ids["tai"]})
	token := s.get("chihuy", "sites/"+a)["token"].(string)

	// Without an account: the name of the site, a report, and nothing else.
	knock := func(method, path, body string) router.Response {
		res, ok := s.Public(context.Background(), &router.Request{Method: method, Path: path, Body: []byte(body), Address: "1.1.1.1"})
		if !ok {
			t.Fatal(path, "asks for an account")
		}
		return res
	}
	if r := knock("GET", "/api/report/"+token, ""); r.Status != 200 || strings.Contains(marshal(t, r.Body), "Tài") {
		t.Error(r)
	}
	if r := knock("GET", "/api/report/sai", ""); r.Status != 404 {
		t.Error(r)
	}
	if r := knock("POST", "/api/report/"+token, `{"what":"Hố không rào","site_id":"khac","danger":true}`); r.Status != 201 {
		t.Error(r)
	}
	if _, ok := s.Public(context.Background(), &router.Request{Method: "GET", Path: "/api/site/findings"}); ok {
		t.Error("the list is open to everybody")
	}
	for range 15 {
		knock("POST", "/api/report/"+token, `{}`)
	}
	if r := knock("POST", "/api/report/"+token, `{"what":"x"}`); r.Status != 429 {
		t.Error("no limit", r.Status)
	}

	row := s.get("antoan", "findings")["rows"].(L)[0].(M)
	f := "/api/site/findings/" + row["id"].(string)
	s.same("report", []any{row["what"], row["by_link"], row["site_name"]}, []any{"Hố không rào", true, "Nhà A"})
	s.no(400, "bước khác", "antoan", "POST", f+"/close", M{})
	s.no(403, "", "thietbi", "POST", f+"/assign", M{"assignee_id": tai, "due_day": s.today()})
	s.no(400, "từ hôm nay", "antoan", "POST", f+"/assign", M{"assignee_id": tai, "due_day": s.in(-1)})
	s.no(404, "", "tai", "GET", f, nil)
	s.ok("antoan", "POST", f+"/assign", M{"assignee_id": tai, "due_day": s.today()})
	s.same("task", len(s.get("tai", "me")["tasks"].(L)), 1)
	s.no(400, "xử lý thế nào", "tai", "POST", f+"/fix", M{})
	s.ok("tai", "POST", f+"/fix", M{"fix": "Đã rào", "photos": L{tiny}})
	s.no(403, "", "tai", "POST", f+"/close", M{})
	s.ok("antoan", "POST", f+"/assign", M{"due_day": s.in(1), "answer": "Rào chưa chắc"}) // sent back to the same person
	s.no(403, "người khác", "thietbi", "POST", f+"/fix", M{"fix": "x"})
	s.ok("tai", "POST", f+"/fix", M{"fix": "Đã gia cố"})
	s.ok("antoan", "POST", f+"/close", M{})
	s.same("closed", s.ok("antoan", "GET", f, nil)["state"], "closed")

	mine := s.made("tai", "findings", M{"what": "Đèn hỏng"}) // a worker reports where they work
	s.same("where", s.get("antoan", "findings/"+mine)["site_name"], "Nhà A")
	s.no(400, "lý do", "antoan", "POST", "/api/site/findings/"+mine+"/assign", M{"refuse": true})
	s.ok("antoan", "POST", "/api/site/findings/"+mine+"/assign", M{"refuse": true, "answer": "Đã thay hôm qua"})
}

func TestSampleSites(t *testing.T) {
	seed, err := os.ReadFile("../../configs/cong-trinh/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	s := &shop{T: t, Suite: openProduct(t, "cong-trinh", memory(t), nil, seed), ids: map[string]string{"chu": "demo-owner", "tai": "demo-operator"}}
	h := s.get("chu", "overview")
	t.Log(h["people"], h["here"], h["machines"], h["working"], h["standing"], h["open"], h["late"], h["safe_hours"], len(h["todos"].(L)))
	for _, x := range h["sites"].(L) {
		x := x.(M)
		t.Log(x["name"], x["progress"], x["expected"], x["behind"], x["here"], x["people"], len(x["machines"].(L)))
	}
	for _, x := range h["todos"].(L) {
		t.Log(x.(M)["kind"], x.(M)["title"], "|", x.(M)["note"], "|", x.(M)["site"], x.(M)["urgent"])
	}
	if h["running"].(float64) < 5 || h["here"].(float64) == 0 || len(h["todos"].(L)) == 0 || len(s.get("tai", "me")["machines"].(L)) != 1 {
		t.Error("the sample is empty")
	}
	if err := s.LoadDemo(context.Background()); err != nil {
		t.Fatal(err)
	}
}
