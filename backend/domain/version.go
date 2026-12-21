package domain

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The version grammar.
//
// Every declaration this app reads -- `20.11.1`, `>=22`, `^20.1.0`, `~=3.11`,
// `1.25.x`, `18 || 20 || >=22`, `>=3.9,!=3.9.7,<4` -- is normalised into the
// same object: a set of half-open intervals over three-part versions. Once two
// declarations are sets, "do these agree", "does this one admit that one" and
// "can these both hold" are set questions with exact answers, and the answer
// can be printed back as intervals so a reader can check it.
//
// Three-part versions only. A pre-release suffix (`20.0.0-rc.1`) and build
// metadata (`+build.7`) are dropped with the version kept, because none of the
// runtime declarations this app reads uses them to mean anything the ordering
// depends on; a declaration that carries one is still resolved, on its release
// part. Nothing here implements the whole of semantic versioning's
// pre-release ordering, and the honest-limits block says so.

// Version is a three-part version. The parts are whole numbers, never floats:
// 1.10 is above 1.9, and any representation that has to be told that is the
// wrong representation.
type Version struct {
	Major int
	Minor int
	Patch int
}

// unbounded is the version every open-ended interval ends at. It is a real
// value rather than a flag so that every comparison below is an ordinary
// three-integer comparison with no special case to forget.
const unboundedMajor = 1 << 24

var unbounded = Version{Major: unboundedMajor}

// zeroVersion is the version every open-ended interval starts at.
var zeroVersion = Version{}

// Compare orders two versions: -1, 0 or 1.
func (v Version) Compare(o Version) int {
	switch {
	case v.Major != o.Major:
		return sign(v.Major - o.Major)
	case v.Minor != o.Minor:
		return sign(v.Minor - o.Minor)
	case v.Patch != o.Patch:
		return sign(v.Patch - o.Patch)
	}
	return 0
}

func sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

// Less reports whether v sorts below o.
func (v Version) Less(o Version) bool { return v.Compare(o) < 0 }

// String renders the version with all three parts.
func (v Version) String() string {
	if v.Major >= unboundedMajor {
		return "∞"
	}
	return strconv.Itoa(v.Major) + "." + strconv.Itoa(v.Minor) + "." + strconv.Itoa(v.Patch)
}

// Range is the half-open interval [Lo, Hi). Half-open, not closed, because
// every declaration this app reads is naturally half-open -- `20` means
// everything from 20.0.0 up to but not including 21.0.0 -- and mixing open and
// closed ends is how off-by-one errors get into a comparison nobody can see.
type Range struct {
	Lo Version
	Hi Version
}

// Empty reports whether the interval holds no version at all.
func (r Range) Empty() bool { return !r.Lo.Less(r.Hi) }

// Contains reports whether v falls inside the interval.
func (r Range) Contains(v Version) bool { return !v.Less(r.Lo) && v.Less(r.Hi) }

// String renders the interval the way the report prints it.
func (r Range) String() string {
	if r.Empty() {
		return "(nothing)"
	}
	if r.Lo == zeroVersion && r.Hi == unbounded {
		return "any version"
	}
	if r.Hi == unbounded {
		return ">= " + r.Lo.String()
	}
	return r.Lo.String() + " up to " + r.Hi.String()
}

// Spec is a set of versions: a sorted list of disjoint, non-touching
// intervals. Every constructor below normalises, so two Specs built from
// different text are equal exactly when they hold the same versions.
type Spec struct {
	Ranges []Range
}

// AnySpec is the set of every version. It is what a bare `*` declares.
func AnySpec() Spec { return Spec{Ranges: []Range{{Lo: zeroVersion, Hi: unbounded}}} }

// EmptySpec holds nothing.
func EmptySpec() Spec { return Spec{} }

// IsEmpty reports whether the set holds no version.
func (s Spec) IsEmpty() bool { return len(s.Ranges) == 0 }

// Equal reports whether two normalised sets hold exactly the same versions.
func (s Spec) Equal(o Spec) bool {
	if len(s.Ranges) != len(o.Ranges) {
		return false
	}
	for i := range s.Ranges {
		if s.Ranges[i] != o.Ranges[i] {
			return false
		}
	}
	return true
}

