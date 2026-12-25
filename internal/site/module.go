// Package site is the domain of running construction sites (công trình): how far each has come, the people and machines
// on it, safety, repairs and the daily log.
package site

import (
	"context"

	"flintsoftware.vn/flint-cong-trinh/internal/platform/config"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/database"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/numbering"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/router"
	"flintsoftware.vn/flint-cong-trinh/internal/site/app"
	"flintsoftware.vn/flint-cong-trinh/internal/site/domain"
	"flintsoftware.vn/flint-cong-trinh/internal/site/sqlite"
)

const Name = "site"

var (
	Migrations = sqlite.Migrations
	Tables     = sqlite.Tables
)

func New(db *database.DB, cfg *config.Live, numbers numbering.Numbering, users app.Accounts, asker func(context.Context) app.Viewer) *app.Service {
	return &app.Service{Store: sqlite.Store{DB: db, Numbers: numbers}, Users: users, Config: cfg, Asker: asker}
}

func Routes(r *router.Router, s *app.Service) {
	get := func(path string, do func(ctx context.Context, q *router.Request) (any, error)) {
		r.Handle("GET /api/site/"+path, func(ctx context.Context, q *router.Request) (router.Response, error) { return router.OK(do(ctx, q)) })
	}
	remove := func(path string, do func(ctx context.Context, id string) error) {
		r.Handle("DELETE /api/site/"+path+"/{id}", func(ctx context.Context, q *router.Request) (router.Response, error) {
			return router.OK(router.Done, do(ctx, q.Param("id")))
		})
	}

	get("me", func(ctx context.Context, _ *router.Request) (any, error) { return s.Mine(ctx) })
	get("overview", func(ctx context.Context, _ *router.Request) (any, error) { return s.Home(ctx) })
	get("choices", func(ctx context.Context, _ *router.Request) (any, error) { return s.Choices(ctx) })

	get("sites", func(ctx context.Context, _ *router.Request) (any, error) { return s.SiteList(ctx) })
	get("sites/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.SiteDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/site/sites", s.PutSite)
	router.Save(r, "/api/site/works", s.PutWork)
	remove("works", s.RemoveWork)

	get("people", func(ctx context.Context, _ *router.Request) (any, error) { return s.PersonList(ctx) })
	get("people/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.PersonDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/site/people", s.PutPerson)
	r.Handle("POST /api/site/people-papers", made(func(ctx context.Context, in app.PaperInput) (string, error) { return s.PutPaper(ctx, in, false) }))
	remove("people-papers", s.DropPaper)
	r.Handle("POST /api/site/moves", done(func(ctx context.Context, _ string, in app.MoveInput) error { return s.Move(ctx, in) }))

	get("machines", func(ctx context.Context, _ *router.Request) (any, error) { return s.MachineList(ctx) })
	get("machines/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.MachineDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/site/machines", s.PutMachine)
	r.Handle("POST /api/site/machines/{id}/service", done(s.Serviced))
	r.Handle("POST /api/site/machines/{id}/check", done(s.CheckMachine))
	r.Handle("POST /api/site/machine-papers", made(func(ctx context.Context, in app.PaperInput) (string, error) { return s.PutPaper(ctx, in, true) }))
	remove("machine-papers", s.DropPaper)

	get("repairs", func(ctx context.Context, _ *router.Request) (any, error) { return s.BreakdownList(ctx) })
	get("repairs/{id}", func(ctx context.Context, q *router.Request) (any, error) {
		return s.BreakdownDetail(ctx, q.Param("id"))
	})
	r.Handle("POST /api/site/repairs", made(s.Break))
	r.Handle("POST /api/site/repairs/{id}/plan", done(s.Repair))
	r.Handle("POST /api/site/repairs/{id}/done", done(s.Repaired))

	get("findings", func(ctx context.Context, _ *router.Request) (any, error) { return s.FindingList(ctx) })
	get("findings/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.FindingDetail(ctx, q.Param("id")) })
	r.Handle("POST /api/site/findings", made(s.Report))
	r.Handle("POST /api/site/findings/{id}/assign", done(s.Assign))
	r.Handle("POST /api/site/findings/{id}/fix", done(s.Fix))
	r.Handle("POST /api/site/findings/{id}/close", done(func(ctx context.Context, id string, _ struct{}) error { return s.Settle(ctx, id) }))

	get("roll", func(ctx context.Context, q *router.Request) (any, error) {
		return s.RollCall(ctx, q.Query.Get("site"), q.Query.Get("day"))
	})
	r.Handle("POST /api/site/roll", done(func(ctx context.Context, _ string, in app.RollInput) error { _, err := s.Roll(ctx, in); return err }))
	get("diary", func(ctx context.Context, q *router.Request) (any, error) {
		return s.DiaryOf(ctx, q.Query.Get("site"), q.Query.Get("day"))
	})
	r.Handle("POST /api/site/diary", made(s.WriteDiary))

	get("report", func(ctx context.Context, q *router.Request) (any, error) { return s.Monthly(ctx, q.Query.Get("month")) })
	r.Handle("GET /api/site/report.csv", func(ctx context.Context, q *router.Request) (router.Response, error) {
		csv, err := s.MonthlyCSV(ctx, q.Query.Get("month"))
		return router.Response{Status: 200, Body: csv, Type: "text/csv; charset=utf-8", Filename: "bao-cao-cong-trinh.csv"}, err
	})
}

// PublicRoutes are for whoever scans the code at a site: they can report a hazard and see nothing else.
func PublicRoutes(r *router.Router, s *app.Service) {
	r.Handle("GET /api/report/{token}", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.GateOf(ctx, q.Param("token")))
	})
	r.Handle("POST /api/report/{token}", func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in app.FindingInput
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.Created(s.ReportByLink(ctx, q.Param("token"), in))
	})
}

func done[In any](do func(ctx context.Context, id string, in In) error) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in In
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.OK(router.Done, do(ctx, q.Param("id"), in))
	}
}
func made[In any](do func(ctx context.Context, in In) (string, error)) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in In
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		id, err := do(ctx, in)
		return router.Created(router.IDReply{ID: id}, err)
	}
}

var Types = []any{app.SiteInput{}, app.WorkInput{}, app.PersonInput{}, app.MoveInput{}, app.PaperInput{}, app.MachineInput{}, app.ServiceInput{}, app.CheckInput{}, app.BreakdownInput{}, app.RepairInput{}, app.RepairedInput{},
	app.FindingInput{}, app.AssignInput{}, app.FixInput{}, app.RollInput{}, app.DiaryInput{}, app.Home{}, app.Lists{}, app.SiteList{}, app.SiteDetail{}, app.PersonList{}, app.PersonDetail{}, app.MachineList{}, app.MachineDetail{},
	app.FindingList{}, app.BreakdownList{}, app.RollView{}, app.DiaryView{}, app.Report{}, app.Mine{}, app.Gate{}, app.SentReply{}}
var Unions = []any{domain.SiteKinds, domain.SiteStates, domain.MachineKinds, domain.PaperStates, domain.RepairStates, domain.Methods, domain.FindingStates, app.MachineStates, app.TodoKinds}
