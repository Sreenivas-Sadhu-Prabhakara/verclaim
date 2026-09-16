package domain

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Source records where a row's current values came from. It is the whole of the
// reference-seed merge rule: the seed updates rows that are still 'seed' and
// never touches rows that are 'user', and any write through the app flips a row
// to 'user' permanently.
type Source string

const (
	// SourceSeed marks a row whose values are still the shipped ones. The
	// reference seed may update it.
	SourceSeed Source = "seed"
	// SourceUser marks a row somebody has written to. The reference seed must
	// never touch it again.
	SourceUser Source = "user"
)

// Valid reports whether s is one of the two permitted values.
func (s Source) Valid() bool { return s == SourceSeed || s == SourceUser }

// IsDefault reports whether the row still carries the shipped values. Every
// screen that shows a catalogue entry has to show this, so a reader can tell a
// rank or a kind they set from one that arrived in the box.
func (s Source) IsDefault() bool { return s == SourceSeed }

// Ecosystem is the runtime a declaration is about. Three ship, and they ship
// together in one binary on purpose: a repository that declares Node in six
// places and Python in four is the case a single-runtime tool cannot read at
// all.
type Ecosystem string

const (
	// EcosystemNode is Node.js.
	EcosystemNode Ecosystem = "node"
	// EcosystemPython is CPython.
	EcosystemPython Ecosystem = "python"
	// EcosystemGo is the Go toolchain and language version.
	EcosystemGo Ecosystem = "go"
)

// AllEcosystems is every ecosystem this app understands, in report order.
var AllEcosystems = []Ecosystem{EcosystemNode, EcosystemPython, EcosystemGo}

// Known reports whether e is one of the three.
func (e Ecosystem) Known() bool {
	for _, k := range AllEcosystems {
		if e == k {
			return true
		}
	}
	return false
}

// Label is the ecosystem's name as a reader writes it.
func (e Ecosystem) Label() string {
	switch e {
	case EcosystemNode:
		return "Node.js"
	case EcosystemPython:
		return "Python"
	case EcosystemGo:
		return "Go"
	default:
		return string(e)
	}
}

// Kind is what a declaration asserts. It is the reason this app can be run
// across a whole repository without inventing contradictions: an
// `engines.node` range and a Dockerfile tag are not two answers to the same
// question, and comparing them as though they were is how a checker reports a
// conflict that is not there.
//
// Five kinds, and the comparison rule is a property of the kind's class, never
// of the kind itself.
type Kind string

const (
	// KindDevPin is a concrete version a developer's own machine is told to
	// use: .nvmrc, .python-version, .tool-versions, a mise entry.
	KindDevPin Kind = "dev-pin"
	// KindConsumerClaim is a range promised to whoever installs or imports
	// this: package.json engines.node, pyproject requires-python.
	KindConsumerClaim Kind = "consumer-claim"
	// KindBuildFact is a concrete version something actually executes: a CI
	// job's setup step, a container image tag.
	KindBuildFact Kind = "build-fact"
	// KindLanguageMinimum is the oldest language version the source is
	// declared to compile against: go.mod's `go` line.
	KindLanguageMinimum Kind = "language-minimum"
	// KindToolchainPin is a named tool pinned to a version: packageManager,
	// go.mod's `toolchain` line. It is comparable only to another pin of the
	// same tool.
	KindToolchainPin Kind = "toolchain-pin"
)

// AllKinds is every kind, in the order the catalogue screen lists them.
var AllKinds = []Kind{KindDevPin, KindBuildFact, KindConsumerClaim, KindLanguageMinimum, KindToolchainPin}

// Known reports whether k is one of the five.
func (k Kind) Known() bool {
	for _, c := range AllKinds {
		if k == c {
			return true
		}
	}
	return false
}

// Label is the kind in words.
func (k Kind) Label() string {
	switch k {
	case KindDevPin:
		return "dev pin"
	case KindConsumerClaim:
		return "consumer claim"
	case KindBuildFact:
		return "build fact"
	case KindLanguageMinimum:
		return "language minimum"
	case KindToolchainPin:
		return "toolchain pin"
	default:
		return "kind this app does not know"
	}
}

