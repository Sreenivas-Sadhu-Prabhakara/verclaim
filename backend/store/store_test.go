package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/db"
)

// Every test in this file runs against a real database, and none of them skips.
//
// That is the whole point of the SQLite edition: the database is a file this
// process creates in t.TempDir(), so there is no server to install, no
// container to wait for and no DATABASE_URL to set. A test that would have been
// skipped for want of a server is a test that was not run.
//
// backend/domain has no test in it that needs any of this, which is the point
// of the split: the calculation is tested with no database at all.

const profileOne = domain.DefaultProfileID

// freshStore returns a store onto a brand-new, empty database file. Each test
// gets its own file, so the order tests run in cannot matter.
func freshStore(t *testing.T) *SQLite {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return st
}

// migrated returns a store with every migration applied and nothing seeded.
func migrated(t *testing.T) *SQLite {
	t.Helper()
	st := freshStore(t)
	if _, err := Migrate(context.Background(), st.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st
}

// seeded returns a store with every migration applied and the reference seed
// applied once.
func seeded(t *testing.T) *SQLite {
	t.Helper()
	st := migrated(t)
	if err := Seed(context.Background(), st.DB(), SeedNone); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return st
}

// mustDate parses a fixture date and fails the test rather than discarding the
// error.
func mustDate(t *testing.T, s string) domain.Date {
	t.Helper()
	d, err := domain.ParseDate(s)
	if err != nil {
		t.Fatalf("fixture date %q: %v", s, err)
	}
	return d
}

func countRows(t *testing.T, st *SQLite, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := st.DB().QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count (%s): %v", query, err)
	}
	return n
}

func tableExists(t *testing.T, st *SQLite, name string) bool {
	t.Helper()
	var n int64
	if err := st.DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		t.Fatalf("look up %s: %v", name, err)
	}
	return n == 1
}

// migrationFileCount is how many files db/migrations holds, read from the
// embedded filesystem rather than hard-coded, so adding a migration does not
// silently make the test assert the old number.
func migrationFileCount(t *testing.T) int {
	t.Helper()
	files, err := migrationFiles(db.Migrations, db.MigrationsDir)
	if err != nil {
		t.Fatalf("list migrations: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("db/migrations is empty")
	}
	return len(files)
}

// --- the engine ------------------------------------------------------------

// The three things SQLite will not do unless asked, each of which silently
// changes what every other test in this file proves.
func TestOpen_SetsThePragmasTheSchemaDependsOn(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	// Foreign keys are OFF by default in SQLite. Without this pragma the
	// composite tenancy keys in db/migrations are decoration, and
	// TestStore_CrossTenantInsertMustFail below would pass for no reason.
	var fk int
	if err := st.DB().QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil {
		t.Fatalf("read foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys is %d, want 1: no foreign key in this schema is being enforced", fk)
	}

	var mode string
	if err := st.DB().QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Fatalf("journal_mode is %q, want \"wal\"", mode)
	}

	// One connection, so two writers cannot race for SQLite's database-wide
	// write lock and turn a save into SQLITE_BUSY.
	if got := st.DB().Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections is %d, want 1", got)
	}
}