// Contains reports whether v is in the set.
func (s Spec) Contains(v Version) bool {
	for _, r := range s.Ranges {
		if r.Contains(v) {
			return true
		}
	}
	return false
}

// Lowest returns the lowest version in the set, and false when the set is
// empty. It is what "the version this declares" means for a concrete site.
func (s Spec) Lowest() (Version, bool) {
	if len(s.Ranges) == 0 {
		return Version{}, false
	}
	return s.Ranges[0].Lo, true
}

// Intersect is the set of versions both sets hold.
func (s Spec) Intersect(o Spec) Spec {
	out := []Range{}
	for _, a := range s.Ranges {
		for _, b := range o.Ranges {
			lo, hi := a.Lo, a.Hi
			if b.Lo.Less(lo) == false {
				lo = b.Lo
			}
			if b.Hi.Less(hi) {
				hi = b.Hi
			}
			r := Range{Lo: lo, Hi: hi}
			if !r.Empty() {
				out = append(out, r)
			}
		}
	}
	return normaliseRanges(out)
}

// Union is the set of versions either set holds.
func (s Spec) Union(o Spec) Spec {
	out := make([]Range, 0, len(s.Ranges)+len(o.Ranges))
	out = append(out, s.Ranges...)
	out = append(out, o.Ranges...)
	return normaliseRanges(out)
}

// Subtract is the set of versions s holds and o does not.
func (s Spec) Subtract(o Spec) Spec {
	current := s.Ranges
	for _, cut := range o.Ranges {
		next := []Range{}
		for _, r := range current {
			// Everything below the cut.
			if r.Lo.Less(cut.Lo) {
				hi := r.Hi
				if cut.Lo.Less(hi) {
					hi = cut.Lo
				}
				if left := (Range{Lo: r.Lo, Hi: hi}); !left.Empty() {
					next = append(next, left)
				}
			}
			// Everything above the cut.
			if cut.Hi.Less(r.Hi) {
				lo := r.Lo
				if lo.Less(cut.Hi) {
					lo = cut.Hi
				}
				if right := (Range{Lo: lo, Hi: r.Hi}); !right.Empty() {
					next = append(next, right)
				}
			}
		}
		current = next
	}
	return normaliseRanges(current)
}

