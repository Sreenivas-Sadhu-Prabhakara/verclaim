package domain

import (
	"strings"
	"testing"
)

// A repository whose every declaration agrees. It exists so that "nothing
// disagrees" is a result this suite has actually seen, rather than a state
// nothing ever reaches.
func agreeingRepo() []InputFile {
	return []InputFile{
		{Path: ".nvmrc", Content: lines("22.9.0")},
		{Path: "package.json", Content: lines(
			"{",
			"  \"name\": \"example\",",
			"  \"engines\": { \"node\": \">=22\" }",
			"}")},
		{Path: "Dockerfile", Content: lines("FROM node:22.9.0-alpine", "WORKDIR /app")},
		{Path: ".github/workflows/ci.yml", Content: lines(
			"jobs:",
			"  test:",
			"    steps:",
			"      - uses: actions/setup-node@v4",
			"        with:",
			"          node-version: 22.9.0")},
	}
}

// workflowSettingNode is a workflow whose one step sets a Node version. Every
// copy of it is a separate file, and therefore a separate build-fact site,
// however many of them carry the same number.
func workflowSettingNode(version string) string {
	return lines(
		"jobs:",
		"  test:",
		"    steps:",
		"      - uses: actions/setup-node@v4",
		"        with:",
		"          node-version: "+version)
}

func TestEvaluate_EverythingAgrees(t *testing.T) {
	c := Evaluate(agreeingRepo(), "agreeing", testCatalogue(t), testSettings())

	assertHits(t, c, []hit{
		{".nvmrc", 1, SiteNodeNvmrc, SevAgreed},
		{"Dockerfile", 1, SiteNodeDockerImage, SevAgreed},
		{"package.json", 3, SiteNodeEngines, SevAgreed},
		{".github/workflows/ci.yml", 6, SiteNodeWorkflow, SevAgreed},
	})
	if got := c.CountAt(SevContradiction); got != 0 {
		t.Errorf("a repository that agrees produced %d contradiction(s)", got)
	}
	if got := c.CountAt(SevDrift); got != 0 {
		t.Errorf("a repository that agrees produced %d drift row(s)", got)
	}
	if got := c.CountAt(SevUndecided); got != 0 {
		t.Errorf("a repository that agrees produced %d undecided row(s)", got)
	}
	if c.NothingDeclared() {
		t.Errorf("four declarations were found and NothingDeclared is true")
	}
}

// The anchor is what every row is stated against, so which row becomes the
// anchor is the first thing a test has to pin down.
func TestEvaluate_TheAnchorIsTheLowestRankedConcreteDeclaration(t *testing.T) {
	c := Evaluate(agreeingRepo(), "agreeing", testCatalogue(t), testSettings())
	if len(c.Anchors) != 1 {
		t.Fatalf("got %d anchor(s), want 1: %+v", len(c.Anchors), c.Anchors)
	}
	a := c.Anchors[0]
	if a.SiteCode != SiteNodeNvmrc {
		t.Errorf("the anchor is %s; .nvmrc ranks below every other node site", a.SiteCode)
	}
	if a.Group != "node" {
		t.Errorf("the anchor's group is %q, want %q", a.Group, "node")
	}
	if got := rowFor(t, c, SiteNodeNvmrc).Relation; got != RelAnchor {
		t.Errorf("the anchor row's relation is %q, want %q", got, RelAnchor)
	}
}

