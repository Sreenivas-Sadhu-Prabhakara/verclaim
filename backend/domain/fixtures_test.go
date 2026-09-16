package domain

import (
	"strings"
	"testing"
)

// The fixtures.
//
// Every one of them is a small file written by hand, with the physical line
// numbers counted by hand beside it, so that a test can assert the exact
// catalogue code AND the exact line every row lands on. A census that finds the
// right declaration on the wrong line is telling the reader something false,
// and a line number is the one thing in a table nobody can sanity-check by eye.

func lines(text ...string) string { return strings.Join(text, "\n") + "\n" }

// --- the catalogue a domain test is evaluated against -----------------------

// catalogueConvention is the classification the shipped catalogue gives every
// code. It is written out here rather than read out of db/seed/reference.sql so
// that this package needs no file at all, and a store test asserts that the
// shipped seed says exactly the same thing -- so the corpus this package is
// tested against and the corpus that ships cannot drift apart silently.
var catalogueConvention = map[string]struct {
	ecosystem  Ecosystem
	kind       Kind
	anchorRank int
}{
	SiteNodeNvmrc:          {EcosystemNode, KindDevPin, 10},
	SiteNodeVersionFile:    {EcosystemNode, KindDevPin, 12},
	SiteNodeToolVersions:   {EcosystemNode, KindDevPin, 14},
	SiteNodeMise:           {EcosystemNode, KindDevPin, 16},
	SiteNodeVolta:          {EcosystemNode, KindDevPin, 18},
	SiteNodeEngines:        {EcosystemNode, KindConsumerClaim, 50},
	SiteNodePackageManager: {EcosystemNode, KindToolchainPin, 10},
	SiteNodeDockerImage:    {EcosystemNode, KindBuildFact, 30},
	SiteNodeWorkflow:       {EcosystemNode, KindBuildFact, 32},
	SiteNodeNetlify:        {EcosystemNode, KindBuildFact, 34},

	SitePythonVersionFile:  {EcosystemPython, KindDevPin, 10},
	SitePythonToolVersions: {EcosystemPython, KindDevPin, 14},
	SitePythonMise:         {EcosystemPython, KindDevPin, 16},
	SitePythonRequires:     {EcosystemPython, KindConsumerClaim, 50},
	SitePythonSetupCfg:     {EcosystemPython, KindConsumerClaim, 52},
	SitePythonDockerImage:  {EcosystemPython, KindBuildFact, 30},
	SitePythonWorkflow:     {EcosystemPython, KindBuildFact, 32},
	SitePythonNetlify:      {EcosystemPython, KindBuildFact, 34},

	SiteGoVersionFile:  {EcosystemGo, KindDevPin, 10},
	SiteGoToolVersions: {EcosystemGo, KindDevPin, 14},
	SiteGoMise:         {EcosystemGo, KindDevPin, 16},
	SiteGoModLanguage:  {EcosystemGo, KindLanguageMinimum, 50},
	SiteGoModToolchain: {EcosystemGo, KindToolchainPin, 10},
	SiteGoDockerImage:  {EcosystemGo, KindBuildFact, 30},
	SiteGoWorkflow:     {EcosystemGo, KindBuildFact, 32},
	SiteGoNetlify:      {EcosystemGo, KindBuildFact, 34},
}

// testCatalogue is every code this package can produce a row for, active, with
// the classification the convention gives it.
func testCatalogue(t *testing.T) Catalogue {
	t.Helper()
	sites := make([]Site, 0, len(AllSiteCodes))
	for i, code := range AllSiteCodes {
		spec, known := catalogueConvention[code]
		if !known {
			t.Fatalf("catalogue code %q has no entry in the convention this package is tested against", code)
		}
		sites = append(sites, Site{
			ID:         int64(i + 1),
			Code:       code,
			Ecosystem:  spec.ecosystem,
			Kind:       spec.kind,
			Title:      "the place named by " + code,
			Locator:    "where " + code + " sits",
			LeavesOpen: "what " + code + " does not settle",
			AnchorRank: spec.anchorRank,
			Active:     true,
			Source:     SourceSeed,
		})
	}
	return NewCatalogue(sites)
}

func testSettings() CensusSettings {
	return CensusSettings{
		MaxFileBytes: DefaultMaxFileBytes,
		MaxFiles:     DefaultMaxFiles,
		MaxRows:      DefaultMaxRows,
		ExcerptChars: DefaultExcerptChars,
	}
}

// --- assertions -------------------------------------------------------------

// hit is one expected row: a catalogue code, where it was first found, and
// what the census made of it.
type hit struct {
	path     string
	line     int
	code     string
	severity Severity
}

func hitsOf(c Census) []hit {
	out := make([]hit, 0, len(c.Rows))
	for _, r := range c.Rows {
		at := r.At()
		out = append(out, hit{path: at.Path, line: at.Line, code: r.SiteCode, severity: r.Severity})
	}
	return out
}

func assertHits(t *testing.T, c Census, want []hit) {
	t.Helper()
	got := hitsOf(c)
	if len(got) != len(want) {
		t.Errorf("got %d row(s), want %d", len(got), len(want))
		for i, g := range got {
			t.Logf("  got[%d]  %s:%d  %s  sev %d  -- %s", i, g.path, g.line, g.code, g.severity, c.Rows[i].Note)
		}
		for i, w := range want {
			t.Logf("  want[%d] %s:%d  %s  sev %d", i, w.path, w.line, w.code, w.severity)
		}
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %s:%d %s sev %d, want %s:%d %s sev %d (note: %s)",
				i+1, got[i].path, got[i].line, got[i].code, got[i].severity,
				want[i].path, want[i].line, want[i].code, want[i].severity, c.Rows[i].Note)
		}
	}
}

// rowFor returns the one row with this catalogue code, failing when there is
// not exactly one.
func rowFor(t *testing.T, c Census, code string) Row {
	t.Helper()
	var found []Row
	for _, r := range c.Rows {
		if r.SiteCode == code {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		t.Fatalf("wanted exactly one %s row, got %d: %v", code, len(found), hitsOf(c))
	}
	return found[0]
}

func countOf(c Census, code string) int {
	n := 0
	for _, r := range c.Rows {
		if r.SiteCode == code {
			n++
		}
	}
	return n
}