// Class is the comparison class a kind belongs to. Two assertions are compared
// only through a relation their two classes define; there is no relation
// between a concrete version and a pinned tool, so none is invented.
type Class string

const (
	// ClassConcrete is a single version something is expected to run on.
	ClassConcrete Class = "concrete"
	// ClassFloor is a declared range of versions something is expected to
	// work across.
	ClassFloor Class = "floor"
	// ClassTool is a pin on a named tool, comparable only to a pin on the
	// same tool.
	ClassTool Class = "tool"
	// ClassUnknown is what an unrecognised kind gets. It is reported as such
	// and compared with nothing.
	ClassUnknown Class = "unknown"
)

// Class is the comparison class of this kind.
func (k Kind) Class() Class {
	switch k {
	case KindDevPin, KindBuildFact:
		return ClassConcrete
	case KindConsumerClaim, KindLanguageMinimum:
		return ClassFloor
	case KindToolchainPin:
		return ClassTool
	default:
		return ClassUnknown
	}
}

// Severity is how much a census row costs the reader. Four levels, and the
// ordering is deliberate: the level that fires most rarely is level 1.
//
// The headline of this app is the census itself -- every place in a repository
// that declares a runtime version, in one table. A hard contradiction is one
// level inside that table, not the reason the table exists. On five large open
// repositories a prototype of this app found no pair of assertions that were
// mutually unsatisfiable at all; what it found was drift, and sites whose value
// cannot be resolved without running the build.
type Severity int

const (
	// SevContradiction is two comparable assertions that cannot both hold.
	SevContradiction Severity = 1
	// SevDrift is two comparable assertions that disagree and can both hold.
	SevDrift Severity = 2
	// SevUndecided is a site whose declared value cannot be resolved from the
	// files alone. It is never guessed.
	SevUndecided Severity = 3
	// SevAgreed is a site that agrees with its group's anchor.
	SevAgreed Severity = 4
)

// SeverityLowest and SeverityHighest bound the scale. The database column is
// not constrained to this range: the range is a semantic rule, and a semantic
// rule belongs where it can be answered with a message naming the field.
const (
	SeverityLowest  = 1
	SeverityHighest = 4
)

// Known reports whether s is one of the four levels.
func (s Severity) Known() bool { return s >= SeverityLowest && s <= SeverityHighest }

// Label is the severity in words.
func (s Severity) Label() string {
	switch s {
	case SevContradiction:
		return "cannot both hold"
	case SevDrift:
		return "disagrees with the anchor"
	case SevUndecided:
		return "not resolvable from the files"
	case SevAgreed:
		return "agrees with the anchor"
	default:
		return "outside the four-level scale"
	}
}

// Short is the one-word form used in the command line's left column.
func (s Severity) Short() string {
	switch s {
	case SevContradiction:
		return "conflict"
	case SevDrift:
		return "drift"
	case SevUndecided:
		return "undecided"
	case SevAgreed:
		return "agreed"
	default:
		return "other"
	}
}

// Relation is how one census row stands to its group's anchor. It is printed
// on every row, because "20.11.1" on its own says nothing: the census is a
// table of statements relative to one declaration per group.
type Relation string

const (
	// RelAnchor marks the row the rest of its group is stated against.
	RelAnchor Relation = "anchor"
	// RelAgrees marks a row whose version set is identical to the anchor's.
	RelAgrees Relation = "agrees"
	// RelAdmits marks a declared range that the anchor's version falls inside.
	RelAdmits Relation = "admits"
	// RelDiffers marks a row comparable with the anchor whose version set
	// overlaps it without matching it.
	RelDiffers Relation = "differs"
	// RelExcludes marks a row whose version set and the anchor's have nothing
	// in common. This is the contradiction.
	RelExcludes Relation = "excludes"
	// RelUndecided marks a row whose own value could not be resolved.
	RelUndecided Relation = "undecided"
	// RelUnanchored marks a row in a group that has no resolvable anchor, so
	// there is nothing to state it against.
	RelUnanchored Relation = "unanchored"
)