// The reference seed's merge rule is written as ON CONFLICT ... DO UPDATE ...
// WHERE, which SQLite gained in 3.24.0, and this package uses RETURNING, which
// arrived in 3.35.0. The version is asserted rather than assumed, and printed,
// because on an older library the seed would fail to parse at run time.
func TestVersion_IsNewEnoughForTheSQLThisAppShips(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	v, err := st.Version(ctx)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	t.Logf("bundled SQLite version: %s", v)

	var major, minor, patch int
	if _, err := fmt.Sscanf(v, "%d.%d.%d", &major, &minor, &patch); err != nil {
		t.Fatalf("cannot read the version %q: %v", v, err)
	}
	if major < 3 || (major == 3 && minor < 35) {
		t.Fatalf("SQLite %d.%d.%d is too old: ON CONFLICT ... DO UPDATE needs 3.24 "+
			"and RETURNING needs 3.35", major, minor, patch)
	}

	// And both features are exercised against the real schema, not just
	// version-checked. A version string is a claim; this is the thing itself.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO census_setting (profile_id, setting_key, label, unit, value_int, source)
		VALUES (?, 'version_probe', 'Probe', 'count', 1, 'seed')
		ON CONFLICT (profile_id, setting_key) DO UPDATE
		   SET value_int = excluded.value_int
		 WHERE census_setting.source = 'seed'`, profileOne); err != nil {
		t.Fatalf("ON CONFLICT ... DO UPDATE ... WHERE is not available: %v", err)
	}
	var got int64
	if err := st.DB().QueryRowContext(ctx,
		`UPDATE census_setting SET value_int = 2
		  WHERE profile_id = ? AND setting_key = 'version_probe'
		 RETURNING value_int`, profileOne).Scan(&got); err != nil {
		t.Fatalf("RETURNING is not available: %v", err)
	}
	if got != 2 {
		t.Fatalf("RETURNING gave %d, want 2", got)
	}
}

// --- migrations ------------------------------------------------------------

// Every constraint test in this file rests on the migrations having applied, so
// this is the first thing asserted. A constraint test that runs against a
// database whose migration failed proves nothing.
func TestMigrate_AppliesToAnEmptyDatabase(t *testing.T) {
	st := freshStore(t)
	ctx := context.Background()

	applied, err := Migrate(ctx, st.DB())
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	want := migrationFileCount(t)
	if len(applied) != want {
		t.Fatalf("applied %d migrations (%v), want %d", len(applied), applied, want)
	}
	if n := countRows(t, st, `SELECT count(*) FROM schema_migrations`); n != int64(want) {
		t.Fatalf("schema_migrations holds %d rows, want %d", n, want)
	}

	// Every table the app needs exists, and the profile every foreign key
	// points at is there.
	for _, table := range []string{"profiles", "version_site", "census_setting", "census_report", "census_row", "census_occurrence"} {
		if !tableExists(t, st, table) {
			t.Fatalf("table %s was not created", table)
		}
	}
	if n := countRows(t, st, `SELECT count(*) FROM profiles WHERE id = 1 AND name = 'default'`); n != 1 {
		t.Fatal("migration 0001 did not create the default profile")
	}

	// Schema only: the migration seeds nothing but that one profile.
	if n := countRows(t, st, `SELECT count(*) FROM version_site`); n != 0 {
		t.Fatalf("migrations inserted %d catalogue rows; reference data belongs in db/seed", n)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	type ledgerRow struct {
		version   string
		appliedAt string
	}
	read := func() []ledgerRow {
		rows, err := st.DB().QueryContext(ctx, `SELECT version, applied_at FROM schema_migrations ORDER BY version`)
		if err != nil {
			t.Fatalf("read ledger: %v", err)
		}
		defer rows.Close()
		var out []ledgerRow
		for rows.Next() {
			var r ledgerRow
			if err := rows.Scan(&r.version, &r.appliedAt); err != nil {
				t.Fatalf("scan ledger: %v", err)
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read ledger: %v", err)
		}
		return out
	}

	before := read()
	applied, err := Migrate(ctx, st.DB())
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("second run applied %v, want nothing", applied)
	}
	after := read()
	if len(before) != len(after) {
		t.Fatalf("ledger went from %d rows to %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("ledger row %d changed: %+v -> %+v", i, before[i], after[i])
		}
	}
}

// A migration that fails must leave nothing behind: not a partial object, not a
// ledger row. One transaction per file is what guarantees it, and SQLite honours
// it for schema changes as well as for rows.
func TestMigrate_FailingFileLeavesNothingBehind(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	// The first statement succeeds and the second does not. The object the
	// first one creates is a view rather than a table, so this fixture does not
	// put a stray DDL statement anywhere outside db/.
	broken := fstest.MapFS{
		"migrations/0002_broken.sql": &fstest.MapFile{Data: []byte(
			"CREATE VIEW half_applied_view AS SELECT 1 AS one;\n" +
				"THIS IS NOT SQL;\n")},
	}
	applied, err := MigrateFS(ctx, st.DB(), broken, db.MigrationsDir, db.SchemaMigrationsDDL)
	if err == nil {
		t.Fatal("a broken migration was accepted")
	}
	if len(applied) != 0 {
		t.Fatalf("applied %v before failing, want nothing", applied)
	}
	if n := countRows(t, st, `SELECT count(*) FROM schema_migrations WHERE version = '0002'`); n != 0 {
		t.Fatal("the failed migration was recorded in schema_migrations")
	}
	if n := countRows(t, st,
		`SELECT count(*) FROM sqlite_master WHERE type = 'view' AND name = 'half_applied_view'`); n != 0 {
		t.Fatal("the failed migration left an object behind; the file was not one transaction")
	}
}

func TestMigrate_RejectsMisnamedAndDuplicateFiles(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	tests := []struct {
		name string
		fsys fstest.MapFS
	}{
		{
			"a file with no version prefix",
			fstest.MapFS{"migrations/add_index.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}},
		},
		{
			"a version prefix that is not four digits",
			fstest.MapFS{"migrations/2_init.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}},
		},
		{
			"two files sharing a version",
			fstest.MapFS{
				"migrations/0002_one.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
				"migrations/0002_two.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := MigrateFS(ctx, st.DB(), tc.fsys, db.MigrationsDir, db.SchemaMigrationsDDL); err == nil {
				t.Fatal("accepted, want an error")
			}
		})
	}
}

// on the ledger's UNIQUE constraint with a raw driver error on its first run.
func TestMigrate_TwoConnectionsAgainstOneFreshFileApplyItOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "race.db")
	const n = 6

	stores := make([]*SQLite, n)
	for i := range stores {
		st, err := Open(context.Background(), path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		defer st.Close()
		stores[i] = st
	}

	var wg sync.WaitGroup
	applied := make([][]string, n)
	errs := make([]error, n)
	start := make(chan struct{})
	for i, st := range stores {
		wg.Add(1)
		go func(i int, st *SQLite) {
			defer wg.Done()
			<-start
			applied[i], errs[i] = Migrate(context.Background(), st.DB())
		}(i, st)
	}
	close(start)
	wg.Wait()

	ran := 0
	for i := range stores {
		if errs[i] != nil {
			t.Errorf("connection %d failed to migrate a fresh database: %v", i, errs[i])
		}
		ran += len(applied[i])
	}
	if t.Failed() {
		return
	}
	// Every migration ran exactly once across all of them.
	var rows int
	if err := stores[0].DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM schema_migrations`).Scan(&rows); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if ran != rows {
		t.Errorf("%d migration(s) reported as applied across %d connections, but "+
			"schema_migrations holds %d row(s)", ran, n, rows)
	}
}

