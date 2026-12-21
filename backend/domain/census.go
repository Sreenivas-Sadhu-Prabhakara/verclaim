package domain

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// The census.
//
// What this app produces is a table: every place in a repository that declares
// a version of Node, Python or Go, normalised into one shape, each row stated
// relative to one declaration per comparison group. Four things follow from
// that and are done here rather than anywhere else:
//
//   - Identical assertions collapse to one row carrying a file count. A Go
//     monorepo with forty-five go.mod files all saying the same thing is one
//     row, or the report is unreadable and the rows that matter are buried.
//   - Nothing is compared across incompatible kinds. An `engines.node` range
//     and a Dockerfile tag are different assertions, and a checker that equates
//     them reports conflicts that are not there.
//   - A value that cannot be resolved from the files is its own class, with
//     the reason printed. It is never guessed and never counted as zero.
//   - Every row says what it does not settle.

// Occurrence is one place a declaration was found.
type Occurrence struct {
	// Path is the file, relative to the walked root.
	Path string
	// Line is the 1-based physical line in that file.
	Line int
	// Locator is where inside the file the value sits.
	Locator string
}

// String renders the anchor the way editors and scripts already read one.
func (o Occurrence) String() string { return fmt.Sprintf("%s:%d", o.Path, o.Line) }

// Row is one line of the census: one assertion, however many files make it.
type Row struct {
	// RowNo is the row's 1-based position in report order.
	RowNo int
	// SiteCode is the catalogue entry this row is explained by.
	SiteCode string
	// Ecosystem and Kind are copied from the catalogue row at census time, so
	// a saved census keeps the classification it was produced under.
	Ecosystem Ecosystem
	Kind      Kind
	// Tool is the pinned tool's name for a toolchain pin, empty otherwise.
	Tool string
	// Group is the comparison group this row was compared inside.
	Group string
	// RawValue is the declaration as written, truncated to the excerpt
	// setting.
	RawValue string
	// Normalised is the resolved version set, rendered. It is empty for an
	// undecided row, because there is nothing to render and printing a guess
	// would be the whole defect this app exists to avoid.
	Normalised string
	// Severity and Relation are how this row stands to its group's anchor.
	Severity Severity
	Relation Relation
	// UndecidedReason is set only when Relation is undecided.
	UndecidedReason UndecidedReason
	// Occurrences are every place this identical assertion was found, in path
	// order. FileCount is how many distinct files that is.
	Occurrences []Occurrence
	FileCount   int
	// SiteTitle and LeavesOpen are copied from the catalogue row, so an edit
	// to the catalogue changes what the NEXT census says and never what an old
	// one said.
	SiteTitle  string
	LeavesOpen string
	// Note is the computed half of the explanation: what this row's value is,
	// in this census, against this anchor.
	Note string
}

// At returns the row's first occurrence, which is what a one-line report
// prints. A row always has at least one.
func (r Row) At() Occurrence {
	if len(r.Occurrences) == 0 {
		return Occurrence{}
	}
	return r.Occurrences[0]
}

// Coverage is the one line per ecosystem that says whether anything actually
// executes what the repository declares it supports.
//
// One line, deliberately. Two-sided coverage between a declared set and an
// observed corpus is a whole report in its own right and it is not this app's;
// here it is a single sentence that names its numerator and its denominator,
// so a reader can see the gap without the census turning into a different
// product.
type Coverage struct {
	Ecosystem Ecosystem
	// BuildFactSites is how many build-fact SITES were found, resolved or not:
	// places, counted one per file and line, not distinct values.
	//
	// Places and not values, because the sentence says "sites" and a reader
	// reads that as places. Five workflow files, four of them on Node 24 and
	// one on Node 20, are five sites; collapsed by value they are two rows,
	// and a line that said "1 of 2" about them would tell a reader that half
	// their build ran something unsupported when it is one file in five.
	BuildFactSites int
	// Resolved is how many of those sites the version grammar could read. The
	// two numbers are separate because a build-fact site nobody can resolve is
	// not a build-fact site that fell outside the range: it is one this app
	// has nothing to say about, and folding the two together would report a
	// blind spot as a result.
	Resolved int
	// Inside is how many of the resolved sites fall entirely within the
	// declared range.
	Inside int
	// FloorCount is how many sites declared a range that resolved.
	FloorCount int
	// FloorText is the intersection of every declared range, rendered, or
	// empty when nothing declares one.
	FloorText string
	// Text is the whole line, as the report prints it.
	Text string
}

