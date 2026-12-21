package domain

import (
	"encoding/json"
	"io"
	"strings"
)

// A detector reads one file shape and reports the declaration sites it found.
// It resolves nothing: the value it reports is the text as written, and the
// catalogue and the version grammar decide what that text means. Keeping the
// two apart is what lets a reader change a site's kind in the interface and
// see every row restate itself without a new build.

// RawSite is one declaration as it was found, before the catalogue has been
// consulted and before the value has been resolved.
type RawSite struct {
	// Code is the catalogue entry this declaration belongs to.
	Code string
	// Path is the file, relative to the walked root.
	Path string
	// Line is the 1-based physical line the declaration sits on.
	Line int
	// Locator is where inside the file it sits: "engines.node", "line 1".
	Locator string
	// Value is the text as written. Nothing here trims it into a version.
	Value string
	// Tool is the pinned tool's name, for a toolchain pin, and empty
	// otherwise.
	Tool string
	// ForcedReason short-circuits the version grammar for a declaration that
	// is unresolvable for a reason the grammar cannot see from the text alone
	// -- an image with no tag at all, or a setting that points at another
	// file. The grammar covers the rest.
	ForcedReason UndecidedReason
	// Grammar is the rule book the value is written in. The detector sets it
	// because the detector is what knows the file format: a requires-python is
	// a PEP 440 specifier and an engines.node is an npm range, and the two
	// read `>3.9` and `>18` by different rules. The zero value is the block
	// grammar, which every site but Python's two uses.
	Grammar Grammar
}

// DetectResult is what one file produced: the declaration sites found in it,
// and whether the reader was stopped by the file's own syntax before the end.
//
// PartlyRead is separate from the sites because they answer different
// questions. The sites are what was read; PartlyRead is how much of the file
// they are drawn from. A package.json that stops parsing on line 3 can still
// yield the declaration on line 2, and a census that printed that row without
// saying the rest of the file was never read would be describing a repository
// it had not finished looking at.
type DetectResult struct {
	Sites []RawSite
	// PartlyRead is true when the file's shape was recognised but its syntax
	// broke part-way, so Sites holds what was read BEFORE the break and
	// anything after it is not in this census.
	PartlyRead bool
}

// Detect reads one file and reports every declaration site in it.
//
// The file's shape decides which detectors run. A file this app does not
// recognise produces nothing, which is not the same as producing nothing to
// report: the census counts the files it read and says so.
func Detect(file InputFile) DetectResult {
	path := NormalisePath(file.Path)
	// A UTF-8 byte-order mark is an encoding marker and not content. It is
	// stripped here, once, for every shape: left in place it makes the first
	// value of a .nvmrc unreadable and stops encoding/json on the first byte,
	// and neither is a fact about the repository. It sits before the first
	// newline, so no line number moves.
	content := strings.TrimPrefix(file.Content, "\ufeff")
	switch ShapeOf(path) {
	case ShapeNvmrc:
		return DetectResult{Sites: wholeFileSite(SiteNodeNvmrc, path, content)}
	case ShapeNodeVersion:
		return DetectResult{Sites: wholeFileSite(SiteNodeVersionFile, path, content)}
	case ShapePythonVersion:
		return DetectResult{Sites: wholeFileSite(SitePythonVersionFile, path, content)}
	case ShapeGoVersion:
		return DetectResult{Sites: wholeFileSite(SiteGoVersionFile, path, content)}
	case ShapeToolVersions:
		return DetectResult{Sites: detectToolVersions(path, content)}
	case ShapeMise:
		return DetectResult{Sites: detectMise(path, content)}
	case ShapePackageJSON:
		sites, partly := detectPackageJSON(path, content)
		return DetectResult{Sites: sites, PartlyRead: partly}
	case ShapePyProject:
		return DetectResult{Sites: detectPyProject(path, content)}
	case ShapeSetupCfg:
		return DetectResult{Sites: detectSetupCfg(path, content)}
	case ShapeGoMod:
		return DetectResult{Sites: detectGoMod(path, content)}
	case ShapeNetlify:
		return DetectResult{Sites: detectNetlify(path, content)}
	case ShapeDockerfile:
		return DetectResult{Sites: detectDockerfile(path, content)}
	case ShapeGitHubWorkflow:
		return DetectResult{Sites: detectWorkflow(path, content)}
	default:
		return DetectResult{}
	}
}