// Severity is the level this relation lands at.
func (r Relation) Severity() Severity {
	switch r {
	case RelAnchor, RelAgrees, RelAdmits:
		return SevAgreed
	case RelDiffers:
		return SevDrift
	case RelExcludes:
		return SevContradiction
	default:
		return SevUndecided
	}
}

// Label is the relation in words, as the report prints it.
func (r Relation) Label() string {
	switch r {
	case RelAnchor:
		return "the anchor for this group"
	case RelAgrees:
		return "the same versions as the anchor"
	case RelAdmits:
		return "a range the anchor falls inside"
	case RelDiffers:
		return "overlaps the anchor without matching it"
	case RelExcludes:
		return "shares no version with the anchor"
	case RelUndecided:
		return "no version could be read from this site"
	case RelUnanchored:
		return "nothing in this group could be resolved to compare it with"
	default:
		return string(r)
	}
}

// UndecidedReason names why a site's value could not be resolved. Printing the
// reason is the point: a repository whose every CI version is a workflow
// expression cannot be checked at all, and a report that quietly counted those
// sites as zero would be telling the reader something false about their build.
type UndecidedReason string

const (
	// ReasonExpression is a CI expression, e.g. ${{ matrix.node }}.
	ReasonExpression UndecidedReason = "ci-expression"
	// ReasonFloatingTag is a name that moves: lts/*, latest, stable, current.
	ReasonFloatingTag UndecidedReason = "floating-tag"
	// ReasonUntagged is a container image named with no tag at all.
	ReasonUntagged UndecidedReason = "untagged-image"
	// ReasonDigest is an image pinned by content digest, which names bytes and
	// not a version.
	ReasonDigest UndecidedReason = "digest-pinned"
	// ReasonVariable is a shell or build variable, e.g. ${NODE_VERSION}.
	ReasonVariable UndecidedReason = "variable"
	// ReasonIndirect is a declaration that points at another file rather than
	// carrying a version, e.g. node-version-file.
	ReasonIndirect UndecidedReason = "points-elsewhere"
	// ReasonUnreadable is a value this app's version grammar does not cover.
	ReasonUnreadable UndecidedReason = "unreadable"
)

// AllUndecidedReasons is every reason, in report order.
var AllUndecidedReasons = []UndecidedReason{
	ReasonExpression, ReasonFloatingTag, ReasonUntagged, ReasonDigest,
	ReasonVariable, ReasonIndirect, ReasonUnreadable,
}

// Label is the reason in words.
func (u UndecidedReason) Label() string {
	switch u {
	case ReasonExpression:
		return "a CI expression, resolved only when the workflow runs"
	case ReasonFloatingTag:
		return "a name that moves, so it is not a version"
	case ReasonUntagged:
		return "an image with no tag, so the version is whatever the registry serves"
	case ReasonDigest:
		return "pinned by digest, which names bytes and not a version"
	case ReasonVariable:
		return "a variable, resolved somewhere this app cannot see"
	case ReasonIndirect:
		return "points at another file instead of carrying a version"
	case ReasonUnreadable:
		return "a form this app's version grammar does not cover"
	default:
		return string(u)
	}
}