// --- the catalogue that ships ------------------------------------------------

// The classification backend/domain's own tests are written against. It is
// repeated here on purpose: the domain package builds its catalogue from this
// table, and this test asserts db/seed/reference.sql says exactly the same
// thing. Without it, the corpus the calculator is tested against and the corpus
// that ships could drift apart and both suites would stay green.
var shippedCatalogue = map[string]struct {
	ecosystem  domain.Ecosystem
	kind       domain.Kind
	anchorRank int
}{
	domain.SiteNodeNvmrc:          {domain.EcosystemNode, domain.KindDevPin, 10},
	domain.SiteNodeVersionFile:    {domain.EcosystemNode, domain.KindDevPin, 12},
	domain.SiteNodeToolVersions:   {domain.EcosystemNode, domain.KindDevPin, 14},
	domain.SiteNodeMise:           {domain.EcosystemNode, domain.KindDevPin, 16},
	domain.SiteNodeVolta:          {domain.EcosystemNode, domain.KindDevPin, 18},
	domain.SiteNodeEngines:        {domain.EcosystemNode, domain.KindConsumerClaim, 50},
	domain.SiteNodePackageManager: {domain.EcosystemNode, domain.KindToolchainPin, 10},
	domain.SiteNodeDockerImage:    {domain.EcosystemNode, domain.KindBuildFact, 30},
	domain.SiteNodeWorkflow:       {domain.EcosystemNode, domain.KindBuildFact, 32},
	domain.SiteNodeNetlify:        {domain.EcosystemNode, domain.KindBuildFact, 34},

	domain.SitePythonVersionFile:  {domain.EcosystemPython, domain.KindDevPin, 10},
	domain.SitePythonToolVersions: {domain.EcosystemPython, domain.KindDevPin, 14},
	domain.SitePythonMise:         {domain.EcosystemPython, domain.KindDevPin, 16},
	domain.SitePythonRequires:     {domain.EcosystemPython, domain.KindConsumerClaim, 50},
	domain.SitePythonSetupCfg:     {domain.EcosystemPython, domain.KindConsumerClaim, 52},
	domain.SitePythonDockerImage:  {domain.EcosystemPython, domain.KindBuildFact, 30},
	domain.SitePythonWorkflow:     {domain.EcosystemPython, domain.KindBuildFact, 32},
	domain.SitePythonNetlify:      {domain.EcosystemPython, domain.KindBuildFact, 34},

	domain.SiteGoVersionFile:  {domain.EcosystemGo, domain.KindDevPin, 10},
	domain.SiteGoToolVersions: {domain.EcosystemGo, domain.KindDevPin, 14},
	domain.SiteGoMise:         {domain.EcosystemGo, domain.KindDevPin, 16},
	domain.SiteGoModLanguage:  {domain.EcosystemGo, domain.KindLanguageMinimum, 50},
	domain.SiteGoModToolchain: {domain.EcosystemGo, domain.KindToolchainPin, 10},
	domain.SiteGoDockerImage:  {domain.EcosystemGo, domain.KindBuildFact, 30},
	domain.SiteGoWorkflow:     {domain.EcosystemGo, domain.KindBuildFact, 32},
	domain.SiteGoNetlify:      {domain.EcosystemGo, domain.KindBuildFact, 34},
}