// splitLines cuts a file into physical lines, keeping the number an editor
// would show for each. Every row's anchor is carried from here to the report
// rather than recomputed at the end: an anchor that points at the wrong line
// is a false claim, and it is the one part of a row a reader acts on directly.
func splitLines(content string) []string {
	normalised := strings.ReplaceAll(content, "\r\n", "\n")
	normalised = strings.ReplaceAll(normalised, "\r", "\n")
	return strings.Split(normalised, "\n")
}

// wholeFileSite reads a file whose entire content is one version: .nvmrc and
// its three siblings. The first line that is neither blank nor a comment is
// the declaration; a file with nothing else in it declares nothing.
func wholeFileSite(code, path, content string) []RawSite {
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(line)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		return []RawSite{{
			Code:    code,
			Path:    path,
			Line:    i + 1,
			Locator: "the whole file",
			Value:   text,
		}}
	}
	return nil
}

// toolVersionsNames maps the names asdf and mise use in .tool-versions and in
// a [tools] table to the catalogue codes they belong to.
var toolVersionsNames = map[string]struct {
	toolVersions string
	mise         string
}{
	"nodejs": {SiteNodeToolVersions, SiteNodeMise},
	"node":   {SiteNodeToolVersions, SiteNodeMise},
	"python": {SitePythonToolVersions, SitePythonMise},
	"golang": {SiteGoToolVersions, SiteGoMise},
	"go":     {SiteGoToolVersions, SiteGoMise},
}

// detectToolVersions reads asdf's .tool-versions: one tool per line, then one
// or more versions. Several versions on one line are one declaration of a set,
// not several declarations, so they are reported as a list.
func detectToolVersions(path, content string) []RawSite {
	var out []RawSite
	for i, line := range splitLines(content) {
		text := stripHash(line)
		fields := strings.Fields(text)
		if len(fields) < 2 {
			continue
		}
		names, ok := toolVersionsNames[strings.ToLower(fields[0])]
		if !ok {
			continue
		}
		value := fields[1]
		if len(fields) > 2 {
			value = "[" + strings.Join(fields[1:], ", ") + "]"
		}
		out = append(out, RawSite{
			Code:    names.toolVersions,
			Path:    path,
			Line:    i + 1,
			Locator: fields[0],
			Value:   value,
		})
	}
	return out
}

// detectMise reads a [tools] table. Only the table is read: a version under
// [env] or in a task is not a declaration of the runtime this app is counting.
func detectMise(path, content string) []RawSite {
	var out []RawSite
	inTools := false
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(stripHash(line))
		if strings.HasPrefix(text, "[") {
			inTools = text == "[tools]"
			continue
		}
		if !inTools {
			continue
		}
		key, value, ok := splitAssignment(text)
		if !ok {
			continue
		}
		names, known := toolVersionsNames[strings.ToLower(key)]
		if !known {
			continue
		}
		out = append(out, RawSite{
			Code:    names.mise,
			Path:    path,
			Line:    i + 1,
			Locator: "[tools] " + key,
			Value:   unwrapInlineTable(value),
		})
	}
	return out
}

// unwrapInlineTable pulls the version out of mise's `{ version = "20" }` form
// and leaves everything else alone.
func unwrapInlineTable(value string) string {
	text := strings.TrimSpace(value)
	if !strings.HasPrefix(text, "{") {
		return text
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(text, "{"), "}")
	for _, part := range strings.Split(inner, ",") {
		key, v, ok := splitAssignment(strings.TrimSpace(part))
		if ok && strings.EqualFold(strings.TrimSpace(key), "version") {
			return strings.TrimSpace(v)
		}
	}
	return text
}

// packageJSONPaths are the three declarations a package.json can carry, and
// the catalogue code and locator each one belongs to.
var packageJSONPaths = map[string]struct {
	code    string
	locator string
}{
	"engines.node":   {SiteNodeEngines, "engines.node"},
	"packageManager": {SiteNodePackageManager, "packageManager"},
	"volta.node":     {SiteNodeVolta, "volta.node"},
}