// normaliseRanges sorts, drops empties, and merges intervals that overlap or
// touch. Merging touching intervals matters: [20,21) and [21,22) hold exactly
// the versions [20,22) holds, and two Specs that hold the same versions have
// to compare equal or "agrees with the anchor" would depend on how the text
// was written.
func normaliseRanges(in []Range) Spec {
	kept := make([]Range, 0, len(in))
	for _, r := range in {
		if !r.Empty() {
			kept = append(kept, r)
		}
	}
	sort.Slice(kept, func(i, j int) bool {
		if c := kept[i].Lo.Compare(kept[j].Lo); c != 0 {
			return c < 0
		}
		return kept[i].Hi.Less(kept[j].Hi)
	})
	out := make([]Range, 0, len(kept))
	for _, r := range kept {
		if n := len(out); n > 0 && !out[n-1].Hi.Less(r.Lo) {
			if out[n-1].Hi.Less(r.Hi) {
				out[n-1].Hi = r.Hi
			}
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return Spec{}
	}
	return Spec{Ranges: out}
}

// String renders the set the way every report prints a normalised value.
func (s Spec) String() string {
	if len(s.Ranges) == 0 {
		return "(nothing)"
	}
	parts := make([]string, 0, len(s.Ranges))
	for _, r := range s.Ranges {
		parts = append(parts, r.String())
	}
	return strings.Join(parts, ", or ")
}

// --- parsing ---------------------------------------------------------------

// ParseError says why a declaration could not be resolved, in the app's own
// vocabulary of reasons.
type ParseError struct {
	Reason UndecidedReason
	Text   string
}

func (e ParseError) Error() string {
	return fmt.Sprintf("%q: %s", e.Text, e.Reason.Label())
}

// floatingNames are tags and aliases that name a moving target rather than a
// version. Every one of them is reported as undecided with its own reason,
// never resolved to whatever it happens to point at today.
var floatingNames = map[string]bool{
	"latest": true, "lts": true, "current": true, "stable": true, "node": true,
	"lts/*": true, "lts/latest": true, "alpine": true, "slim": true,
	"bookworm": true, "bullseye": true, "buster": true, "trixie": true,
	"lts-alpine": true, "lts-slim": true, "latest-alpine": true,
	"main": true, "master": true, "edge": true, "nightly": true, "rc": true,
	"system": true, "default": true,
}

// Grammar is the version grammar one declaration is written in.
//
// It exists because `>3.9` does not mean the same thing in a package.json as it
// does in a pyproject.toml, and reading one with the other's rule is not a
// rounding difference: it is the difference between a contradiction and an
// agreement. npm rounds a partial version to the block it names, so
// `>18` excludes every 18.x; PEP 440 compares against the version as written
// padded with zeros, so `>3.9` excludes only 3.9.0 and admits 3.9.18. The
// detector that read the file knows which grammar the text is in, and carries
// it on the RawSite; nothing here infers it from the value.
type Grammar string

const (
	// GrammarBlock is the default and the one npm, Docker tags, .nvmrc,
	// .tool-versions and go.mod are read with: a version written to fewer than
	// three parts names the whole block it starts, and an operator applies to
	// that block.
	GrammarBlock Grammar = ""
	// GrammarPEP440 is Python's specifier grammar, used for requires-python in
	// pyproject.toml and python_requires in setup.cfg. A comparison is against
	// the written version padded with zeros, `==3.9` is exactly 3.9.0 and
	// `==3.9.*` is the block, and an operator PEP 440 does not define -- npm's
	// `^` and `~` -- is not read at all rather than read as npm's.
	GrammarPEP440 Grammar = "pep440"
)

// ParseSpec resolves one declared version value into a set of versions, or
// reports the reason it cannot be resolved.
//
// It never guesses. `lts/*` is not 22, `latest` is not whatever shipped this
// morning, and `${{ matrix.node }}` is not the first entry of a matrix this
// app cannot see: each of them comes back as an error carrying the reason, and
// the census prints it as its own class.
//
// The grammar says which rule book the text is written in. The zero value is
// GrammarBlock, so a caller that has no grammar to give gets npm's reading,
// which is what every site this app reads uses except Python's two.
func ParseSpec(raw string, grammar Grammar) (Spec, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return Spec{}, ParseError{Reason: ReasonUnreadable, Text: raw}
	}
	// Quotes are how YAML, JSON and TOML all carry a version, and they are not
	// part of it.
	text = strings.Trim(text, "\"'")
	text = strings.TrimSpace(text)
	if text == "" {
		return Spec{}, ParseError{Reason: ReasonUnreadable, Text: raw}
	}

	if strings.Contains(text, "${{") {
		return Spec{}, ParseError{Reason: ReasonExpression, Text: text}
	}
	if strings.Contains(text, "${") || strings.Contains(text, "$(") ||
		(strings.HasPrefix(text, "$") && len(text) > 1) {
		return Spec{}, ParseError{Reason: ReasonVariable, Text: text}
	}
	if strings.Contains(text, "sha256:") || strings.Contains(text, "@sha") {
		return Spec{}, ParseError{Reason: ReasonDigest, Text: text}
	}
	if floatingNames[strings.ToLower(text)] {
		return Spec{}, ParseError{Reason: ReasonFloatingTag, Text: text}
	}
	if text == "*" || text == "x" || text == "X" {
		return AnySpec(), nil
	}

	// A bracketed list is a set, not a conjunction: a CI matrix written
	// `[18, 20, 22]` declares three versions, and reading its commas the way
	// `>=3.9,<4`'s comma is read would intersect them into nothing.
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		items := splitOutsideQuotes(strings.TrimSpace(text[1 : len(text)-1]))
		if len(items) == 0 {
			return Spec{}, ParseError{Reason: ReasonUnreadable, Text: text}
		}
		var listUnion Spec
		for _, item := range items {
			part, err := ParseSpec(item, grammar)
			if err != nil {
				return Spec{}, err
			}
			listUnion = listUnion.Union(part)
		}
		return listUnion, nil
	}

	// `||` separates alternatives, in npm and in nothing else this app reads;
	// splitting on it first is harmless for the others.
	var union Spec
	for _, alt := range strings.Split(text, "||") {
		part, err := parseConjunction(alt, grammar)
		if err != nil {
			return Spec{}, err
		}
		union = union.Union(part)
	}
	if union.IsEmpty() {
		// Every term parsed and the result holds nothing. That is a real
		// answer -- `>=20 <19` is unsatisfiable -- and it is not the same as
		// "could not be read", so it is returned as an empty set rather than
		// as an error.
		return Spec{}, nil
	}
	return union, nil
}