// A declared range is never the anchor while a concrete version is present,
// whatever the ranks say. The class ordering is what guarantees it, and it has
// to hold even when somebody re-ranks the catalogue.
func TestEvaluate_ADeclaredRangeIsNeverTheAnchorOverAConcreteVersion(t *testing.T) {
	sites := []Site{
		{ID: 1, Code: SiteNodeEngines, Ecosystem: EcosystemNode, Kind: KindConsumerClaim,
			Title: "engines", Locator: "engines.node", LeavesOpen: "x", AnchorRank: 1, Active: true},
		{ID: 2, Code: SiteNodeNvmrc, Ecosystem: EcosystemNode, Kind: KindDevPin,
			Title: "nvmrc", Locator: "file", LeavesOpen: "x", AnchorRank: 900, Active: true},
	}
	files := []InputFile{
		{Path: ".nvmrc", Content: lines("22.9.0")},
		{Path: "package.json", Content: lines("{ \"engines\": { \"node\": \">=22\" } }")},
	}
	c := Evaluate(files, "x", NewCatalogue(sites), testSettings())
	if c.Anchors[0].SiteCode != SiteNodeNvmrc {
		t.Errorf("the anchor is %s, but a concrete version outranks a declared range "+
			"whatever the catalogue's numbers say", c.Anchors[0].SiteCode)
	}
}

