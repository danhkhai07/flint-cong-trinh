package domain

import (
	"reflect"
	"testing"
)

func TestProgress(t *testing.T) {
	works := []Work{{Planned: 100, Weight: 3, Done: 50}, {Planned: 10, Weight: 1, Done: 30}} // more than planned counts as all of it
	if got := Progress(works); got != 62.5 {
		t.Errorf("progress %v", got)
	}
	if got := Progress(nil); got != 0 {
		t.Errorf("nothing to build: %v", got)
	}
	s := Site{State: Running, StartDay: "2026-01-01", DueDay: "2026-01-11"}
	for day, want := range map[string]float64{"2025-12-01": 0, "2026-01-01": 0, "2026-01-06": 50, "2026-02-01": 100} {
		if got := s.Expected(day); got != want {
			t.Errorf("expected on %s: %v, want %v", day, got, want)
		}
	}
	for _, c := range []struct {
		progress float64
		day      string
		want     bool
	}{{50, "2026-01-06", false}, {45, "2026-01-06", false}, {44, "2026-01-06", true}, {99, "2026-01-12", true}, {100, "2026-01-12", false}} {
		if got := s.Behind(c.progress, 5, c.day); got != c.want {
			t.Errorf("%v%% on %s: %v", c.progress, c.day, got)
		}
	}
	if s.State = Paused; s.Behind(0, 5, "2026-01-12") {
		t.Error("a site that is paused is not late")
	}
}

func TestPapers(t *testing.T) {
	kinds := []Kind{{"a", "Thẻ", true}, {"b", "Khám", true}, {"c", "Chứng chỉ", false}, {"d", "Hợp đồng", true}}
	papers := []Paper{{Kind: "a", Issued: "2025-01-01", Expires: "2026-01-01"}, {Kind: "a", Issued: "2026-01-02", Expires: "2027-01-02"}, {Kind: "b", Issued: "2025-06-01", Expires: "2026-05-31"}, {Kind: "d", Issued: "2025-06-01"}}
	state := func(day string) []PaperState {
		out := []PaperState{}
		for _, c := range Check(kinds, papers, day, 30) {
			out = append(out, c.State)
		}
		return out
	}
	if got := state("2026-05-01"); !reflect.DeepEqual(got, []PaperState{Valid, Soon, Missing, Valid}) {
		t.Error(got)
	}
	if got := state("2026-05-31"); got[1] != Soon {
		t.Error("a paper is good on its last day", got)
	}
	list := Check(kinds, papers, "2026-06-01", 30)
	if got := Lacking(list); !reflect.DeepEqual(got, []string{"Khám"}) { // what is not required is not held against anyone
		t.Error(got)
	}
}

func TestCitizenID(t *testing.T) {
	if got, err := CitizenID(" 079 000 000 001"); err != nil || got != "079000000001" {
		t.Error(got, err)
	}
	for _, bad := range []string{"", "123", "07900000000x", "0790000000011"} {
		if _, err := CitizenID(bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
}

func TestFindingSteps(t *testing.T) {
	f := Finding{State: Reported}
	if f.Move(Settled) == nil || f.Move(Fixed) == nil {
		t.Error("a hazard that nobody dealt with was closed")
	}
	for _, to := range []FindingState{Fixing, Fixed, Fixing, Fixed, Settled} { // sent back once
		if err := f.Move(to); err != nil {
			t.Fatal(to, err)
		}
	}
	if f.Move(Fixing) == nil {
		t.Error("a closed one was opened again")
	}
	f = Finding{State: Fixing, DueDay: "2026-01-05"}
	if f.Late("2026-01-05") || !f.Late("2026-01-06") {
		t.Error("late from the day after")
	}
}

func TestDown(t *testing.T) {
	b := Breakdown{Stopped: true, ReportedAt: "2026-01-01T00:00:00.000Z"}
	if got := b.Down("2026-01-01T06:30:00.000Z"); got != 6.5 {
		t.Error(got)
	}
	b.DoneAt = "2026-01-01T02:00:00.000Z"
	if got := b.Down("2026-01-09T00:00:00.000Z"); got != 2 {
		t.Error(got)
	}
	if b.Stopped = false; b.Down("2026-01-09T00:00:00.000Z") != 0 {
		t.Error("a machine that goes on working does not stand still")
	}
}