// parseConjunction reads one alternative: a list of comparators that all have
// to hold, separated by commas or by spaces.
func parseConjunction(text string, grammar Grammar) (Spec, error) {
	fields := splitComparators(text)
	if len(fields) == 0 {
		return Spec{}, ParseError{Reason: ReasonUnreadable, Text: text}
	}
	acc := AnySpec()
	exclusions := EmptySpec()
	matched := 0
	for _, f := range fields {
		spec, exclude, err := parseComparator(f, grammar)
		if err != nil {
			return Spec{}, err
		}
		matched++
		if exclude {
			exclusions = exclusions.Union(spec)
			continue
		}
		acc = acc.Intersect(spec)
	}
	if matched == 0 {
		return Spec{}, ParseError{Reason: ReasonUnreadable, Text: text}
	}
	return acc.Subtract(exclusions), nil
}

// splitComparators cuts a conjunction into comparators. A comma always
// separates; a space separates only when it is not sitting between an operator
// and the version it applies to, which is how `>= 3.9` is written in setup.cfg
// and how `>=18 <21` is written in package.json.
func splitComparators(text string) []string {
	text = strings.ReplaceAll(text, ",", " ")
	raw := strings.Fields(text)
	out := make([]string, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		tok := raw[i]
		if isOperatorOnly(tok) && i+1 < len(raw) {
			out = append(out, tok+raw[i+1])
			i++
			continue
		}
		out = append(out, tok)
	}
	return out
}

func isOperatorOnly(tok string) bool {
	switch tok {
	case ">=", "<=", ">", "<", "=", "==", "!=", "~=", "^", "~", "===":
		return true
	}
	return false
}

// parseComparator reads one comparator and returns the set it declares, and
// whether that set is an exclusion (`!=`) rather than a constraint.
func parseComparator(tok string, grammar Grammar) (Spec, bool, error) {
	op, rest := splitOperator(tok)
	rest = strings.TrimSpace(rest)
	rest = strings.TrimPrefix(rest, "v")
	rest = strings.TrimPrefix(rest, "V")
	// go.mod writes its toolchain as `go1.25.13`; the leading `go` is the
	// language's name, not part of the number.
	if strings.HasPrefix(strings.ToLower(rest), "go1") || strings.HasPrefix(strings.ToLower(rest), "go 1") {
		rest = strings.TrimSpace(rest[2:])
	}
	if rest == "" {
		return Spec{}, false, ParseError{Reason: ReasonUnreadable, Text: tok}
	}
	if floatingNames[strings.ToLower(rest)] {
		return Spec{}, false, ParseError{Reason: ReasonFloatingTag, Text: tok}
	}

	base, precision, wildcard, err := parseParts(rest)
	if err != nil {
		return Spec{}, false, err
	}

	// `20`, `20.x` and `20.*` all declare the same set, and so do `>=20` and
	// `>= 20.0`: the precision only changes the width of the block a bare
	// version names.
	block := blockFor(base, precision)

	if grammar == GrammarPEP440 {
		return pep440Comparator(tok, op, base, precision, wildcard, block)
	}

	switch op {
	case "", "=", "==", "===":
		return block, false, nil
	case "!=", "!":
		return block, true, nil
	case ">=":
		return Spec{Ranges: []Range{{Lo: block.Ranges[0].Lo, Hi: unbounded}}}, false, nil
	case ">":
		// Above the whole block: `>1.2` excludes every 1.2.x.
		return Spec{Ranges: []Range{{Lo: block.Ranges[0].Hi, Hi: unbounded}}}, false, nil
	case "<":
		return Spec{Ranges: []Range{{Lo: zeroVersion, Hi: block.Ranges[0].Lo}}}, false, nil
	case "<=":
		return Spec{Ranges: []Range{{Lo: zeroVersion, Hi: block.Ranges[0].Hi}}}, false, nil
	case "^":
		// npm's caret: up to the next left-most non-zero part.
		return caretRange(base, precision), false, nil
	case "~":
		// npm's tilde: allow patch changes when a minor is given.
		return tildeRange(base, precision), false, nil
	case "~=":
		// Python's compatible-release operator: `~=3.11` is `>=3.11, ==3.*`,
		// and `~=3.11.2` is `>=3.11.2, ==3.11.*`.
		return compatibleRelease(base, precision)
	default:
		return Spec{}, false, ParseError{Reason: ReasonUnreadable, Text: tok}
	}
}