// detectPackageJSON reads the three declarations a package.json can carry.
//
// It returns what it read AND whether the document parsed to the end, because
// a package.json that does not parse is not a package.json that declares
// nothing. The two are told apart in the census: the sites found before the
// syntax error are reported as ordinary rows, and the file is named as one
// this census only read part of.
func detectPackageJSON(path, content string) ([]RawSite, bool) {
	hits, err := scanJSONScalars(content, packageJSONPaths)
	var out []RawSite
	for _, h := range hits {
		entry := packageJSONPaths[h.path]
		site := RawSite{
			Code:    entry.code,
			Path:    path,
			Line:    h.line,
			Locator: entry.locator,
			Value:   h.value,
		}
		if entry.code == SiteNodePackageManager {
			// The whole pin stays in Value, so the report quotes the file
			// rather than a piece of it; the tool travels alongside so that two
			// pins naming different tools are never compared.
			tool := splitToolPin(h.value)
			site.Tool = tool
			if tool == "" {
				site.ForcedReason = ReasonUnreadable
			}
		}
		out = append(out, site)
	}
	return out, err != nil
}

// splitToolPin reads the tool's name out of `pnpm@10.28.1`. The name matters:
// two packageManager lines pinning different tools are not two answers to one
// question, and comparing them would invent a conflict. The version half is not
// returned, because the whole pin stays in the reported value so that the
// report quotes the file rather than a piece of it.
func splitToolPin(value string) string {
	text := strings.TrimSpace(strings.Trim(strings.TrimSpace(value), "\"'"))
	// npm writes an integrity hash after a `+`; it is not part of the version.
	if i := strings.Index(text, "+"); i >= 0 {
		text = text[:i]
	}
	at := strings.LastIndex(text, "@")
	if at <= 0 || at == len(text)-1 {
		return ""
	}
	return strings.ToLower(text[:at])
}

// jsonScalar is one scalar value found at a dotted path, with the line its key
// sits on.
type jsonScalar struct {
	path  string
	value string
	line  int
}

// scanJSONScalars walks a JSON document and reports the scalar values at the
// wanted dotted paths, with line numbers.
//
// encoding/json's streaming decoder is used rather than a hand-written parser
// because it is the parser the rest of the world's tools agree with, and
// because Decoder.InputOffset gives the byte position a token was read at --
// which is what turns a value into a line a reader can open their editor on.
//
// A document that does not parse to the end reports what it read before the
// error, and the error. Nothing is guessed past the break -- the scanner does
// not resume, and every value it returns was read by the real parser off a
// real line -- but nothing already read is thrown away either. Discarding it
// is what made `head -n 2000 package.json`, which is the bundle recipe in this
// app's own README, report a repository as declaring nothing at all.
func scanJSONScalars(content string, want map[string]struct {
	code    string
	locator string
},
) ([]jsonScalar, error) {
	dec := json.NewDecoder(strings.NewReader(content))
	dec.UseNumber()
	offsets := newLineIndex(content)

	var out []jsonScalar
	var walk func(prefix string, keyLine int) error
	walk = func(prefix string, keyLine int) error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		delim, isDelim := tok.(json.Delim)
		if !isDelim {
			if _, wanted := want[prefix]; wanted {
				out = append(out, jsonScalar{path: prefix, value: tokenText(tok), line: keyLine})
			}
			return nil
		}
		switch delim {
		case '{':
			for dec.More() {
				keyTok, keyErr := dec.Token()
				if keyErr != nil {
					return keyErr
				}
				// The offset is read AFTER the key, because Decoder reports the
				// end of the token it just returned: taken before, it points at
				// the end of the PREVIOUS token, which is on the previous line
				// for every key but the first.
				keyOffset := dec.InputOffset()
				name, ok := keyTok.(string)
				if !ok {
					return errUnexpectedJSONKey
				}
				child := name
				if prefix != "" {
					child = prefix + "." + name
				}
				if err := walk(child, offsets.lineAt(int(keyOffset))); err != nil {
					return err
				}
			}
		case '[':
			for dec.More() {
				if err := walk(prefix+"[]", keyLine); err != nil {
					return err
				}
			}
		}
		if _, err := dec.Token(); err != nil {
			return err
		}
		return nil
	}

	if err := walk("", 1); err != nil {
		return out, err
	}
	// A document with trailing content -- `{} {}` or `{}garbage` -- is not one
	// document, and encoding/json only says so when it is asked for the next
	// token.
	if _, err := dec.Token(); err != io.EOF {
		return out, errTrailingJSON
	}
	return out, nil
}