// Census is everything one run produced.
type Census struct {
	// RootLabel is what the caller called the thing it walked. It is a label,
	// not a path this app opens: the domain does no file I/O.
	RootLabel string
	// FilesOffered is how many files the caller handed over.
	FilesOffered int
	// FilesRead is how many of those a detector actually read.
	FilesRead int
	// FilesTooLarge are the paths skipped for being over the size setting.
	// They are named, not counted: a file that was not read is a file this
	// census says nothing about.
	FilesTooLarge []string
	// FilesPartlyRead are the paths whose shape was recognised but whose own
	// syntax stopped the reader part-way -- a package.json that is not valid
	// JSON. They are named for the same reason FilesTooLarge are: whatever
	// this census says about such a file is drawn from the part that parsed,
	// and a reader who is not told that would read silence about the rest as
	// an answer about the rest.
	FilesPartlyRead []string
	// FilesBeyondLimit is how many candidate files were left unread because
	// the file-count setting was reached.
	FilesBeyondLimit int
	// SitesFound is how many raw declarations the detectors reported, before
	// collapsing and before the catalogue was consulted.
	SitesFound int
	// SitesWithoutCatalogueEntry is how many were dropped because the
	// catalogue carries no active entry for them.
	SitesWithoutCatalogueEntry int
	// SitesConsidered is how many catalogue entries were active.
	SitesConsidered int
	// Rows are the census, in report order.
	Rows []Row
	// Coverage is one line per ecosystem that has rows.
	Coverage []Coverage
	// Anchors names the anchor row of each comparison group, in group order.
	Anchors []AnchorNote
	// SeverityCounts holds how many rows landed at each level, indexed by
	// severity 1 to 4. Index 0 counts rows whose severity is outside the
	// scale, which nothing here produces and which a stored row could.
	SeverityCounts [5]int
	// UndecidedReasons counts the undecided rows by reason, so the class is
	// reported as a class.
	UndecidedReasons []ReasonCount
	// Truncated is true when the row list was cut at the max-rows setting, so
	// a reader is never shown a short table as if it were the whole one.
	Truncated   bool
	TruncatedAt int
}

// AnchorNote is one group's anchor, for the header line above its rows.
type AnchorNote struct {
	Group      string
	Ecosystem  Ecosystem
	SiteCode   string
	Normalised string
	At         Occurrence
	Kind       Kind
}

// ReasonCount is one undecided reason and how many rows carry it.
type ReasonCount struct {
	Reason UndecidedReason
	Count  int
}

// NothingDeclared reports whether the census found no declaration at all.
//
// It is a neutral state, not a clean bill: a repository this app read nothing
// out of is a repository this app has said nothing about. The interface and
// the command line both print it as such, and never as "everything agrees".
func (c Census) NothingDeclared() bool { return len(c.Rows) == 0 }

// Count is how many rows the census carries.
func (c Census) Count() int { return len(c.Rows) }

// CountAt is how many rows landed at one severity.
func (c Census) CountAt(s Severity) int {
	if s < 0 || int(s) >= len(c.SeverityCounts) {
		return 0
	}
	return c.SeverityCounts[s]
}

// Worst is the most serious severity present, and false when there are no
// rows.
func (c Census) Worst() (Severity, bool) {
	for s := SeverityLowest; s <= SeverityHighest; s++ {
		if c.SeverityCounts[s] > 0 {
			return Severity(s), true
		}
	}
	if c.SeverityCounts[0] > 0 {
		return Severity(0), true
	}
	return 0, false
}

// resolved is one raw declaration after the catalogue and the version grammar
// have both had their say.
type resolved struct {
	site   Site
	raw    RawSite
	spec   Spec
	ok     bool
	reason UndecidedReason
}