// Site is one row of the catalogue: one place a repository can declare a
// runtime version, what kind of assertion that place makes, how authoritative
// it is, and what a row drawn from it does not settle.
//
// The catalogue is the product. A detector in this package can read a dozen
// file shapes, but it reports nothing unless the catalogue carries an active
// entry with that code -- so retiring an entry in the interface stops those
// rows appearing, on the next census, with no code change. Changing an entry's
// kind changes what it is compared against; changing its rank changes which
// declaration the rest of its ecosystem is stated relative to.
type Site struct {
	ID int64
	// Code is the stable identifier a row reports and a script greps for. It
	// never changes meaning between versions.
	Code string
	// Ecosystem is the runtime this site declares a version of.
	Ecosystem Ecosystem
	// Kind is what the declaration asserts.
	Kind Kind
	// Title is the place, in plain words: "the .nvmrc file".
	Title string
	// Locator is where inside the file the value sits: "engines.node", "the
	// first line". It is shown beside the finding.
	Locator string
	// LeavesOpen is what a row from this site does NOT settle. Every row
	// carries it, because a version read out of one file is a fact about that
	// file and about nothing else.
	LeavesOpen string
	// AnchorRank orders candidates for a group's anchor: lower is more
	// authoritative. It is editable, which is the point -- a team whose real
	// authority is the Dockerfile re-ranks it and every row restates itself.
	AnchorRank int
	// Active is false for a retired entry. A retired entry produces no rows.
	Active    bool
	Source    Source
	UpdatedAt time.Time
}

// Class is the comparison class of this site's kind.
func (s Site) Class() Class { return s.Kind.Class() }

// SiteUpdate is an edit to one catalogue entry. Every editable field is
// replaced, so the caller sends the whole row back and there is no partial
// update to reason about. Code is not here: a site's code is its identity.
type SiteUpdate struct {
	Ecosystem  Ecosystem
	Kind       Kind
	Title      string
	Locator    string
	LeavesOpen string
	AnchorRank int
}

// Field length limits. They are the same numbers db/migrations spells as column
// CHECKs, so a rejection arrives as a 400 naming the field rather than as a
// driver error.
const (
	MaxSiteTitleChars      = 120
	MaxSiteLocatorChars    = 120
	MaxSiteLeavesOpenChars = 500
	MaxAnchorRank          = 999
)

// Validate checks a catalogue edit.
func (u SiteUpdate) Validate() FieldErrors {
	errs := FieldErrors{}
	if !u.Ecosystem.Known() {
		errs.Add("ecosystem", "the ecosystem must be node, python or go")
	}
	if !u.Kind.Known() {
		errs.Add("kind", "the kind must be dev-pin, consumer-claim, build-fact, language-minimum or toolchain-pin")
	}
	// Rune counts, not byte counts: the column constraints use SQL length(),
	// which counts characters.
	if n := utf8.RuneCountInString(strings.TrimSpace(u.Title)); n < 1 || n > MaxSiteTitleChars {
		errs.Add("title", "the title must be between 1 and 120 characters")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(u.Locator)); n < 1 || n > MaxSiteLocatorChars {
		errs.Add("locator", "the locator must be between 1 and 120 characters")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(u.LeavesOpen)); n < 1 || n > MaxSiteLeavesOpenChars {
		errs.Add("leavesOpen", "what the site does not settle must be between 1 and 500 characters")
	}
	if u.AnchorRank < 1 || u.AnchorRank > MaxAnchorRank {
		errs.Add("anchorRank", "the anchor rank must be between 1 and 999")
	}
	return errs
}

// Catalogue is the site corpus as the census uses it: sites by code.
type Catalogue struct {
	byCode map[string]Site
}

// NewCatalogue indexes the corpus.
func NewCatalogue(sites []Site) Catalogue {
	byCode := make(map[string]Site, len(sites))
	for _, s := range sites {
		byCode[s.Code] = s
	}
	return Catalogue{byCode: byCode}
}

// Lookup returns the site with this code and whether it is there and active.
func (c Catalogue) Lookup(code string) (Site, bool) {
	s, ok := c.byCode[code]
	if !ok || !s.Active {
		return Site{}, false
	}
	return s, true
}

// ActiveCount is how many sites the census would consider.
func (c Catalogue) ActiveCount() int {
	n := 0
	for _, s := range c.byCode {
		if s.Active {
			n++
		}
	}
	return n
}

// Len is how many entries the catalogue carries, retired ones included.
func (c Catalogue) Len() int { return len(c.byCode) }

