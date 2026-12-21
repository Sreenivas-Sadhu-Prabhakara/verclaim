package domain

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Census.Text renders a census the way the command line prints it.
//
// It returns a string and opens nothing: the domain does no I/O, so the caller
// decides where the text goes. Keeping the rendering here rather than in the
// command means the exact output a person reads in a terminal is covered by
// the tests in this package.
//
// The first line of every row is deliberately in the shape editors and scripts
// already understand:
//
//	package.json:14: drift  NODE-ENGINES  >= 22.0.0  (consumer claim)
//
// so that a line can be clicked, grepped or cut on a colon without this app
// inventing a format of its own.
type TextOptions struct {
	// Verbose adds the catalogue entry's title, the computed note, what the
	// row does not settle, and every further file the identical assertion was
	// found in.
	Verbose bool
	// MaxOccurrences caps how many files an identical assertion lists under
	// it. Zero means the default.
	MaxOccurrences int
}

// defaultMaxOccurrences is how many files one collapsed row names before it
// says how many more there are. A row that listed all forty-five would bury
// the rest of the table, and a row that listed none would hide that the
// assertion is made in forty-five places.
const defaultMaxOccurrences = 5

// Text renders the whole census.
func (c Census) Text(opts TextOptions) string {
	var b strings.Builder
	name := c.RootLabel
	if name == "" {
		name = "(unnamed)"
	}
	limit := opts.MaxOccurrences
	if limit <= 0 {
		limit = defaultMaxOccurrences
	}

	if c.NothingDeclared() {
		fmt.Fprintf(&b, "%s: no file here declares a version of %s.\n", name, ecosystemList())
		fmt.Fprintf(&b, "  %s read, %s considered. Nothing was compared, so nothing here says the versions agree.\n",
			plural(c.FilesRead, "file", "files"),
			plural(c.SitesConsidered, "catalogue entry", "catalogue entries"))
		b.WriteString(c.skippedText())
		return b.String()
	}

	lastGroup := ""
	for _, row := range c.Rows {
		if row.Group != lastGroup {
			lastGroup = row.Group
			b.WriteString("\n")
			fmt.Fprintf(&b, "%s\n", c.groupHeader(row.Group))
		}
		at := row.At()
		value := row.Normalised
		if value == "" {
			value = "not resolvable"
		}
		fmt.Fprintf(&b, "%s:%d: %s  %s  %s  (%s)\n",
			at.Path, at.Line, pad(row.Severity.Short(), 9), row.SiteCode, value, row.Kind.Label())
		if !opts.Verbose {
			continue
		}
		fmt.Fprintf(&b, "        | %s: %s\n", at.Locator, row.RawValue)
		if row.SiteTitle != "" {
			fmt.Fprintf(&b, "        site:        %s\n", row.SiteTitle)
		}
		if row.Note != "" {
			fmt.Fprintf(&b, "        %s: %s\n", row.Relation, row.Note)
		}
		if row.LeavesOpen != "" {
			fmt.Fprintf(&b, "        leaves open: %s\n", row.LeavesOpen)
		}
		if row.FileCount > 1 {
			fmt.Fprintf(&b, "        also in:     %s\n", moreFiles(row, limit))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	for _, cov := range c.Coverage {
		fmt.Fprintf(&b, "coverage: %s\n", cov.Text)
	}

	b.WriteString("\n")
	fmt.Fprintf(&b, "%s: %s over %s, from %s\n",
		name,
		plural(c.Count(), "assertion", "assertions"),
		plural(c.FilesRead, "file", "files"),
		plural(c.SitesConsidered, "active catalogue entry", "active catalogue entries"))
	b.WriteString("  " + c.SeveritySummary() + "\n")
	if len(c.UndecidedReasons) > 0 {
		b.WriteString("  undecided: " + c.UndecidedSummary() + "\n")
	}
	if c.Truncated {
		fmt.Fprintf(&b, "  the table stops at %d rows, which is where the setting is; there are more\n", c.TruncatedAt)
	}
	b.WriteString(c.skippedText())
	return b.String()
}

func (c Census) skippedText() string {
	var b strings.Builder
	for _, p := range c.FilesTooLarge {
		fmt.Fprintf(&b, "  %s was not read: it is over the size setting, so nothing here is about it\n", p)
	}
	for _, p := range c.FilesPartlyRead {
		fmt.Fprintf(&b, "  %s is not valid JSON: it was read only as far as the syntax holds, so anything after that point is not in this census\n", p)
	}
	if c.FilesBeyondLimit > 0 {
		fmt.Fprintf(&b, "  %d further candidate file(s) were not read: the file-count setting was reached\n", c.FilesBeyondLimit)
	}
	if c.SitesWithoutCatalogueEntry > 0 {
		fmt.Fprintf(&b, "  %d declaration(s) were found and dropped: the catalogue has no active entry for them\n",
			c.SitesWithoutCatalogueEntry)
	}
	return b.String()
}

// groupHeader names the anchor a group's rows are stated against.
func (c Census) groupHeader(group string) string {
	for _, a := range c.Anchors {
		if a.Group == group {
			return fmt.Sprintf("%s — anchor %s = %s (%s, %s)",
				group, a.At.String(), a.Normalised, a.SiteCode, a.Kind.Label())
		}
	}
	return group + " — no resolved declaration to anchor on"
}

func moreFiles(row Row, limit int) string {
	paths := []string{}
	seen := map[string]bool{}
	for _, o := range row.Occurrences {
		if seen[o.Path] {
			continue
		}
		seen[o.Path] = true
		paths = append(paths, o.String())
	}
	if len(paths) <= 1 {
		return "(nowhere else)"
	}
	rest := paths[1:]
	if len(rest) <= limit {
		return strings.Join(rest, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(rest[:limit], ", "), len(rest)-limit)
}

// SeveritySummary names how many rows landed at each level that has any.
func (c Census) SeveritySummary() string {
	parts := []string{}
	for s := SeverityLowest; s <= SeverityHighest; s++ {
		if n := c.SeverityCounts[s]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, Severity(s).Label()))
		}
	}
	if n := c.SeverityCounts[0]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", n, Severity(0).Label()))
	}
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, "; ")
}

// UndecidedSummary names the undecided rows by reason.
func (c Census) UndecidedSummary() string {
	parts := make([]string, 0, len(c.UndecidedReasons))
	for _, r := range c.UndecidedReasons {
		parts = append(parts, fmt.Sprintf("%d %s", r.Count, r.Reason))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "; ")
}

// BySite counts the rows per catalogue code, most first, then by code. It is
// what the interface's summary column shows.
func (c Census) BySite() []SiteCount {
	counts := map[string]int{}
	for _, r := range c.Rows {
		counts[r.SiteCode]++
	}
	out := make([]SiteCount, 0, len(counts))
	for code, n := range counts {
		out = append(out, SiteCount{Code: code, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Code < out[j].Code
	})
	return out
}

// SiteCount is one row of Census.BySite.
type SiteCount struct {
	Code  string
	Count int
}

func ecosystemList() string {
	names := make([]string, 0, len(AllEcosystems))
	for _, e := range AllEcosystems {
		names = append(names, e.Label())
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

func pad(s string, width int) string {
	for len(s) < width {
		s += " "
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