// groupOf is the comparison group a resolved declaration belongs to.
//
// This is where the "only compare within compatible kinds" rule lives. A
// toolchain pin is compared only with a pin of the same tool; anything whose
// kind this app does not recognise is compared only with itself; everything
// else is compared inside its ecosystem, where the concrete-versus-declared
// relation is defined.
func groupOf(site Site, tool string) string {
	switch site.Class() {
	case ClassTool:
		name := tool
		if name == "" {
			name = site.Code
		}
		return string(site.Ecosystem) + "/" + name
	case ClassUnknown:
		return "unclassified/" + site.Code
	default:
		return string(site.Ecosystem)
	}
}

// classOrder ranks classes as anchor candidates. A concrete version is always
// preferred to a declared range: a range is a promise, and the census reads
// better when every promise is stated against something that actually runs.
// The catalogue's anchor ranks order the candidates inside a class; this
// orders the classes, so a re-ranked catalogue cannot accidentally make a
// range the anchor while a concrete version is sitting there.
func classOrder(c Class) int {
	switch c {
	case ClassConcrete, ClassTool:
		return 0
	case ClassFloor:
		return 1
	default:
		return 2
	}
}

// Evaluate takes the census.
func Evaluate(files []InputFile, rootLabel string, catalogue Catalogue, settings CensusSettings) Census {
	census := Census{
		RootLabel:       rootLabel,
		FilesOffered:    len(files),
		SitesConsidered: catalogue.ActiveCount(),
	}

	maxFileBytes := settings.MaxFileBytes
	if maxFileBytes <= 0 {
		maxFileBytes = DefaultMaxFileBytes
	}
	maxFiles := settings.MaxFiles
	if maxFiles <= 0 {
		maxFiles = DefaultMaxFiles
	}
	maxRows := settings.MaxRows
	if maxRows <= 0 {
		maxRows = DefaultMaxRows
	}
	excerpt := settings.ExcerptChars
	if excerpt <= 0 {
		excerpt = DefaultExcerptChars
	}

	var raws []RawSite
	for _, f := range SortFiles(files) {
		if !IsCandidate(f.Path) {
			continue
		}
		if census.FilesRead >= maxFiles {
			census.FilesBeyondLimit++
			continue
		}
		if len(f.Content) > maxFileBytes {
			census.FilesTooLarge = append(census.FilesTooLarge, NormalisePath(f.Path))
			continue
		}
		census.FilesRead++
		found := Detect(f)
		raws = append(raws, found.Sites...)
		if found.PartlyRead {
			census.FilesPartlyRead = append(census.FilesPartlyRead, NormalisePath(f.Path))
		}
	}
	census.SitesFound = len(raws)

	// The catalogue has the last word. A declaration whose code is not in it,
	// or whose entry has been retired, produces nothing -- which is what makes
	// the seeded rows load-bearing rather than documentation.
	var found []resolved
	for _, raw := range raws {
		site, ok := catalogue.Lookup(raw.Code)
		if !ok {
			census.SitesWithoutCatalogueEntry++
			continue
		}
		found = append(found, resolve(site, raw))
	}

	groups := collapse(found, excerpt)
	anchors := chooseAnchors(groups)
	assignRelations(groups, anchors)

	rows := orderRows(groups)
	if len(rows) > maxRows {
		rows = rows[:maxRows]
		census.Truncated = true
		census.TruncatedAt = maxRows
	}
	for i := range rows {
		rows[i].RowNo = i + 1
		if s := rows[i].Severity; s >= 0 && int(s) < len(census.SeverityCounts) {
			census.SeverityCounts[s]++
		} else {
			census.SeverityCounts[0]++
		}
	}
	census.Rows = rows
	census.Anchors = anchorNotes(anchors)
	census.Coverage = coverageLines(groups)
	census.UndecidedReasons = reasonCounts(rows)
	return census
}