// Codes lists every code in the catalogue, sorted, retired ones included.
func (c Catalogue) Codes() []string {
	out := make([]string, 0, len(c.byCode))
	for code := range c.byCode {
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

// Setting keys used by the census. A setting missing from the database is not
// an error: CensusSettingsFrom falls back to the figure named beside each key
// below, and the interface says the figure is a default.
const (
	// SettingMaxFileBytes caps the size of one file this app will read.
	SettingMaxFileBytes = "max_file_bytes"
	// SettingMaxFiles caps how many files one census reads.
	SettingMaxFiles = "max_files_per_census"
	// SettingMaxRows caps how many rows one census carries.
	SettingMaxRows = "max_rows_per_census"
	// SettingExcerptChars caps how much of a declaration is quoted back.
	SettingExcerptChars = "excerpt_chars"
)

// Fallback values for the four settings, used only when the row is missing.
// They are round numbers chosen so a census stays readable and so the app
// cannot be made to hold an unbounded amount of text; they are not
// measurements of anything, and the interface labels them as editable defaults
// with no source.
const (
	// DefaultMaxFileBytes is MaxBundleChars divided by the smallest number of
	// files a bundle is worth reading at all. It is deliberately smaller than
	// the bundle limit: a single file that filled the whole bundle would leave
	// no room for the census to be about a repository.
	DefaultMaxFileBytes = 400000
	DefaultMaxFiles     = 400
	DefaultMaxRows      = 500
	DefaultExcerptChars = 120
)

// Setting is one operational default. Like Site it is reference-seeded, so it
// carries provenance.
type Setting struct {
	ID        int64
	Key       string
	Label     string
	Unit      string
	ValueInt  int64
	Source    Source
	UpdatedAt time.Time
}

// CensusSettings is the four figures the census actually uses, resolved from
// the stored rows.
type CensusSettings struct {
	MaxFileBytes int
	MaxFiles     int
	MaxRows      int
	ExcerptChars int
}

// CensusSettingsFrom resolves stored rows into the values the census needs.
// Unknown keys are ignored and a missing or non-positive value falls back to
// the constant above, so a database that has not been seeded yet still
// produces a census rather than an error.
func CensusSettingsFrom(settings []Setting) CensusSettings {
	out := CensusSettings{
		MaxFileBytes: DefaultMaxFileBytes,
		MaxFiles:     DefaultMaxFiles,
		MaxRows:      DefaultMaxRows,
		ExcerptChars: DefaultExcerptChars,
	}
	for _, s := range settings {
		if s.ValueInt <= 0 {
			continue
		}
		switch s.Key {
		case SettingMaxFileBytes:
			out.MaxFileBytes = int(s.ValueInt)
		case SettingMaxFiles:
			out.MaxFiles = int(s.ValueInt)
		case SettingMaxRows:
			out.MaxRows = int(s.ValueInt)
		case SettingExcerptChars:
			out.ExcerptChars = int(s.ValueInt)
		}
	}
	return out
}

// ValidateSettingValue checks a setting edit. The upper bounds are the column
// CHECKs restated, so the rejection names the field.
func ValidateSettingValue(key string, value int64) FieldErrors {
	errs := FieldErrors{}
	if value <= 0 {
		errs.Add("valueInt", "the value must be greater than zero")
		return errs
	}
	switch key {
	case SettingMaxFileBytes:
		// The read limit can never usefully exceed the length of a bundle the
		// app will accept: a file larger than the whole bundle cannot arrive.
		if value > MaxBundleChars {
			errs.Add("valueInt", "this app does not read a file larger than the bundle it accepts")
		}
	case SettingMaxFiles:
		if value > 5000 {
			errs.Add("valueInt", "one census does not read more than 5000 files")
		}
	case SettingMaxRows:
		if value > 20000 {
			errs.Add("valueInt", "one census does not carry more than 20000 rows")
		}
	case SettingExcerptChars:
		if value > 2000 {
			errs.Add("valueInt", "an excerpt cannot be longer than 2000 characters")
		}
	}
	return errs
}
