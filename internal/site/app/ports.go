// Package app holds the use cases of running construction sites.
package app

import (
	"context"

	"flintsoftware.vn/flint-cong-trinh/internal/platform/config"
	"flintsoftware.vn/flint-cong-trinh/internal/site/domain"
)

// Viewer is who is asking.
type Viewer struct {
	ID, Name string
	Can      func(permission string) bool
}

// Account is somebody who can sign in.
type Account struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// Accounts knows who can sign in.
type Accounts interface {
	Accounts(ctx context.Context) ([]Account, error)
}

type Store interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error
	Next(ctx context.Context, what string) (string, error) // the next code of a site, person, machine, breakdown or finding

	Sites(ctx context.Context) ([]domain.Site, error)
	SaveSite(ctx context.Context, x domain.Site) error
	Works(ctx context.Context, site string) ([]domain.Work, error)
	SaveWork(ctx context.Context, w domain.Work) error
	DropWork(ctx context.Context, id string) error

	People(ctx context.Context) ([]domain.Person, error)
	SavePerson(ctx context.Context, p domain.Person) error
	Machines(ctx context.Context) ([]domain.Machine, error)
	SaveMachine(ctx context.Context, m domain.Machine) error
	Operators(ctx context.Context) (map[string][]string, error)
	SetOperators(ctx context.Context, machine string, people []string) error
	DropOperator(ctx context.Context, person string) error
	Moves(ctx context.Context, owner string) ([]domain.Move, error)
	SaveMove(ctx context.Context, m domain.Move) error
	Papers(ctx context.Context, owner string) ([]domain.Paper, error)
	SavePaper(ctx context.Context, p domain.Paper) error
	DropPaper(ctx context.Context, id string) error

	Checks(ctx context.Context, machine, from, to string) ([]domain.MachineCheck, error)
	SaveCheck(ctx context.Context, c domain.MachineCheck) error
	Breakdowns(ctx context.Context, machine, since string) ([]domain.Breakdown, error)
	SaveBreakdown(ctx context.Context, b domain.Breakdown) error
	Findings(ctx context.Context, site, since string) ([]domain.Finding, error)
	Finding(ctx context.Context, id string) (*domain.Finding, error)
	SaveFinding(ctx context.Context, f domain.Finding) error

	Presence(ctx context.Context, site, person, from, to string) ([]domain.Presence, error)
	SavePresence(ctx context.Context, p domain.Presence) error
	SafeHours(ctx context.Context, site string) (hours float64, since string, err error)
	Briefings(ctx context.Context, site, from, to string) ([]domain.Briefing, error)
	SaveBriefing(ctx context.Context, b domain.Briefing) error
	Diaries(ctx context.Context, site, from, to string) ([]domain.Diary, error)
	DiaryLines(ctx context.Context, diary string) ([]domain.DiaryLine, error)
	SaveDiary(ctx context.Context, d domain.Diary, lines []domain.DiaryLine) error

	Thumbs(ctx context.Context, owners []string) (map[string][]domain.Photo, error)
	Photos(ctx context.Context, owner string) ([]domain.Photo, error)
	SavePhoto(ctx context.Context, p domain.Photo) error
	DropPhoto(ctx context.Context, id string) error
}

type Service struct {
	Store
	Users  Accounts
	Config *config.Live
	Asker  func(context.Context) Viewer
}

const ever = "9999-12-31"