// resolve reads one declaration's value. A forced reason short-circuits the
// grammar; everything else goes through it, and a value the grammar cannot
// read comes back with the reason it could not, never with a guess.
//
// The kind changes how a bare version is read, and it has to. `go 1.25.0` in a
// go.mod is a language MINIMUM: it says the source needs 1.25.0 or newer, not
// that it needs exactly 1.25.0. Reading it as an exact version makes a
// repository whose CI runs 1.25.1 look like a contradiction, which is the false
// positive this app exists not to produce. Every other kind reads a bare
// version as the block its own ecosystem's grammar gives it -- npm's
// `"node": "22"` really does mean 22.x and nothing else.
func resolve(site Site, raw RawSite) resolved {
	if raw.ForcedReason != "" {
		return resolved{site: site, raw: raw, ok: false, reason: raw.ForcedReason}
	}
	text := raw.Value
	if raw.Tool != "" {
		text = strings.TrimPrefix(text, raw.Tool+"@")
	}
	spec, err := ParseSpec(text, raw.Grammar)
	if err == nil && site.Kind == KindLanguageMinimum && !hasComparisonOperator(text) {
		if lo, ok := spec.Lowest(); ok {
			spec = Spec{Ranges: []Range{{Lo: lo, Hi: unbounded}}}
		}
	}
	if err != nil {
		reason := ReasonUnreadable
		var parseErr ParseError
		if ok := asParseError(err, &parseErr); ok {
			reason = parseErr.Reason
		}
		return resolved{site: site, raw: raw, ok: false, reason: reason}
	}
	return resolved{site: site, raw: raw, spec: spec, ok: true}
}

// hasComparisonOperator reports whether a declaration already says which way
// it is open. A value that does is left exactly as written.
func hasComparisonOperator(text string) bool {
	return strings.ContainsAny(text, "<>=~^!*x|,[")
}

// asParseError is errors.As for the one error type this package defines. It is
// written out rather than imported because backend/domain's error handling is
// small enough to read in one place.
func asParseError(err error, target *ParseError) bool {
	pe, ok := err.(ParseError)
	if !ok {
		return false
	}
	*target = pe
	return true
}

// group is one collapsed assertion: identical declarations, however many files
// make them.
type group struct {
	key      string
	site     Site
	tool     string
	rawValue string
	spec     Spec
	decided  bool
	reason   UndecidedReason
	group    string
	occ      []Occurrence
	files    map[string]bool
	relation Relation
	note     string
}

// collapse folds identical assertions into one entry each, in file order.
//
// The key is the catalogue code, the pinned tool and the value exactly as
// written. Two files that say `1.25.0` and `1.25` are two rows, because they
// are two different pieces of text somebody has to maintain, even though they
// resolve to different sets; two files that say the same thing are one row.
func collapse(found []resolved, excerpt int) []*group {
	byKey := map[string]*group{}
	var order []*group
	for _, r := range found {
		value := strings.TrimSpace(r.raw.Value)
		key := r.site.Code + "\x00" + r.raw.Tool + "\x00" + value
		g, seen := byKey[key]
		if !seen {
			g = &group{
				key:      key,
				site:     r.site,
				tool:     r.raw.Tool,
				rawValue: excerptOf(value, excerpt),
				spec:     r.spec,
				decided:  r.ok,
				reason:   r.reason,
				group:    groupOf(r.site, r.raw.Tool),
				files:    map[string]bool{},
			}
			byKey[key] = g
			order = append(order, g)
		}
		g.occ = append(g.occ, Occurrence{
			Path:    NormalisePath(r.raw.Path),
			Line:    r.raw.Line,
			Locator: r.raw.Locator,
		})
		g.files[NormalisePath(r.raw.Path)] = true
	}
	for _, g := range order {
		sort.SliceStable(g.occ, func(i, j int) bool {
			if g.occ[i].Path != g.occ[j].Path {
				return g.occ[i].Path < g.occ[j].Path
			}
			return g.occ[i].Line < g.occ[j].Line
		})
	}
	return order
}

// chooseAnchors picks one anchor per comparison group.
//
// Only a resolved declaration can be an anchor: a group whose every site is a
// CI expression has nothing to state its rows against, and the report says so
// rather than picking one arbitrarily.
func chooseAnchors(groups []*group) map[string]*group {
	anchors := map[string]*group{}
	for _, g := range groups {
		if !g.decided {
			continue
		}
		best, seen := anchors[g.group]
		if !seen || betterAnchor(g, best) {
			anchors[g.group] = g
		}
	}
	return anchors
}