// The contradiction. This is the level that fires rarely, and it fires here
// because a repository that runs Node 20 while telling its consumers it needs
// 22 or newer is telling one of them something false.
func TestEvaluate_AConcreteVersionOutsideADeclaredRangeIsAContradiction(t *testing.T) {
	files := []InputFile{
		{Path: ".nvmrc", Content: lines("20.11.1")},
		{Path: "package.json", Content: lines("{ \"engines\": { \"node\": \">=22\" } }")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	row := rowFor(t, c, SiteNodeEngines)
	if row.Relation != RelExcludes {
		t.Fatalf("relation is %q, want %q", row.Relation, RelExcludes)
	}
	if row.Severity != SevContradiction {
		t.Errorf("severity is %d, want %d", row.Severity, SevContradiction)
	}
	if !strings.Contains(row.Note, "share no version") {
		t.Errorf("the note does not say why: %q", row.Note)
	}
}

// Two concrete versions that differ are NOT a contradiction. A build matrix
// runs several on purpose, and calling that a conflict would empty the level of
// meaning -- which is the whole reason it is a level and not the product.
func TestEvaluate_TwoConcreteVersionsThatDifferAreDriftAndNotAContradiction(t *testing.T) {
	files := []InputFile{
		{Path: ".nvmrc", Content: lines("22.9.0")},
		{Path: ".github/workflows/ci.yml", Content: lines("          node-version: 20.11.1")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	row := rowFor(t, c, SiteNodeWorkflow)
	if row.Severity != SevDrift {
		t.Fatalf("severity is %d (%s), want drift", row.Severity, row.Relation)
	}
	if c.CountAt(SevContradiction) != 0 {
		t.Errorf("a matrix that runs two versions produced a contradiction")
	}
}

// A language minimum is a floor, not an exact version. Reading `go 1.25.0` as
// "exactly 1.25.0" makes every repository whose CI runs 1.25.1 look broken.
func TestEvaluate_AGoDirectiveIsAFloorAndNotAnExactVersion(t *testing.T) {
	files := []InputFile{
		{Path: "go.mod", Content: lines("module x", "", "go 1.25.0")},
		{Path: ".github/workflows/ci.yml", Content: lines("          go-version: 1.25.1")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	row := rowFor(t, c, SiteGoModLanguage)
	if row.Normalised != ">= 1.25.0" {
		t.Errorf("go 1.25.0 resolved to %q, want %q", row.Normalised, ">= 1.25.0")
	}
	if row.Severity != SevAgreed {
		t.Errorf("severity is %d (%s: %s), want agreed", row.Severity, row.Relation, row.Note)
	}
}

// A go.mod toolchain pin and a go.mod language minimum say different things and
// sit on adjacent lines. Comparing them would report a conflict on a file that
// is exactly as the Go documentation asks for.
func TestEvaluate_AToolchainPinIsNotComparedWithTheLanguageMinimum(t *testing.T) {
	files := []InputFile{
		{Path: "go.mod", Content: lines("module x", "", "go 1.21.0", "", "toolchain go1.25.13")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if c.CountAt(SevContradiction) != 0 || c.CountAt(SevDrift) != 0 {
		t.Errorf("a go.mod with a 1.21 language line and a 1.25 toolchain produced "+
			"%d contradiction(s) and %d drift row(s); they are different assertions",
			c.CountAt(SevContradiction), c.CountAt(SevDrift))
	}
	lang := rowFor(t, c, SiteGoModLanguage)
	tool := rowFor(t, c, SiteGoModToolchain)
	if lang.Group == tool.Group {
		t.Errorf("both rows landed in group %q; a toolchain pin has its own group", lang.Group)
	}
}

// Two package managers pinned at different versions are two different tools,
// and comparing them would be an invented conflict.
func TestEvaluate_TwoDifferentToolsAreNeverCompared(t *testing.T) {
	files := []InputFile{
		{Path: "a/package.json", Content: lines("{ \"packageManager\": \"pnpm@10.28.1\" }")},
		{Path: "b/package.json", Content: lines("{ \"packageManager\": \"yarn@4.5.0\" }")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if c.CountAt(SevContradiction) != 0 || c.CountAt(SevDrift) != 0 {
		t.Errorf("pnpm@10 and yarn@4 were compared with each other")
	}
	if len(c.Anchors) != 2 {
		t.Errorf("got %d anchor(s), want one per tool: %+v", len(c.Anchors), c.Anchors)
	}
}

// The same tool pinned twice at different versions IS drift, and it is the one
// finding a prototype of this app turned up on a large real repository.
func TestEvaluate_OneToolPinnedTwiceIsDrift(t *testing.T) {
	files := []InputFile{
		{Path: "a/package.json", Content: lines("{ \"packageManager\": \"pnpm@10.28.1\" }")},
		{Path: "b/package.json", Content: lines("{ \"packageManager\": \"pnpm@9.14.2\" }")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if c.CountAt(SevDrift) != 1 {
		t.Errorf("got %d drift row(s), want 1: %v", c.CountAt(SevDrift), hitsOf(c))
	}
	// Both pins can be in force at once, in different directories, so this is
	// not a contradiction however far apart the two versions are.
	if c.CountAt(SevContradiction) != 0 {
		t.Errorf("two pins of one tool in different directories were called a contradiction")
	}
}

// Identical assertions collapse. A monorepo with forty-five go.mod files all
// saying the same thing is one row, or the rows that matter are buried.
func TestEvaluate_IdenticalAssertionsCollapseToOneRowWithAFileCount(t *testing.T) {
	files := []InputFile{}
	for _, dir := range []string{"a", "b", "c", "d", "e"} {
		files = append(files, InputFile{
			Path:    dir + "/go.mod",
			Content: lines("module example.com/"+dir, "", "go 1.25.0"),
		})
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if got := countOf(c, SiteGoModLanguage); got != 1 {
		t.Fatalf("five identical go directives produced %d row(s), want 1", got)
	}
	row := rowFor(t, c, SiteGoModLanguage)
	if row.FileCount != 5 {
		t.Errorf("the row says it was found in %d file(s), want 5", row.FileCount)
	}
	if len(row.Occurrences) != 5 {
		t.Errorf("the row kept %d occurrence(s), want 5", len(row.Occurrences))
	}
	if row.At().Path != "a/go.mod" {
		t.Errorf("the row anchors at %q; occurrences are in file order", row.At().Path)
	}
}

// Two files saying nearly the same thing do NOT collapse: they are two pieces
// of text somebody has to maintain.
func TestEvaluate_DifferentTextDoesNotCollapse(t *testing.T) {
	files := []InputFile{
		{Path: "a/go.mod", Content: lines("module a", "", "go 1.25.0")},
		{Path: "b/go.mod", Content: lines("module b", "", "go 1.25")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if got := countOf(c, SiteGoModLanguage); got != 2 {
		t.Errorf("`go 1.25.0` and `go 1.25` produced %d row(s), want 2", got)
	}
}

// The undecided class, once per reason a detector can produce. This is the half
// of the report that a repository built on reusable workflows is mostly made
// of, and every branch that can reach it is exercised.
func TestEvaluate_EveryUndecidedReasonIsReportedAsItsOwnClass(t *testing.T) {
	cases := []struct {
		name   string
		file   InputFile
		code   string
		reason UndecidedReason
	}{
		{"a CI expression", InputFile{Path: ".github/workflows/a.yml",
			Content: lines("          node-version: ${{ matrix.node }}")},
			SiteNodeWorkflow, ReasonExpression},
		{"a floating tag", InputFile{Path: ".nvmrc", Content: lines("lts/*")},
			SiteNodeNvmrc, ReasonFloatingTag},
		{"an untagged image", InputFile{Path: "Dockerfile", Content: lines("FROM python")},
			SitePythonDockerImage, ReasonUntagged},
		{"a digest pin", InputFile{Path: "Dockerfile", Content: lines("FROM golang@sha256:abc123")},
			SiteGoDockerImage, ReasonDigest},
		{"a build variable", InputFile{Path: "Dockerfile", Content: lines("ARG V=20", "FROM node:${V}")},
			SiteNodeDockerImage, ReasonVariable},
		{"a pointer at another file", InputFile{Path: ".github/workflows/a.yml",
			Content: lines("          python-version-file: .python-version")},
			SitePythonWorkflow, ReasonIndirect},
		{"something the grammar cannot read", InputFile{Path: ".python-version",
			Content: lines("pypy-7.3.16-x86")},
			SitePythonVersionFile, ReasonUnreadable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := Evaluate([]InputFile{tc.file}, "x", testCatalogue(t), testSettings())
			row := rowFor(t, c, tc.code)
			if row.Relation != RelUndecided {
				t.Fatalf("relation is %q, want %q (normalised %q)", row.Relation, RelUndecided, row.Normalised)
			}
			if row.UndecidedReason != tc.reason {
				t.Errorf("reason is %q, want %q", row.UndecidedReason, tc.reason)
			}
			if row.Normalised != "" {
				t.Errorf("an undecided row rendered a version: %q. Nothing here may guess.", row.Normalised)
			}
			if row.Severity != SevUndecided {
				t.Errorf("severity is %d, want %d", row.Severity, SevUndecided)
			}
			if len(c.UndecidedReasons) != 1 || c.UndecidedReasons[0].Reason != tc.reason {
				t.Errorf("the summary does not carry the reason: %+v", c.UndecidedReasons)
			}
		})
	}
}

// A group whose every site is unresolvable has no anchor, and every row in it
// says so rather than one of them being picked arbitrarily.
func TestEvaluate_AGroupWithNothingResolvableHasNoAnchor(t *testing.T) {
	files := []InputFile{
		{Path: ".github/workflows/a.yml", Content: lines("          node-version: ${{ matrix.node }}")},
		{Path: "Dockerfile", Content: lines("FROM node:latest")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	for _, r := range c.Rows {
		if r.Relation != RelUndecided {
			t.Errorf("%s is %q; nothing in this repository could be resolved", r.SiteCode, r.Relation)
		}
	}
	if len(c.Anchors) != 0 {
		t.Errorf("got %d anchor(s) in a repository where nothing resolved", len(c.Anchors))
	}
}

// The degenerate input. A repository this app read nothing out of is a
// repository this app has said nothing about, and it must not read as a clean
// bill of health.
func TestEvaluate_NothingDeclaredIsNeutralAndNotClean(t *testing.T) {
	files := []InputFile{
		{Path: "README.md", Content: lines("# example")},
		{Path: "src/main.go", Content: lines("package main")},
	}
	c := Evaluate(files, "empty-repo", testCatalogue(t), testSettings())
	if !c.NothingDeclared() {
		t.Fatalf("got %d row(s), want none", c.Count())
	}
	if c.FilesRead != 0 {
		t.Errorf("read %d file(s); neither of these is a candidate", c.FilesRead)
	}
	text := c.Text(TextOptions{Verbose: true})
	if !strings.Contains(text, "no file here declares a version") {
		t.Errorf("the report does not say nothing was declared:\n%s", text)
	}
	if !strings.Contains(text, "Nothing was compared") {
		t.Errorf("the report does not say nothing was compared:\n%s", text)
	}
}

// A file the catalogue has no active entry for produces no row at all, and the
// census says how many it dropped. That is what makes the seeded rows
// load-bearing rather than documentation.
func TestEvaluate_ARetiredCatalogueEntryStopsItsRows(t *testing.T) {
	sites := []Site{
		{ID: 1, Code: SiteNodeNvmrc, Ecosystem: EcosystemNode, Kind: KindDevPin,
			Title: "nvmrc", Locator: "file", LeavesOpen: "x", AnchorRank: 10, Active: false},
	}
	files := []InputFile{{Path: ".nvmrc", Content: lines("22.9.0")}}
	c := Evaluate(files, "x", NewCatalogue(sites), testSettings())
	if c.Count() != 0 {
		t.Errorf("a retired entry still produced %d row(s)", c.Count())
	}
	if c.SitesFound != 1 {
		t.Errorf("the declaration was not found at all; SitesFound = %d", c.SitesFound)
	}
	if c.SitesWithoutCatalogueEntry != 1 {
		t.Errorf("the census dropped %d site(s) without saying so, want 1", c.SitesWithoutCatalogueEntry)
	}
}

// Coverage is exactly one line per ecosystem that has rows, and every figure in
// it names what it is out of.
func TestEvaluate_CoverageIsOneLinePerEcosystemAndNamesItsDenominator(t *testing.T) {
	files := append(agreeingRepo(),
		InputFile{Path: "pyproject.toml", Content: lines("[project]", "requires-python = \">=3.10\"")},
		InputFile{Path: "go.mod", Content: lines("module x", "", "go 1.25.0")},
	)
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if len(c.Coverage) != 3 {
		t.Fatalf("got %d coverage line(s), want one per ecosystem present: %+v", len(c.Coverage), c.Coverage)
	}
	for _, cov := range c.Coverage {
		if strings.Contains(cov.Text, "\n") {
			t.Errorf("the coverage line for %s is more than one line:\n%s", cov.Ecosystem, cov.Text)
		}
	}
	node := c.Coverage[0]
	if node.Ecosystem != EcosystemNode {
		t.Fatalf("the first coverage line is for %s", node.Ecosystem)
	}
	if node.BuildFactSites != 2 || node.Inside != 2 {
		t.Errorf("node coverage says %d of %d, want 2 of 2", node.Inside, node.BuildFactSites)
	}
	if !strings.Contains(node.Text, "2 of 2") {
		t.Errorf("the line does not name its denominator: %q", node.Text)
	}
}

// A package.json the JSON parser cannot finish is not a package.json that
// declares nothing.
//
// This is the README's own bundle recipe: `head -n 2000 .nvmrc package.json`
// truncates a long package.json mid-object, and the engines range it carries on
// line 3 is a real declaration that a real conflict turns on. It is reported,
// and the file is named as one this census only read part of.
func TestEvaluate_ATruncatedPackageJSONStillReportsWhatItRead(t *testing.T) {
	files := []InputFile{
		{Path: ".nvmrc", Content: lines("20.11.1")},
		{Path: "package.json", Content: lines(
			"{",
			"  \"name\": \"example\",",
			"  \"engines\": { \"node\": \">=22\" },",
			"  \"dependencies\": {",
			"    \"left-pad\": \"1.0.0\",")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	row := rowFor(t, c, SiteNodeEngines)
	if row.Severity != SevContradiction {
		t.Errorf("the engines range came back at severity %d, want the contradiction: %s", row.Severity, row.Note)
	}
	if len(c.FilesPartlyRead) != 1 || c.FilesPartlyRead[0] != "package.json" {
		t.Errorf("FilesPartlyRead = %v, want [package.json]", c.FilesPartlyRead)
	}
	text := c.Text(TextOptions{})
	if !strings.Contains(text, "package.json is not valid JSON") {
		t.Errorf("the report does not name the file it only partly read:\n%s", text)
	}
}

// And when nothing at all could be read out of it, the file is still named.
// Silence about a file this app could not parse is the failure mode: it makes a
// repository that declares a range look like one that declares nothing.
func TestEvaluate_AnUnparseablePackageJSONIsNamed(t *testing.T) {
	files := []InputFile{
		{Path: ".nvmrc", Content: lines("20.11.1")},
		{Path: "package.json", Content: lines("{ this is not json")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	if countOf(c, SiteNodeEngines) != 0 {
		t.Errorf("a file nothing could be read out of produced a row; it must not guess")
	}
	if len(c.FilesPartlyRead) != 1 {
		t.Fatalf("FilesPartlyRead = %v, want [package.json]", c.FilesPartlyRead)
	}
	text := c.Text(TextOptions{})
	if !strings.Contains(text, "package.json is not valid JSON") {
		t.Errorf("the report is silent about a file it could not read:\n%s", text)
	}
	if strings.Contains(text, "nothing declares a supported range") {
		t.Errorf("the coverage line states as fact what the unread file might have said:\n%s", text)
	}
}

// The coverage line counts PLACES, not distinct values.
//
// This is the case the one-line cap hides: rows collapse by value, so five
// workflow files carrying two values are two rows. A line that counted rows
// while saying "sites" would tell a reader that one of two build sites is
// inside the declared range, when the truth is four of five files are.
func TestEvaluate_CoverageCountsSitesNotCollapsedValues(t *testing.T) {
	files := []InputFile{
		{Path: "package.json", Content: lines("{ \"engines\": { \"node\": \">=22\" } }")},
		{Path: ".github/workflows/legacy.yml", Content: workflowSettingNode("20")},
	}
	for _, name := range []string{"a", "b", "c", "d"} {
		files = append(files, InputFile{
			Path:    ".github/workflows/" + name + ".yml",
			Content: workflowSettingNode("24"),
		})
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	cov := c.Coverage[0]
	if cov.Ecosystem != EcosystemNode {
		t.Fatalf("the first coverage line is for %s", cov.Ecosystem)
	}
	if cov.BuildFactSites != 5 {
		t.Errorf("BuildFactSites = %d, want 5: five workflow files each declare one", cov.BuildFactSites)
	}
	if cov.Resolved != 5 {
		t.Errorf("Resolved = %d, want 5", cov.Resolved)
	}
	if cov.Inside != 4 {
		t.Errorf("Inside = %d, want 4: four of the five files run 24, which is inside >=22", cov.Inside)
	}
	if !strings.Contains(cov.Text, "4 of 5 build-fact sites") {
		t.Errorf("the line does not state the fraction a reader would check: %q", cov.Text)
	}
	// And the collapsed row count is deliberately NOT that number, which is
	// the whole reason this test exists.
	if c.Count() != 3 {
		t.Errorf("got %d row(s), want 3: the five files collapse to two values", c.Count())
	}
}

// The same arithmetic on the floor side: one declared range written in four
// files is four sites, and a reader who sees the count knows how many places
// they would have to edit.
func TestEvaluate_CoverageCountsADeclaredRangeOncePerFile(t *testing.T) {
	files := []InputFile{}
	for _, dir := range []string{"a", "b", "c", "d"} {
		files = append(files, InputFile{
			Path:    dir + "/package.json",
			Content: lines("{ \"engines\": { \"node\": \">=22\" } }"),
		})
	}
	files = append(files, InputFile{Path: "Dockerfile", Content: lines("FROM node:24.1.0-alpine")})
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	cov := c.Coverage[0]
	if cov.FloorCount != 4 {
		t.Errorf("FloorCount = %d, want 4: four package.json files each declare the range", cov.FloorCount)
	}
	if cov.BuildFactSites != 1 || cov.Inside != 1 {
		t.Errorf("coverage = %d of %d, want 1 of 1", cov.Inside, cov.BuildFactSites)
	}
}

// An unresolvable build-fact site is not a build-fact site that failed: it is
// one nothing is known about, and the coverage line has to keep the two apart.
func TestEvaluate_CoverageDoesNotCountAnUnresolvedSiteAsOutsideTheRange(t *testing.T) {
	files := []InputFile{
		{Path: "package.json", Content: lines("{ \"engines\": { \"node\": \">=22\" } }")},
		{Path: "Dockerfile", Content: lines("FROM node:lts-alpine")},
	}
	c := Evaluate(files, "x", testCatalogue(t), testSettings())
	cov := c.Coverage[0]
	if cov.BuildFactSites != 1 || cov.Resolved != 0 || cov.Inside != 0 {
		t.Errorf("coverage = %d site(s), %d resolved, %d inside; want 1, 0, 0", cov.BuildFactSites, cov.Resolved, cov.Inside)
	}
	if !strings.Contains(cov.Text, "could be resolved") {
		t.Errorf("the line does not say the site could not be resolved: %q", cov.Text)
	}
}

// The row cap. A short table shown as a whole one would be worse than no table.
func TestEvaluate_TruncationIsDeclared(t *testing.T) {
	files := []InputFile{}
	for _, dir := range []string{"a", "b", "c", "d"} {
		files = append(files, InputFile{
			Path:    dir + "/go.mod",
			Content: lines("module "+dir, "", "go 1.2"+dir[:1]+".0"),
		})
	}
	settings := testSettings()
	settings.MaxRows = 2
	c := Evaluate(files, "x", testCatalogue(t), settings)
	if !c.Truncated || c.TruncatedAt != 2 {
		t.Fatalf("truncated=%v at %d, want true at 2", c.Truncated, c.TruncatedAt)
	}
	if c.Count() != 2 {
		t.Errorf("got %d row(s) after truncation, want 2", c.Count())
	}
	if !strings.Contains(c.Text(TextOptions{}), "the table stops at 2 rows") {
		t.Errorf("the report does not say it was cut")
	}
}

// A file over the size setting is named, not counted. A file nobody read is a
// file this census says nothing about.
func TestEvaluate_AFileOverTheSizeSettingIsNamed(t *testing.T) {
	settings := testSettings()
	settings.MaxFileBytes = 10
	files := []InputFile{{Path: ".nvmrc", Content: lines(strings.Repeat("2", 40))}}
	c := Evaluate(files, "x", testCatalogue(t), settings)
	if len(c.FilesTooLarge) != 1 || c.FilesTooLarge[0] != ".nvmrc" {
		t.Fatalf("FilesTooLarge = %v, want [.nvmrc]", c.FilesTooLarge)
	}
	if !strings.Contains(c.Text(TextOptions{}), "was not read") {
		t.Errorf("the report does not say the file was skipped")
	}
}

// The file-count setting, reported as its own number rather than folded into
// the files-read count.
func TestEvaluate_TheFileCountSettingIsReported(t *testing.T) {
	settings := testSettings()
	settings.MaxFiles = 1
	files := []InputFile{
		{Path: "a/.nvmrc", Content: lines("20")},
		{Path: "b/.nvmrc", Content: lines("22")},
		{Path: "c/.nvmrc", Content: lines("24")},
	}
	c := Evaluate(files, "x", testCatalogue(t), settings)
	if c.FilesRead != 1 || c.FilesBeyondLimit != 2 {
		t.Errorf("read %d and skipped %d, want 1 and 2", c.FilesRead, c.FilesBeyondLimit)
	}
}

// Two runs over the same bytes produce the same table in the same order. It is
// what lets a saved census be compared against a fresh one.
func TestEvaluate_IsDeterministic(t *testing.T) {
	a := Evaluate(agreeingRepo(), "x", testCatalogue(t), testSettings())
	b := Evaluate(agreeingRepo(), "x", testCatalogue(t), testSettings())
	if a.Text(TextOptions{Verbose: true}) != b.Text(TextOptions{Verbose: true}) {
		t.Errorf("two runs over the same files produced different reports")
	}
}

// Every row carries what it does not settle. It is the part a version checker
// normally leaves out, and it is why a row is worth reading.
func TestEvaluate_EveryRowSaysWhatItDoesNotSettle(t *testing.T) {
	c := Evaluate(agreeingRepo(), "x", testCatalogue(t), testSettings())
	if c.Count() == 0 {
		t.Fatal("no rows")
	}
	for _, r := range c.Rows {
		if strings.TrimSpace(r.LeavesOpen) == "" {
			t.Errorf("%s at %s carries no statement of what it does not settle", r.SiteCode, r.At())
		}
		if strings.TrimSpace(r.Note) == "" {
			t.Errorf("%s at %s carries no note", r.SiteCode, r.At())
		}
	}
}

func TestSeverityAndRelation(t *testing.T) {
	for _, s := range []Severity{SevContradiction, SevDrift, SevUndecided, SevAgreed} {
		if !s.Known() {
			t.Errorf("severity %d is not known", s)
		}
		if s.Label() == "" || s.Short() == "" {
			t.Errorf("severity %d has no words", s)
		}
	}
	if Severity(9).Known() {
		t.Errorf("9 is outside the four-level scale and Known said otherwise")
	}
	if got := Severity(9).Label(); got != "outside the four-level scale" {
		t.Errorf("a severity outside the scale renders as %q", got)
	}
	for _, r := range []Relation{RelAnchor, RelAgrees, RelAdmits} {
		if r.Severity() != SevAgreed {
			t.Errorf("%q is not an agreeing relation", r)
		}
	}
	if RelExcludes.Severity() != SevContradiction {
		t.Errorf("excludes is not a contradiction")
	}
	if RelDiffers.Severity() != SevDrift {
		t.Errorf("differs is not drift")
	}
	for _, r := range []Relation{RelUndecided, RelUnanchored} {
		if r.Severity() != SevUndecided {
			t.Errorf("%q is not undecided", r)
		}
	}
}

func TestKindClasses(t *testing.T) {
	cases := map[Kind]Class{
		KindDevPin:          ClassConcrete,
		KindBuildFact:       ClassConcrete,
		KindConsumerClaim:   ClassFloor,
		KindLanguageMinimum: ClassFloor,
		KindToolchainPin:    ClassTool,
		Kind("invented"):    ClassUnknown,
	}
	for kind, class := range cases {
		if got := kind.Class(); got != class {
			t.Errorf("%q is in class %q, want %q", kind, got, class)
		}
	}
}

func TestSourceHelpers(t *testing.T) {
	if !SourceSeed.Valid() || !SourceUser.Valid() || Source("other").Valid() {
		t.Errorf("Source.Valid accepts the wrong set")
	}
	if !SourceSeed.IsDefault() || SourceUser.IsDefault() {
		t.Errorf("only a seed row is still a default")
	}
}

func TestCensusSettingsFrom(t *testing.T) {
	t.Run("an empty database still produces a census", func(t *testing.T) {
		got := CensusSettingsFrom(nil)
		if got != (CensusSettings{
			MaxFileBytes: DefaultMaxFileBytes,
			MaxFiles:     DefaultMaxFiles,
			MaxRows:      DefaultMaxRows,
			ExcerptChars: DefaultExcerptChars,
		}) {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("a stored value wins and a non-positive one does not", func(t *testing.T) {
		got := CensusSettingsFrom([]Setting{
			{Key: SettingMaxRows, ValueInt: 7},
			{Key: SettingMaxFiles, ValueInt: 0},
			{Key: "something else", ValueInt: 3},
		})
		if got.MaxRows != 7 {
			t.Errorf("MaxRows = %d, want 7", got.MaxRows)
		}
		if got.MaxFiles != DefaultMaxFiles {
			t.Errorf("a zero setting overrode the default")
		}
	})
}