// errTrailingJSON is returned when a file holds more than one JSON document.
var errTrailingJSON = jsonTrailingError{}

type jsonTrailingError struct{}

func (jsonTrailingError) Error() string { return "more than one JSON document in the file" }

// errUnexpectedJSONKey is returned when an object key is not a string, which
// encoding/json does not produce but which the type switch above must still
// answer for.
var errUnexpectedJSONKey = jsonKeyError{}

type jsonKeyError struct{}

func (jsonKeyError) Error() string { return "an object key that is not a string" }

func tokenText(tok any) string {
	switch v := tok.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		if v {
			return "true"
		}
		return "false"
	case nil:
		return ""
	default:
		return ""
	}
}

// lineIndex turns a byte offset into a 1-based line number.
type lineIndex struct {
	starts []int
}

func newLineIndex(content string) lineIndex {
	starts := []int{0}
	for i := 0; i < len(content); i++ {
		if content[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return lineIndex{starts: starts}
}

func (l lineIndex) lineAt(offset int) int {
	// A linear scan from the end: the walker moves forward through the
	// document, so the answer is almost always the last line.
	for i := len(l.starts) - 1; i >= 0; i-- {
		if offset >= l.starts[i] {
			return i + 1
		}
	}
	return 1
}

// detectPyProject reads requires-python out of the [project] table. The table
// matters: a `requires-python` under [tool.something] is that tool's setting
// and not a claim about what this package supports.
func detectPyProject(path, content string) []RawSite {
	var out []RawSite
	section := ""
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(stripHash(line))
		if strings.HasPrefix(text, "[") {
			section = text
			continue
		}
		if section != "[project]" {
			continue
		}
		key, value, ok := splitAssignment(text)
		if !ok || strings.ToLower(strings.TrimSpace(key)) != "requires-python" {
			continue
		}
		out = append(out, RawSite{
			Code:    SitePythonRequires,
			Path:    path,
			Line:    i + 1,
			Locator: "[project] requires-python",
			Value:   strings.TrimSpace(value),
			Grammar: GrammarPEP440,
		})
	}
	return out
}

// detectSetupCfg reads python_requires out of the [options] section.
func detectSetupCfg(path, content string) []RawSite {
	var out []RawSite
	section := ""
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(stripHash(line))
		if strings.HasPrefix(text, "[") {
			section = text
			continue
		}
		if section != "[options]" {
			continue
		}
		key, value, ok := splitAssignment(text)
		if !ok || strings.ToLower(strings.TrimSpace(key)) != "python_requires" {
			continue
		}
		out = append(out, RawSite{
			Code:    SitePythonSetupCfg,
			Path:    path,
			Line:    i + 1,
			Locator: "[options] python_requires",
			Value:   strings.TrimSpace(value),
			Grammar: GrammarPEP440,
		})
	}
	return out
}

// detectGoMod reads the two declarations a go.mod carries, which say different
// things: `go` is the language version the source is written against, and
// `toolchain` is the compiler that is fetched to build it. A repository where
// they differ is ordinary, which is why they are two kinds and are never
// compared with each other.
func detectGoMod(path, content string) []RawSite {
	var out []RawSite
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(stripSlashComment(line))
		fields := strings.Fields(text)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "go":
			out = append(out, RawSite{
				Code:    SiteGoModLanguage,
				Path:    path,
				Line:    i + 1,
				Locator: "the go directive",
				Value:   fields[1],
			})
		case "toolchain":
			out = append(out, RawSite{
				Code:    SiteGoModToolchain,
				Path:    path,
				Line:    i + 1,
				Locator: "the toolchain directive",
				Value:   fields[1],
				Tool:    ToolGoToolchain,
			})
		}
	}
	return out
}