// pep440Comparator reads one comparator under Python's grammar.
//
// The difference from the block grammar above is one sentence: PEP 440
// compares against the version as written, padded with zeros, and never
// against the block that version starts. So `>3.9` admits 3.9.18 -- 3.9.18 is
// above 3.9.0 -- where npm's `>18` excludes every 18.x; and `<=3.12` stops at
// 3.12.0 where npm's `<=18` admits all of 18.x. Reading a requires-python with
// npm's rule reports a repository pinned to 3.9.18 as contradicting `>3.9`,
// which pip does not, and reports one pinned to 3.12.4 as satisfying
// `<=3.12`, which pip also does not.
//
// A prefix match keeps the block, because that is what PEP 440's own wildcard
// form means: `==3.9.*` is every 3.9, and `==3.9` is 3.9.0 alone.
func pep440Comparator(tok, op string, base Version, precision int, wildcard bool, block Spec) (Spec, bool, error) {
	exact := Spec{Ranges: []Range{{Lo: base, Hi: nextVersion(base)}}}
	switch op {
	case "", "=":
		// PEP 440 defines no bare version and no single `=`. A
		// `requires-python = "3.9"` is not a specifier pip can read, and
		// guessing whether its author meant 3.9.0 or every 3.9 is the guess
		// this app does not make.
		return Spec{}, false, ParseError{Reason: ReasonUnreadable, Text: tok}
	case "==", "===":
		if wildcard {
			return block, false, nil
		}
		return exact, false, nil
	case "!=":
		if wildcard {
			return block, true, nil
		}
		return exact, true, nil
	case ">=":
		return Spec{Ranges: []Range{{Lo: base, Hi: unbounded}}}, false, nil
	case ">":
		return Spec{Ranges: []Range{{Lo: nextVersion(base), Hi: unbounded}}}, false, nil
	case "<":
		return Spec{Ranges: []Range{{Lo: zeroVersion, Hi: base}}}, false, nil
	case "<=":
		return Spec{Ranges: []Range{{Lo: zeroVersion, Hi: nextVersion(base)}}}, false, nil
	case "~=":
		// Python's compatible-release operator, which is the same set under
		// both grammars: `~=3.11` is `>=3.11, ==3.*`.
		return compatibleRelease(base, precision)
	default:
		// `^` and `~` are npm's, and `!` alone is nobody's. A Python file that
		// carries one is reported unreadable rather than read as npm.
		return Spec{}, false, ParseError{Reason: ReasonUnreadable, Text: tok}
	}
}

// nextVersion is the version immediately above v in this app's three-part
// lattice. It is what turns PEP 440's closed ends into the half-open intervals
// everything here is stated in.
func nextVersion(v Version) Version {
	return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
}

// splitOperator peels the leading comparison operator off a comparator.
func splitOperator(tok string) (string, string) {
	for _, op := range []string{"===", "==", ">=", "<=", "!=", "~=", ">", "<", "=", "^", "~", "!"} {
		if strings.HasPrefix(tok, op) {
			return op, tok[len(op):]
		}
	}
	return "", tok
}

