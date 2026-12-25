// Package sqlite stores sites, the people and machines on them, and what happens there every day.
package sqlite

import "flintsoftware.vn/flint-cong-trinh/internal/platform/database"

var Migrations = []database.Migration{database.SQL(`
	CREATE TABLE st_sites (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, kind TEXT NOT NULL, address TEXT NOT NULL DEFAULT '', client TEXT NOT NULL DEFAULT '',
		start_day TEXT NOT NULL, due_day TEXT NOT NULL DEFAULT '', manager_id TEXT NOT NULL DEFAULT '', state TEXT NOT NULL CHECK (state IN ('running','paused','done')),
		token TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL);
	CREATE TABLE st_works (
		id TEXT PRIMARY KEY, site_id TEXT NOT NULL REFERENCES st_sites(id), name TEXT NOT NULL, unit TEXT NOT NULL, planned REAL NOT NULL, weight REAL NOT NULL DEFAULT 1, position INTEGER NOT NULL DEFAULT 0);
	CREATE INDEX st_works_site ON st_works(site_id, position);
	CREATE TABLE st_people (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, citizen_id TEXT NOT NULL UNIQUE, phone TEXT NOT NULL DEFAULT '', trade TEXT NOT NULL DEFAULT '',
		company TEXT NOT NULL DEFAULT '', site_id TEXT NOT NULL DEFAULT '', user_id TEXT NOT NULL DEFAULT '', start_day TEXT NOT NULL, end_day TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE UNIQUE INDEX st_people_user ON st_people(user_id) WHERE user_id<>'';
	CREATE TABLE st_machines (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, kind TEXT NOT NULL, model TEXT NOT NULL DEFAULT '', plate TEXT NOT NULL DEFAULT '', owner TEXT NOT NULL DEFAULT '',
		rented_until TEXT NOT NULL DEFAULT '', site_id TEXT NOT NULL DEFAULT '', hours REAL NOT NULL DEFAULT 0, service_every REAL NOT NULL DEFAULT 0, serviced_at REAL NOT NULL DEFAULT 0,
		note TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
	CREATE TABLE st_operators (machine_id TEXT NOT NULL REFERENCES st_machines(id), person_id TEXT NOT NULL REFERENCES st_people(id), PRIMARY KEY (machine_id, person_id)) WITHOUT ROWID;
	CREATE TABLE st_moves (id TEXT PRIMARY KEY, owner_id TEXT NOT NULL, site_id TEXT NOT NULL DEFAULT '', day TEXT NOT NULL, by TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE INDEX st_moves_owner ON st_moves(owner_id, day);
	CREATE TABLE st_papers (id TEXT PRIMARY KEY, owner_id TEXT NOT NULL, kind TEXT NOT NULL, number TEXT NOT NULL DEFAULT '', issued TEXT NOT NULL DEFAULT '', expires TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE INDEX st_papers_owner ON st_papers(owner_id);
	CREATE TABLE st_checks (
		id TEXT PRIMARY KEY, machine_id TEXT NOT NULL REFERENCES st_machines(id), site_id TEXT NOT NULL DEFAULT '', day TEXT NOT NULL, hours REAL NOT NULL, bad TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '',
		by TEXT NOT NULL DEFAULT '', at TEXT NOT NULL, UNIQUE (machine_id, day));
	CREATE INDEX st_checks_day ON st_checks(day);
	CREATE TABLE st_breakdowns (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, machine_id TEXT NOT NULL REFERENCES st_machines(id), site_id TEXT NOT NULL DEFAULT '', problem TEXT NOT NULL, stopped INTEGER NOT NULL DEFAULT 1,
		reported_by TEXT NOT NULL DEFAULT '', reported_at TEXT NOT NULL, state TEXT NOT NULL CHECK (state IN ('waiting','repairing','done')), cause TEXT NOT NULL DEFAULT '', method TEXT NOT NULL DEFAULT 'own',
		vendor TEXT NOT NULL DEFAULT '', due_day TEXT NOT NULL DEFAULT '', estimate INTEGER NOT NULL DEFAULT 0, progress INTEGER NOT NULL DEFAULT 0, done_at TEXT NOT NULL DEFAULT '', cost INTEGER NOT NULL DEFAULT 0,
		result TEXT NOT NULL DEFAULT '');
	CREATE UNIQUE INDEX st_breakdowns_open ON st_breakdowns(machine_id) WHERE state<>'done';
	CREATE TABLE st_findings (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, site_id TEXT NOT NULL REFERENCES st_sites(id), kind TEXT NOT NULL DEFAULT '', place TEXT NOT NULL DEFAULT '', what TEXT NOT NULL, danger INTEGER NOT NULL DEFAULT 0,
		reporter TEXT NOT NULL DEFAULT '', phone TEXT NOT NULL DEFAULT '', by_link INTEGER NOT NULL DEFAULT 0, state TEXT NOT NULL CHECK (state IN ('new','fixing','fixed','closed','refused')),
		assignee_id TEXT NOT NULL DEFAULT '', due_day TEXT NOT NULL DEFAULT '', fix TEXT NOT NULL DEFAULT '', fixed_by TEXT NOT NULL DEFAULT '', fixed_at TEXT NOT NULL DEFAULT '', answer TEXT NOT NULL DEFAULT '',
		closed_by TEXT NOT NULL DEFAULT '', closed_at TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE INDEX st_findings_site ON st_findings(site_id, created_at);
	CREATE TABLE st_presence (
		day TEXT NOT NULL, person_id TEXT NOT NULL REFERENCES st_people(id), site_id TEXT NOT NULL REFERENCES st_sites(id), here INTEGER NOT NULL, hours REAL NOT NULL DEFAULT 0, lost REAL NOT NULL DEFAULT 0,
		briefed INTEGER NOT NULL DEFAULT 0, reason TEXT NOT NULL DEFAULT '', by TEXT NOT NULL DEFAULT '', PRIMARY KEY (day, person_id)) WITHOUT ROWID;
	CREATE INDEX st_presence_site ON st_presence(site_id, day);
	CREATE TABLE st_briefings (site_id TEXT NOT NULL REFERENCES st_sites(id), day TEXT NOT NULL, topic TEXT NOT NULL, by TEXT NOT NULL DEFAULT '', at TEXT NOT NULL, PRIMARY KEY (site_id, day)) WITHOUT ROWID;
	CREATE TABLE st_diaries (
		id TEXT PRIMARY KEY, site_id TEXT NOT NULL REFERENCES st_sites(id), day TEXT NOT NULL, weather TEXT NOT NULL DEFAULT '', body TEXT NOT NULL DEFAULT '', trouble TEXT NOT NULL DEFAULT '', by TEXT NOT NULL DEFAULT '',
		at TEXT NOT NULL, UNIQUE (site_id, day));
	CREATE TABLE st_diary_lines (
		diary_id TEXT NOT NULL REFERENCES st_diaries(id) ON DELETE CASCADE, work_id TEXT NOT NULL REFERENCES st_works(id), quantity REAL NOT NULL, PRIMARY KEY (diary_id, work_id)) WITHOUT ROWID;
	CREATE INDEX st_diary_lines_work ON st_diary_lines(work_id);
	CREATE TABLE st_photos (id TEXT PRIMARY KEY, owner_id TEXT NOT NULL, role TEXT NOT NULL, thumb TEXT NOT NULL, image TEXT NOT NULL);
	CREATE INDEX st_photos_owner ON st_photos(owner_id);`)}

// Tables in the order they can be emptied for the demo.
var Tables = []string{"st_photos", "st_diary_lines", "st_diaries", "st_briefings", "st_presence", "st_findings", "st_breakdowns", "st_checks", "st_papers", "st_moves", "st_operators", "st_machines", "st_people", "st_works", "st_sites"}