// netlifyKeys are the build-environment variables Netlify reads a runtime
// version out of.
var netlifyKeys = map[string]string{
	"NODE_VERSION":   SiteNodeNetlify,
	"PYTHON_VERSION": SitePythonNetlify,
	"GO_VERSION":     SiteGoNetlify,
}

func detectNetlify(path, content string) []RawSite {
	var out []RawSite
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(stripHash(line))
		key, value, ok := splitAssignment(text)
		if !ok {
			continue
		}
		code, known := netlifyKeys[strings.ToUpper(strings.TrimSpace(key))]
		if !known {
			continue
		}
		out = append(out, RawSite{
			Code:    code,
			Path:    path,
			Line:    i + 1,
			Locator: strings.TrimSpace(key),
			Value:   strings.TrimSpace(value),
		})
	}
	return out
}

// dockerImages maps a base image's name to the catalogue code a FROM line
// naming it belongs to.
var dockerImages = map[string]string{
	"node":    SiteNodeDockerImage,
	"nodejs":  SiteNodeDockerImage,
	"python":  SitePythonDockerImage,
	"golang":  SiteGoDockerImage,
	"go":      SiteGoDockerImage,
	"cimg/go": SiteGoDockerImage,
}

// detectDockerfile reads FROM lines.
//
// Three of the four things a FROM line can say are not versions, and each of
// them is reported as its own undecided reason rather than dropped: an image
// pinned by digest names bytes, an image with no tag names whatever the
// registry serves, and a tag built out of a build argument names something
// resolved somewhere this app cannot see.
func detectDockerfile(path, content string) []RawSite {
	var out []RawSite
	for i, line := range splitLines(content) {
		text := strings.TrimSpace(stripHash(line))
		fields := strings.Fields(text)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "FROM") {
			continue
		}
		ref := ""
		for _, f := range fields[1:] {
			if strings.HasPrefix(f, "--") {
				continue
			}
			ref = f
			break
		}
		if ref == "" {
			continue
		}
		site, ok := dockerSiteFor(ref)
		if !ok {
			continue
		}
		site.Path = path
		site.Line = i + 1
		out = append(out, site)
	}
	return out
}

// dockerSiteFor reads one image reference.
func dockerSiteFor(ref string) (RawSite, bool) {
	name, tag, digest := splitImageRef(ref)
	code, known := dockerImages[strings.ToLower(name)]
	if !known {
		// A repository-qualified image still counts when its last element is
		// one of the base images: ghcr.io/example/node:20 runs Node.
		last := name
		if i := strings.LastIndex(name, "/"); i >= 0 {
			last = name[i+1:]
		}
		code, known = dockerImages[strings.ToLower(last)]
		if !known {
			return RawSite{}, false
		}
	}
	site := RawSite{Code: code, Locator: "FROM " + name, Value: tag}
	switch {
	case digest != "":
		site.Value = digest
		site.ForcedReason = ReasonDigest
	case tag == "":
		site.Value = name
		site.ForcedReason = ReasonUntagged
	}
	return site, true
}

// splitImageRef cuts an image reference into its name, its tag and its digest.
func splitImageRef(ref string) (name, tag, digest string) {
	if i := strings.Index(ref, "@"); i >= 0 {
		return ref[:i], "", ref[i+1:]
	}
	slash := strings.LastIndex(ref, "/")
	colon := strings.LastIndex(ref, ":")
	if colon > slash {
		return ref[:colon], ref[colon+1:], ""
	}
	return ref, "", ""
}

// workflowKeys maps a GitHub Actions input name to the catalogue code it
// belongs to.
var workflowKeys = map[string]string{
	"node-version":   SiteNodeWorkflow,
	"python-version": SitePythonWorkflow,
	"go-version":     SiteGoWorkflow,
}

// workflowFileKeys are the inputs that name a file instead of a version. They
// are reported, as undecided, rather than ignored: a workflow that reads its
// version out of .nvmrc has a declaration site there, and saying nothing about
// it would leave the reader thinking the job pins nothing.
var workflowFileKeys = map[string]string{
	"node-version-file":   SiteNodeWorkflow,
	"python-version-file": SitePythonWorkflow,
	"go-version-file":     SiteGoWorkflow,
}