func betterAnchor(a, b *group) bool {
	if ao, bo := classOrder(a.site.Class()), classOrder(b.site.Class()); ao != bo {
		return ao < bo
	}
	if a.site.AnchorRank != b.site.AnchorRank {
		return a.site.AnchorRank < b.site.AnchorRank
	}
	if a.site.Code != b.site.Code {
		return a.site.Code < b.site.Code
	}
	if len(a.occ) > 0 && len(b.occ) > 0 {
		if a.occ[0].Path != b.occ[0].Path {
			return a.occ[0].Path < b.occ[0].Path
		}
		return a.occ[0].Line < b.occ[0].Line
	}
	return a.rawValue < b.rawValue
}

// assignRelations states every row against its group's anchor.
func assignRelations(groups []*group, anchors map[string]*group) {
	for _, g := range groups {
		anchor, hasAnchor := anchors[g.group]
		switch {
		case !g.decided:
			g.relation = RelUndecided
			g.note = "the value reads " + quoteShort(g.rawValue) + ", and that is " + g.reason.Label()
		case !hasAnchor:
			g.relation = RelUnanchored
			g.note = "this group has no resolved declaration to state it against"
		case g == anchor:
			g.relation = RelAnchor
			g.note = "every other row in " + g.group + " is stated against this one"
		default:
			g.relation, g.note = relate(anchor, g)
		}
	}
}

// relate compares one resolved declaration with its anchor.
//
// The comparison is a property of the two CLASSES, and this is the whole of the
// "only compare within compatible kinds" rule:
//
//   - two concrete versions that differ are DRIFT, never a contradiction. A
//     build matrix runs several on purpose, a developer's machine and a
//     container need not be identical, and calling either of those a conflict
//     would empty the level of meaning.
//   - two pins of one tool that differ are DRIFT for the same reason: corepack
//     resolves the pin nearest the directory a command runs in, so both can be
//     in force at once, however far apart the versions are.
//   - a concrete version and a declared range CAN contradict: a repository that
//     runs Node 20 while telling its consumers it needs 22 or newer is telling
//     one of them something false. That is the rare level, and this is the case
//     it is reserved for.
//   - two declared ranges with nothing in common contradict each other for the
//     same reason.
func relate(anchor, g *group) (Relation, string) {
	inter := anchor.spec.Intersect(g.spec)
	anchorText := anchor.spec.String()
	ownText := g.spec.String()
	anchorClass, ownClass := anchor.site.Class(), g.site.Class()

	if anchor.spec.Equal(g.spec) {
		return RelAgrees, "the same versions as the anchor: " + ownText
	}

	sameClass := anchorClass == ownClass
	if sameClass && (anchorClass == ClassConcrete || anchorClass == ClassTool) {
		return RelDiffers, fmt.Sprintf(
			"this site declares %s and the anchor declares %s; both can hold at once, "+
				"so this is a difference and not a conflict", ownText, anchorText)
	}

	if inter.IsEmpty() {
		return RelExcludes, fmt.Sprintf(
			"this site allows %s and the anchor declares %s; the two sets share no version",
			ownText, anchorText)
	}

	if anchorClass == ClassConcrete && ownClass == ClassFloor {
		if anchor.spec.Subtract(g.spec).IsEmpty() {
			return RelAdmits, fmt.Sprintf(
				"this range is %s, and the anchor's %s is inside it", ownText, anchorText)
		}
		return RelDiffers, fmt.Sprintf(
			"this range is %s and the anchor declares %s; they overlap without one covering the other",
			ownText, anchorText)
	}
	if anchorClass == ClassFloor && ownClass == ClassConcrete {
		if g.spec.Subtract(anchor.spec).IsEmpty() {
			return RelAdmits, fmt.Sprintf(
				"this is %s, and the anchor's range %s admits it", ownText, anchorText)
		}
		return RelDiffers, fmt.Sprintf(
			"this is %s and the anchor's range is %s; part of it falls outside",
			ownText, anchorText)
	}
	return RelDiffers, fmt.Sprintf(
		"this site declares %s and the anchor declares %s", ownText, anchorText)
}

func quoteShort(s string) string {
	if s == "" {
		return "(nothing)"
	}
	return "\"" + s + "\""
}

// ecosystemOrder puts the ecosystems in report order and everything else after
// them.
func ecosystemOrder(e Ecosystem) int {
	for i, k := range AllEcosystems {
		if e == k {
			return i
		}
	}
	return len(AllEcosystems)
}