func TestReferenceSeed_ShipsOneRowPerDetectorAndNothingElse(t *testing.T) {
	st := seeded(t)
	sites, err := st.ListSites(context.Background(), profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	if len(sites) != len(domain.AllSiteCodes) {
		t.Fatalf("the catalogue holds %d row(s) and %d detector code(s) exist",
			len(sites), len(domain.AllSiteCodes))
	}
	byCode := map[string]domain.Site{}
	for _, s := range sites {
		byCode[s.Code] = s
	}
	for code, want := range shippedCatalogue {
		got, present := byCode[code]
		if !present {
			t.Errorf("db/seed/reference.sql ships no row for %s, which a detector can produce", code)
			continue
		}
		if got.Ecosystem != want.ecosystem || got.Kind != want.kind || got.AnchorRank != want.anchorRank {
			t.Errorf("%s ships as %s/%s rank %d; backend/domain is tested against %s/%s rank %d",
				code, got.Ecosystem, got.Kind, got.AnchorRank,
				want.ecosystem, want.kind, want.anchorRank)
		}
		if !got.Active {
			t.Errorf("%s ships retired", code)
		}
		if got.Source != domain.SourceSeed {
			t.Errorf("%s ships with source %q, want %q", code, got.Source, domain.SourceSeed)
		}
		for name, text := range map[string]string{
			"title": got.Title, "locator": got.Locator, "what it leaves open": got.LeavesOpen,
		} {
			if strings.TrimSpace(text) == "" {
				t.Errorf("%s ships with no %s", code, name)
			}
		}
	}
}

// Every shipped default is an editable default with no citation, and the
// explainer says so. This asserts the other half: nothing in the catalogue
// pretends to quote a source. A fabricated citation is the worst thing this
// app could ship, so the safest corpus is one that carries none.
func TestReferenceSeed_ClaimsNoCitation(t *testing.T) {
	st := seeded(t)
	sites, err := st.ListSites(context.Background(), profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	for _, s := range sites {
		joined := s.Title + " " + s.Locator + " " + s.LeavesOpen
		for _, marker := range []string{"according to", "the documentation says", "RFC ", "PEP ", "\u201c"} {
			if strings.Contains(joined, marker) {
				t.Errorf("%s reads like a citation (%q), and nothing in this corpus is cited", s.Code, marker)
			}
		}
	}
}

// --- the reference seed ----------------------------------------------------

func TestReferenceSeed_IsIdempotent(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	// Compare values row by row, not just counts: a seed that quietly rewrote a
	// value would leave the counts identical.
	before := snapshotCatalogue(t, st)
	beforeSettings := snapshotSettings(t, st)

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("second seed: %v", err)
	}

	after := snapshotCatalogue(t, st)
	afterSettings := snapshotSettings(t, st)
	if len(before) == 0 || len(beforeSettings) == 0 {
		t.Fatal("the reference seed wrote nothing, so idempotency proves nothing")
	}
	for code, want := range before {
		if got := after[code]; got != want {
			t.Errorf("%s changed on a second seed:\n before %s\n after  %s", code, want, got)
		}
	}
	for key, want := range beforeSettings {
		if got := afterSettings[key]; got != want {
			t.Errorf("%s changed on a second seed: before %s, after %s", key, want, got)
		}
	}
}

func snapshotCatalogue(t *testing.T, st *SQLite) map[string]string {
	t.Helper()
	sites, err := st.ListSites(context.Background(), profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	out := map[string]string{}
	for _, s := range sites {
		out[s.Code] = fmt.Sprintf("%s|%s|%s|%s|%s|%d|%t|%s",
			s.Ecosystem, s.Kind, s.Title, s.Locator, s.LeavesOpen, s.AnchorRank, s.Active, s.Source)
	}
	return out
}

func snapshotSettings(t *testing.T, st *SQLite) map[string]string {
	t.Helper()
	settings, err := st.ListSettings(context.Background(), profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	out := map[string]string{}
	for _, s := range settings {
		out[s.Key] = fmt.Sprintf("%s|%s|%d|%s", s.Label, s.Unit, s.ValueInt, s.Source)
	}
	return out
}

// A shipped default must reach somebody who never touched that row, and must
// never overwrite one who deliberately changed it. Both halves are asserted in
// the same run: if only the first were checked, the test would pass just as
// well on a seed that does nothing at all.
func TestReferenceSeed_ProvenanceMerge(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	const edited = domain.SiteNodeNvmrc
	const untouched = domain.SiteNodeEngines

	original, err := st.GetSite(ctx, profileOne, untouched)
	if err != nil {
		t.Fatalf("get %s: %v", untouched, err)
	}

	changed, err := st.UpdateSite(ctx, profileOne, edited, domain.SiteUpdate{
		Ecosystem:  domain.EcosystemNode,
		Kind:       domain.KindBuildFact,
		Title:      "my own reading of this file",
		Locator:    "wherever I say",
		LeavesOpen: "my own note",
		AnchorRank: 99,
	})
	if err != nil {
		t.Fatalf("update %s: %v", edited, err)
	}
	if changed.Source != domain.SourceUser {
		t.Fatalf("a write left source %q, want %q", changed.Source, domain.SourceUser)
	}

	// The untouched row is moved AWAY from the seeded value directly, leaving
	// its provenance alone, so that the seed has something to correct. Without
	// this the check could pass on a seed that does nothing at all.
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE version_site SET anchor_rank = anchor_rank + 5 WHERE profile_id = ? AND code = ?`,
		profileOne, untouched); err != nil {
		t.Fatalf("move the untouched row: %v", err)
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	gotEdited, err := st.GetSite(ctx, profileOne, edited)
	if err != nil {
		t.Fatalf("get %s: %v", edited, err)
	}
	if gotEdited.Title != "my own reading of this file" || gotEdited.AnchorRank != 99 ||
		gotEdited.Kind != domain.KindBuildFact {
		t.Errorf("the reference seed overwrote a row somebody had edited: %+v", gotEdited)
	}
	if gotEdited.Source != domain.SourceUser {
		t.Errorf("%s is %q, want %q", edited, gotEdited.Source, domain.SourceUser)
	}

	gotUntouched, err := st.GetSite(ctx, profileOne, untouched)
	if err != nil {
		t.Fatalf("get %s: %v", untouched, err)
	}
	if gotUntouched.AnchorRank != original.AnchorRank {
		t.Errorf("an untouched default was not brought back to the shipped value: rank %d, want %d",
			gotUntouched.AnchorRank, original.AnchorRank)
	}
	if gotUntouched.Source != domain.SourceSeed {
		t.Errorf("%s is %q, want %q", untouched, gotUntouched.Source, domain.SourceSeed)
	}
}

// A setting somebody changed is protected by the same rule.
func TestReferenceSeed_ProtectsAnEditedSetting(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	updated, err := st.UpdateSetting(ctx, profileOne, domain.SettingMaxRows, 77)
	if err != nil {
		t.Fatalf("update setting: %v", err)
	}
	if updated.Source != domain.SourceUser {
		t.Fatalf("a write left source %q", updated.Source)
	}
	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	settings, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	for _, s := range settings {
		if s.Key == domain.SettingMaxRows {
			if s.ValueInt != 77 {
				t.Errorf("the seed reset an edited setting to %d", s.ValueInt)
			}
			if s.Source != domain.SourceUser {
				t.Errorf("the edited setting is %q", s.Source)
			}
		}
	}
}

// A retired catalogue entry stays retired. Retirement is how an entry is taken
// out of use for exactly this reason: a deleted row would be resurrected by the
// next seed.
func TestReferenceSeed_DoesNotRestoreARetiredEntry(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.SetSiteActive(ctx, profileOne, domain.SiteNodeNetlify, false); err != nil {
		t.Fatalf("retire: %v", err)
	}
	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	got, err := st.GetSite(ctx, profileOne, domain.SiteNodeNetlify)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Active {
		t.Errorf("the reference seed switched a retired entry back on")
	}

	active, err := st.ListSites(ctx, profileOne, false)
	if err != nil {
		t.Fatalf("list active: %v", err)
	}
	all, err := st.ListSites(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != len(active)+1 {
		t.Fatalf("listing with retired rows gave %d, active gave %d", len(all), len(active))
	}
}

// --- the demo seed ---------------------------------------------------------

func TestDemoSeed_IsOptIn(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("seed none: %v", err)
	}
	for _, table := range []string{"census_report", "census_row", "census_occurrence"} {
		if n := countRows(t, st, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s holds %d row(s) with no --seed=demo", table, n)
		}
	}

	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("seed demo: %v", err)
	}
	reports := countRows(t, st, `SELECT count(*) FROM census_report`)
	rows := countRows(t, st, `SELECT count(*) FROM census_row`)
	occ := countRows(t, st, `SELECT count(*) FROM census_occurrence`)
	if reports == 0 || rows == 0 || occ == 0 {
		t.Fatalf("the demo seed left a table empty: %d report(s), %d row(s), %d occurrence(s)", reports, rows, occ)
	}

	// And applying it twice changes nothing.
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("second demo seed: %v", err)
	}
	if got := countRows(t, st, `SELECT count(*) FROM census_row`); got != rows {
		t.Errorf("re-running the demo seed took census rows from %d to %d", rows, got)
	}
}

// Every census the demo seed writes is marked as made up, in the data and not
// only in the interface.
func TestDemoSeed_EveryCensusIsMarkedAsASample(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("seed demo: %v", err)
	}
	list, err := st.ListCensuses(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) == 0 {
		t.Fatal("the demo seed wrote no census")
	}
	for _, c := range list {
		if !c.IsSample() {
			t.Errorf("%q is not marked as a sample", c.Reference)
		}
		if c.Provenance != domain.SourceUser {
			t.Errorf("%q is stored as %q; a sample stands for somebody's own work, not a shipped default",
				c.Reference, c.Provenance)
		}
	}
}

// The rows db/seed/demo.sql stores are the ones backend/domain produces from
// the bundle stored beside them. If either side is edited without the other,
// this goes red rather than the sample quietly becoming a fiction about what
// the app does.
func TestDemoSeed_RowsAreWhatTheEvaluatorProduces(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("seed demo: %v", err)
	}

	sites, err := st.ListSites(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	settings, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}

	list, err := st.ListCensuses(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, summary := range list {
		saved, err := st.GetCensus(ctx, profileOne, summary.ID)
		if err != nil {
			t.Fatalf("get %d: %v", summary.ID, err)
		}
		files, err := domain.ParseBundle(saved.Bundle)
		if err != nil {
			t.Fatalf("%s: the stored bundle does not parse: %v", saved.Reference, err)
		}
		fresh := domain.Evaluate(files, saved.RootLabel,
			domain.NewCatalogue(sites), domain.CensusSettingsFrom(settings))

		if len(saved.Rows) != len(fresh.Rows) {
			t.Fatalf("%s: stored %d row(s), the evaluator produces %d",
				saved.Reference, len(saved.Rows), len(fresh.Rows))
		}
		if saved.FileCount != fresh.FilesRead {
			t.Errorf("%s: stored file count %d, the evaluator read %d",
				saved.Reference, saved.FileCount, fresh.FilesRead)
		}
		if saved.ContradictionCount != fresh.CountAt(domain.SevContradiction) ||
			saved.DriftCount != fresh.CountAt(domain.SevDrift) ||
			saved.UndecidedCount != fresh.CountAt(domain.SevUndecided) {
			t.Errorf("%s: stored %d/%d/%d contradiction/drift/undecided, the evaluator produces %d/%d/%d",
				saved.Reference, saved.ContradictionCount, saved.DriftCount, saved.UndecidedCount,
				fresh.CountAt(domain.SevContradiction), fresh.CountAt(domain.SevDrift),
				fresh.CountAt(domain.SevUndecided))
		}
		for i, want := range fresh.Rows {
			got := saved.Rows[i]
			if got.SiteCode != want.SiteCode || got.RawValue != want.RawValue ||
				got.Normalised != want.Normalised || got.Severity != want.Severity ||
				got.Relation != want.Relation || got.UndecidedReason != want.UndecidedReason ||
				got.FileCount != want.FileCount || got.Note != want.Note ||
				got.Group != want.Group || got.Tool != want.Tool {
				t.Errorf("%s row %d:\n stored %+v\n fresh  %+v", saved.Reference, i+1, got, want)
				continue
			}
			if len(got.Occurrences) != len(want.Occurrences) {
				t.Errorf("%s row %d: stored %d occurrence(s), the evaluator found %d",
					saved.Reference, i+1, len(got.Occurrences), len(want.Occurrences))
				continue
			}
			for j := range want.Occurrences {
				if got.Occurrences[j] != want.Occurrences[j] {
					t.Errorf("%s row %d occurrence %d: stored %+v, the evaluator found %+v",
						saved.Reference, i+1, j+1, got.Occurrences[j], want.Occurrences[j])
				}
			}
			// The words come out of the catalogue, so they cannot drift from it.
			if got.SiteTitle == "" || got.LeavesOpen == "" {
				t.Errorf("%s row %d carries no title or nothing left open", saved.Reference, i+1)
			}
		}
	}
}

// The demo census is the explainer's worked example, so it has to be worth
// showing: it must carry at least one row at each of the four levels this app
// defines, or the sample would demonstrate a product that only ever agrees.
func TestDemoSeed_ShowsEveryLevel(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("seed demo: %v", err)
	}
	list, err := st.ListCensuses(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	seen := map[domain.Severity]int{}
	for _, summary := range list {
		saved, err := st.GetCensus(ctx, profileOne, summary.ID)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		for _, r := range saved.Rows {
			seen[r.Severity]++
		}
	}
	for _, s := range []domain.Severity{
		domain.SevContradiction, domain.SevDrift, domain.SevUndecided, domain.SevAgreed,
	} {
		if seen[s] == 0 {
			t.Errorf("the sample census carries no row at level %d (%s)", s, s.Label())
		}
	}
}

// --- the store -------------------------------------------------------------

func TestStore_SaveAndReadBackACensus(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	files := []domain.InputFile{
		{Path: ".nvmrc", Content: "22.9.0\n"},
		{Path: "go.mod", Content: "module x\n\ngo 1.25.0\n"},
	}
	sites, err := st.ListSites(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	census := domain.Evaluate(files, "example", domain.NewCatalogue(sites), domain.CensusSettingsFrom(nil))
	if census.Count() == 0 {
		t.Fatal("the census found nothing, so there is nothing to save")
	}

	in := domain.CensusInput{
		Reference: "REPO-0001",
		Title:     "the example repository",
		RootLabel: "example",
		TakenOn:   mustDate(t, "2026-02-11"),
		Bundle:    domain.FormatBundle(files),
	}
	saved, err := st.CreateCensus(ctx, profileOne, in, census)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.ID == 0 {
		t.Fatal("the saved census has no id")
	}
	if saved.Provenance != domain.SourceUser {
		t.Errorf("a saved census is %q, want %q", saved.Provenance, domain.SourceUser)
	}

	read, err := st.GetCensus(ctx, profileOne, saved.ID)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if len(read.Rows) != census.Count() {
		t.Fatalf("read back %d row(s), saved %d", len(read.Rows), census.Count())
	}
	for i, want := range census.Rows {
		got := read.Rows[i]
		if got.SiteCode != want.SiteCode || got.Normalised != want.Normalised ||
			got.Severity != want.Severity || got.Relation != want.Relation {
			t.Errorf("row %d: got %+v, want %+v", i+1, got, want)
		}
		if len(got.Occurrences) != len(want.Occurrences) {
			t.Errorf("row %d: %d occurrence(s) read back, %d saved",
				i+1, len(got.Occurrences), len(want.Occurrences))
		}
	}
	if read.Bundle != in.Bundle {
		t.Errorf("the stored bundle is not the one that was saved")
	}
}

func TestStore_DuplicateReferenceIsRejected(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, census := oneCensus(t, st, "REPO-DUP")
	if _, err := st.CreateCensus(ctx, profileOne, in, census); err != nil {
		t.Fatalf("first save: %v", err)
	}
	_, err := st.CreateCensus(ctx, profileOne, in, census)
	if !errors.Is(err, domain.ErrDuplicate) {
		t.Errorf("second save returned %v, want ErrDuplicate", err)
	}
}

// A census that was cut at the row limit is not the whole table, and saving a
// part as though it were all is the defect the limit exists to make visible.
func TestStore_RefusesToSaveATruncatedCensus(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, census := oneCensus(t, st, "REPO-CUT")
	census.Truncated = true
	census.TruncatedAt = 1
	if _, err := st.CreateCensus(ctx, profileOne, in, census); err == nil {
		t.Errorf("a truncated census was saved")
	}
}

func TestStore_MissingRowsAreNotFound(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.GetSite(ctx, profileOne, "NO-SUCH-CODE"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetSite returned %v, want ErrNotFound", err)
	}
	if _, err := st.GetCensus(ctx, profileOne, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetCensus returned %v, want ErrNotFound", err)
	}
	if _, err := st.UpdateSetting(ctx, profileOne, "no_such_setting", 5); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("UpdateSetting returned %v, want ErrNotFound", err)
	}
}

// A stored date that is not a date is an error, not a zero date. A census dated
// 0001-01-01 because the text was unreadable is a wrong figure shown as a fact.
func TestStore_AStoredDateThatIsNotADateIsAnError(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, census := oneCensus(t, st, "REPO-DATE")
	saved, err := st.CreateCensus(ctx, profileOne, in, census)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	// The column CHECK is a shape check, so a shaped-but-impossible date gets
	// past it. The domain's parser is what rejects it.
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE census_report SET taken_on = '2026-13-01' WHERE profile_id = ? AND id = ?`,
		profileOne, saved.ID); err != nil {
		t.Fatalf("plant the bad date: %v", err)
	}
	if _, err := st.GetCensus(ctx, profileOne, saved.ID); err == nil {
		t.Errorf("a census dated 2026-13-01 was read back without complaint")
	}
}

// --- tenancy ----------------------------------------------------------------

func TestStore_ProfileIsolationOnReads(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.DB().ExecContext(ctx,
		`INSERT INTO profiles (id, name) VALUES (2, 'other')`); err != nil {
		t.Fatalf("make a second profile: %v", err)
	}

	in, census := oneCensus(t, st, "REPO-MINE")
	saved, err := st.CreateCensus(ctx, profileOne, in, census)
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if _, err := st.GetCensus(ctx, 2, saved.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("profile 2 read profile 1's census: %v", err)
	}
	list, err := st.ListCensuses(ctx, 2, 0)
	if err != nil {
		t.Fatalf("list for profile 2: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("profile 2 sees %d of profile 1's censuses", len(list))
	}
	sites, err := st.ListSites(ctx, 2, true)
	if err != nil {
		t.Fatalf("list catalogue for profile 2: %v", err)
	}
	if len(sites) != 0 {
		t.Errorf("profile 2 sees %d catalogue rows seeded for profile 1", len(sites))
	}
	if _, err := st.GetSite(ctx, 2, domain.SiteNodeNvmrc); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("profile 2 read profile 1's catalogue entry: %v", err)
	}
}

// A single-column REFERENCES parent(id) does not enforce tenancy. This is the
// must-fail case: the read-side isolation test above does not catch it.
func TestStore_CrossTenantInsertMustFail(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.DB().ExecContext(ctx,
		`INSERT INTO profiles (id, name) VALUES (2, 'other')`); err != nil {
		t.Fatalf("make a second profile: %v", err)
	}
	in, census := oneCensus(t, st, "REPO-TENANT")
	saved, err := st.CreateCensus(ctx, profileOne, in, census)
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	// Profile 2 pointing at profile 1's census must be refused by the composite
	// foreign key, not merely by a WHERE clause somewhere in Go.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO census_row (profile_id, census_id, row_no, site_code, severity)
		VALUES (2, ?, 1, ?, 4)`, saved.ID, domain.SiteNodeNvmrc); err == nil {
		t.Errorf("a profile-2 row pointing at profile 1's census was accepted")
	}

	// And an occurrence pointing across tenancy at a row.
	var rowID int64
	if err := st.DB().QueryRowContext(ctx,
		`SELECT id FROM census_row WHERE profile_id = ? AND census_id = ? ORDER BY row_no LIMIT 1`,
		profileOne, saved.ID).Scan(&rowID); err != nil {
		t.Fatalf("read a row id: %v", err)
	}
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no)
		VALUES (2, ?, 1, 'x', 1)`, rowID); err == nil {
		t.Errorf("a profile-2 occurrence pointing at profile 1's row was accepted")
	}
}

// A saved census points at the catalogue by NAME, which is the thing a later
// version renames. Without ON UPDATE CASCADE that rename is impossible on any
// install that has saved a census, and the app never opens again.
func TestStore_RenamingACatalogueCodeCarriesSavedRowsWithIt(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, census := oneCensus(t, st, "REPO-RENAME")
	if _, err := st.CreateCensus(ctx, profileOne, in, census); err != nil {
		t.Fatalf("save: %v", err)
	}
	before := countRows(t, st,
		`SELECT count(*) FROM census_row WHERE profile_id = ? AND site_code = ?`,
		profileOne, domain.SiteNodeNvmrc)
	if before == 0 {
		t.Fatal("no saved row points at the entry this test renames")
	}
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE version_site SET code = ? WHERE profile_id = ? AND code = ?`,
		domain.SiteNodeNvmrc+"-V2", profileOne, domain.SiteNodeNvmrc); err != nil {
		t.Fatalf("rename: %v", err)
	}
	after := countRows(t, st,
		`SELECT count(*) FROM census_row WHERE profile_id = ? AND site_code = ?`,
		profileOne, domain.SiteNodeNvmrc+"-V2")
	if after != before {
		t.Errorf("%d saved row(s) pointed at the old code and %d followed the rename", before, after)
	}
}

// oneCensus builds a small saveable census against the seeded catalogue.
func oneCensus(t *testing.T, st *SQLite, reference string) (domain.CensusInput, domain.Census) {
	t.Helper()
	files := []domain.InputFile{
		{Path: ".nvmrc", Content: "22.9.0\n"},
		{Path: "package.json", Content: "{ \"engines\": { \"node\": \">=22\" } }\n"},
	}
	sites, err := st.ListSites(context.Background(), profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	census := domain.Evaluate(files, "example", domain.NewCatalogue(sites), domain.CensusSettingsFrom(nil))
	in := domain.CensusInput{
		Reference: reference,
		Title:     "the example repository",
		RootLabel: "example",
		TakenOn:   mustDate(t, "2026-02-11"),
		Bundle:    domain.FormatBundle(files),
	}
	return in, census
}