// parseParts reads the numeric parts of a version, how many of them were
// written, and whether a wildcard ended it. A wildcard part (`x`, `X`, `*`)
// ends the version: under the block grammar `1.25.x` is the same declaration
// as `1.25`, and under PEP 440 the two differ -- `==3.9.*` is the whole minor
// and `==3.9` is exactly 3.9.0 -- so which one was written is reported rather
// than thrown away.
func parseParts(text string) (Version, int, bool, error) {
	// A pre-release or build suffix is dropped, with the release part kept.
	if i := strings.IndexAny(text, "-+"); i >= 0 {
		text = text[:i]
	}
	if text == "" {
		return Version{}, 0, false, ParseError{Reason: ReasonUnreadable, Text: text}
	}
	fields := strings.Split(text, ".")
	var v Version
	precision := 0
	wildcard := false
	for i, f := range fields {
		if i > 2 {
			// A fourth part is not a version this app can order. Reporting it
			// as unreadable is better than dropping it silently.
			return Version{}, 0, false, ParseError{Reason: ReasonUnreadable, Text: text}
		}
		if f == "x" || f == "X" || f == "*" || f == "" {
			wildcard = f != ""
			break
		}
		n, err := strconv.Atoi(f)
		if err != nil || n < 0 {
			return Version{}, 0, false, ParseError{Reason: ReasonUnreadable, Text: text}
		}
		if n >= unboundedMajor {
			return Version{}, 0, false, ParseError{Reason: ReasonUnreadable, Text: text}
		}
		switch i {
		case 0:
			v.Major = n
		case 1:
			v.Minor = n
		case 2:
			v.Patch = n
		}
		precision = i + 1
	}
	if precision == 0 {
		return Version{}, 0, false, ParseError{Reason: ReasonUnreadable, Text: text}
	}
	return v, precision, wildcard, nil
}

// blockFor is the set a bare version of the given precision names.
func blockFor(v Version, precision int) Spec {
	switch precision {
	case 1:
		return Spec{Ranges: []Range{{Lo: Version{Major: v.Major}, Hi: Version{Major: v.Major + 1}}}}
	case 2:
		return Spec{Ranges: []Range{{
			Lo: Version{Major: v.Major, Minor: v.Minor},
			Hi: Version{Major: v.Major, Minor: v.Minor + 1},
		}}}
	default:
		return Spec{Ranges: []Range{{
			Lo: v,
			Hi: Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1},
		}}}
	}
}

func caretRange(v Version, precision int) Spec {
	if v.Major > 0 || precision == 1 {
		return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: v.Major + 1}}}}
	}
	if v.Minor > 0 || precision == 2 {
		return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: 0, Minor: v.Minor + 1}}}}
	}
	return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: 0, Minor: 0, Patch: v.Patch + 1}}}}
}

func tildeRange(v Version, precision int) Spec {
	if precision == 1 {
		return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: v.Major + 1}}}}
	}
	return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: v.Major, Minor: v.Minor + 1}}}}
}

func compatibleRelease(v Version, precision int) (Spec, bool, error) {
	if precision < 2 {
		// `~=3` has no meaning: the operator needs a part to hold fixed.
		return Spec{}, false, ParseError{Reason: ReasonUnreadable, Text: v.String()}
	}
	if precision == 2 {
		return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: v.Major + 1}}}}, false, nil
	}
	return Spec{Ranges: []Range{{Lo: v, Hi: Version{Major: v.Major, Minor: v.Minor + 1}}}}, false, nil
}

// splitOutsideQuotes splits on commas that are not inside a quoted item, so a
// list entry that is itself a comma-joined range survives as one item.
func splitOutsideQuotes(text string) []string {
	out := []string{}
	var cur strings.Builder
	quote := rune(0)
	for _, c := range text {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
			cur.WriteRune(c)
		case c == '"' || c == '\'':
			quote = c
			cur.WriteRune(c)
		case c == ',':
			if strings.TrimSpace(cur.String()) != "" {
				out = append(out, strings.TrimSpace(cur.String()))
			}
			cur.Reset()
		default:
			cur.WriteRune(c)
		}
	}
	if strings.TrimSpace(cur.String()) != "" {
		out = append(out, strings.TrimSpace(cur.String()))
	}
	return out
}