// orderRows turns the collapsed groups into the report.
//
// The order is total, so two censuses over the same bytes produce the same
// table in the same order -- which is what lets a saved census be compared
// against a fresh run in a test.
func orderRows(groups []*group) []Row {
	sorted := make([]*group, len(groups))
	copy(sorted, groups)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if ao, bo := ecosystemOrder(a.site.Ecosystem), ecosystemOrder(b.site.Ecosystem); ao != bo {
			return ao < bo
		}
		if a.group != b.group {
			return a.group < b.group
		}
		if ai, bi := a.relation == RelAnchor, b.relation == RelAnchor; ai != bi {
			return ai
		}
		if as, bs := a.relation.Severity(), b.relation.Severity(); as != bs {
			return as < bs
		}
		if a.site.Code != b.site.Code {
			return a.site.Code < b.site.Code
		}
		if len(a.occ) > 0 && len(b.occ) > 0 && a.occ[0].Path != b.occ[0].Path {
			return a.occ[0].Path < b.occ[0].Path
		}
		return a.rawValue < b.rawValue
	})

	out := make([]Row, 0, len(sorted))
	for _, g := range sorted {
		row := Row{
			SiteCode:    g.site.Code,
			Ecosystem:   g.site.Ecosystem,
			Kind:        g.site.Kind,
			Tool:        g.tool,
			Group:       g.group,
			RawValue:    g.rawValue,
			Severity:    g.relation.Severity(),
			Relation:    g.relation,
			Occurrences: g.occ,
			FileCount:   len(g.files),
			SiteTitle:   g.site.Title,
			LeavesOpen:  g.site.LeavesOpen,
			Note:        g.note,
		}
		if g.decided {
			row.Normalised = g.spec.String()
		} else {
			row.UndecidedReason = g.reason
		}
		out = append(out, row)
	}
	return out
}

func anchorNotes(anchors map[string]*group) []AnchorNote {
	out := make([]AnchorNote, 0, len(anchors))
	for key, g := range anchors {
		note := AnchorNote{
			Group:      key,
			Ecosystem:  g.site.Ecosystem,
			SiteCode:   g.site.Code,
			Normalised: g.spec.String(),
			Kind:       g.site.Kind,
		}
		if len(g.occ) > 0 {
			note.At = g.occ[0]
		}
		out = append(out, note)
	}
	sort.Slice(out, func(i, j int) bool {
		if ao, bo := ecosystemOrder(out[i].Ecosystem), ecosystemOrder(out[j].Ecosystem); ao != bo {
			return ao < bo
		}
		return out[i].Group < out[j].Group
	})
	return out
}

// coverageLines builds the one line per ecosystem.
//
// It is capped at one line each on purpose, and a test asserts it. Two-sided
// coverage between a declared set and an observed corpus is a whole report in
// its own right; the moment this grows past a sentence it is a different tool,
// and this one stops being a census.
func coverageLines(groups []*group) []Coverage {
	// Every count here is over occurrences, never over groups. A group is one
	// distinct VALUE, however many files wrote it; the line speaks of sites,
	// and a site is a place. sitesIn is the one place that conversion happens.
	type acc struct {
		buildFacts   []*group
		unresolvedBF int
		floors       []*group
	}
	byEcosystem := map[Ecosystem]*acc{}
	for _, g := range groups {
		if !g.site.Ecosystem.Known() {
			continue
		}
		a, seen := byEcosystem[g.site.Ecosystem]
		if !seen {
			a = &acc{}
			byEcosystem[g.site.Ecosystem] = a
		}
		if !g.decided {
			if g.site.Kind == KindBuildFact {
				a.unresolvedBF += sitesIn(g)
			}
			continue
		}
		switch {
		case g.site.Kind == KindBuildFact:
			a.buildFacts = append(a.buildFacts, g)
		case g.site.Class() == ClassFloor:
			a.floors = append(a.floors, g)
		}
	}

	out := make([]Coverage, 0, len(byEcosystem))
	for _, e := range AllEcosystems {
		a, present := byEcosystem[e]
		if !present {
			continue
		}
		resolvedSites := 0
		for _, b := range a.buildFacts {
			resolvedSites += sitesIn(b)
		}
		floorSites := 0
		for _, f := range a.floors {
			floorSites += sitesIn(f)
		}
		c := Coverage{
			Ecosystem:      e,
			BuildFactSites: resolvedSites + a.unresolvedBF,
			Resolved:       resolvedSites,
			FloorCount:     floorSites,
		}
		if len(a.floors) > 0 {
			combined := AnySpec()
			for _, f := range a.floors {
				combined = combined.Intersect(f.spec)
			}
			c.FloorText = combined.String()
			for _, b := range a.buildFacts {
				if b.spec.Subtract(combined).IsEmpty() {
					c.Inside += sitesIn(b)
				}
			}
		}
		c.Text = coverageText(c)
		out = append(out, c)
	}
	return out
}