// detectWorkflow reads a GitHub Actions workflow.
//
// It is a line scanner, not a YAML parser, and the honest-limits block says
// so. What it costs: an input written as a block scalar, or nested somewhere
// this scanner does not follow, is not seen. What it buys: every value it does
// see is anchored to the physical line it was written on, and a value it
// cannot resolve -- which on a repository built out of reusable workflows is
// most of them -- is reported as undecided with the reason, never guessed at.
func detectWorkflow(path, content string) []RawSite {
	lines := splitLines(content)
	var out []RawSite
	for i, line := range lines {
		text := stripYAMLComment(line)
		key, value, ok := splitYAMLKey(text)
		if !ok {
			continue
		}
		key = strings.ToLower(key)
		if code, known := workflowFileKeys[key]; known {
			out = append(out, RawSite{
				Code:         code,
				Path:         path,
				Line:         i + 1,
				Locator:      key,
				Value:        strings.TrimSpace(value),
				ForcedReason: ReasonIndirect,
			})
			continue
		}
		code, known := workflowKeys[key]
		if !known {
			continue
		}
		v := strings.TrimSpace(value)
		if v == "" {
			// A block list on the following lines is one declaration of a set.
			if items := readBlockList(lines, i+1, indentOf(text)); len(items) > 0 {
				v = "[" + strings.Join(items, ", ") + "]"
			}
		}
		if v == "" {
			continue
		}
		out = append(out, RawSite{
			Code:    code,
			Path:    path,
			Line:    i + 1,
			Locator: key,
			Value:   v,
		})
	}
	return out
}

// readBlockList collects `- item` lines indented further than the key they
// belong to.
func readBlockList(lines []string, from, keyIndent int) []string {
	var items []string
	for i := from; i < len(lines); i++ {
		text := stripYAMLComment(lines[i])
		if strings.TrimSpace(text) == "" {
			continue
		}
		if indentOf(text) <= keyIndent {
			break
		}
		item := strings.TrimSpace(text)
		if !strings.HasPrefix(item, "- ") && item != "-" {
			break
		}
		item = strings.TrimSpace(strings.TrimPrefix(item, "-"))
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

func indentOf(line string) int {
	n := 0
	for _, c := range line {
		if c != ' ' && c != '\t' {
			break
		}
		n++
	}
	return n
}

// splitYAMLKey reads `key: value` out of a line, including a line that is
// itself a list item (`- node-version: 20`). It answers false for anything
// else.
func splitYAMLKey(line string) (string, string, bool) {
	text := strings.TrimSpace(line)
	if text == "" || strings.HasPrefix(text, "#") {
		return "", "", false
	}
	text = strings.TrimSpace(strings.TrimPrefix(text, "- "))
	colon := strings.Index(text, ":")
	if colon <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(text[:colon])
	key = strings.Trim(key, "\"'")
	if key == "" || strings.ContainsAny(key, " \t{}[]") {
		return "", "", false
	}
	return key, text[colon+1:], true
}

// stripYAMLComment removes a trailing comment. A `#` that is not preceded by a
// space is part of the value, which is how YAML reads it.
func stripYAMLComment(line string) string {
	quote := rune(0)
	prev := rune(0)
	for i, c := range line {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && (i == 0 || prev == ' ' || prev == '\t'):
			return line[:i]
		}
		prev = c
	}
	return line
}

// stripHash removes a `#` comment from a line of TOML, of a Dockerfile or of
// .tool-versions, all three of which spell a comment the same way.
func stripHash(line string) string {
	quote := rune(0)
	for i, c := range line {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#':
			return line[:i]
		}
	}
	return line
}

// stripSlashComment removes a `//` comment, which is how go.mod spells one.
func stripSlashComment(line string) string {
	if i := strings.Index(line, "//"); i >= 0 {
		return line[:i]
	}
	return line
}

// splitAssignment reads `key = value` or `key: value` out of a line.
func splitAssignment(line string) (string, string, bool) {
	text := strings.TrimSpace(line)
	if text == "" {
		return "", "", false
	}
	i := strings.IndexAny(text, "=:")
	if i <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(text[:i])
	if key == "" || strings.ContainsAny(key, " \t") {
		return "", "", false
	}
	return key, strings.TrimSpace(text[i+1:]), true
}