// sitesIn is how many places wrote one collapsed value. A group always has at
// least one occurrence, and a group with none would be a group nothing
// produced, so the floor of 1 is a guard and not a guess.
func sitesIn(g *group) int {
	if len(g.occ) == 0 {
		return 1
	}
	return len(g.occ)
}

// coverageText writes the line. Every figure in it names what it is out of:
// "2 of 3 build-fact sites" is a fraction a reader can check, and a bare "2"
// is not.
//
// Every sentence is about the files this census read, and says so. The
// difference matters most in the first case: "nothing declares a supported
// range" is a claim about the repository, and this app cannot make it -- a
// file over the size setting, or one whose JSON stops parsing, may declare one
// on a line nothing here ever saw. "Nothing this census read" is a claim about
// this census, which is the only thing it knows. The skipped and partly-read
// files are named underneath, so a reader can see which.
func coverageText(c Coverage) string {
	name := c.Ecosystem.Label()
	switch {
	case c.FloorCount == 0 && c.BuildFactSites == 0:
		return fmt.Sprintf("%s: nothing this census read declares a supported range, and nothing it read executes a version, so there is no coverage to state.", name)
	case c.FloorCount == 0:
		return fmt.Sprintf("%s: %d of %d build-fact site(s) resolved, and nothing this census read declares a range to measure them against.",
			name, c.Resolved, c.BuildFactSites)
	case c.BuildFactSites == 0:
		return fmt.Sprintf("%s: declared range %s, and no build-fact site in anything this census read, so nothing here is known to execute any of it.", name, c.FloorText)
	case c.Resolved == 0:
		return fmt.Sprintf("%s: declared range %s; 0 of %d build-fact sites could be resolved, so none of them is known to execute any of it.",
			name, c.FloorText, c.BuildFactSites)
	case c.Resolved < c.BuildFactSites:
		return fmt.Sprintf("%s: declared range %s; %d of %d resolved build-fact sites fall entirely inside it, and %d further build-fact site(s) could not be resolved at all.",
			name, c.FloorText, c.Inside, c.Resolved, c.BuildFactSites-c.Resolved)
	default:
		return fmt.Sprintf("%s: declared range %s; %d of %d build-fact sites fall entirely inside it.",
			name, c.FloorText, c.Inside, c.BuildFactSites)
	}
}

func reasonCounts(rows []Row) []ReasonCount {
	counts := map[UndecidedReason]int{}
	for _, r := range rows {
		if r.Relation == RelUndecided {
			counts[r.UndecidedReason]++
		}
	}
	out := make([]ReasonCount, 0, len(counts))
	for _, reason := range AllUndecidedReasons {
		if n := counts[reason]; n > 0 {
			out = append(out, ReasonCount{Reason: reason, Count: n})
		}
	}
	// A reason this app does not list is still reported, so a new one added to
	// a detector cannot go missing from the summary.
	for reason, n := range counts {
		known := false
		for _, k := range AllUndecidedReasons {
			if k == reason {
				known = true
				break
			}
		}
		if !known {
			out = append(out, ReasonCount{Reason: reason, Count: n})
		}
	}
	return out
}

// excerptOf truncates a declaration for display, counting characters rather
// than bytes so a multi-byte character is never cut in half.
func excerptOf(text string, limit int) string {
	if limit <= 0 {
		limit = DefaultExcerptChars
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit]) + "…"
}
