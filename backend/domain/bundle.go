package domain

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode/utf8"
)

// InputFile is one file of a repository, as text, with the path it was found
// at. The domain does no file I/O: the command line reads the directory and
// the HTTP layer reads the request body, and both hand this package the same
// thing.
type InputFile struct {
	// Path is relative to whatever root the caller walked, with forward
	// slashes. It is the anchor half of every row in the census.
	Path string
	// Content is the file's text.
	Content string
}

// MaxBundleChars is the largest bundle this app will accept in one request. It
// restates the column CHECK on census_report.bundle_text, so a rejection names
// the field instead of arriving as a driver error.
const MaxBundleChars = 4000000

// MaxPathChars is the longest path a row may be anchored to.
const MaxPathChars = 400

// bundleMarkerPrefix and bundleMarkerSuffix delimit a file inside a bundle.
//
// The format is not invented here. It is what `head` prints when it is given
// more than one file, so a bundle can be produced with a command a reader
// already has:
//
//	head -n 2000 .nvmrc package.json go.mod .github/workflows/*.yml
//
// Choosing a format somebody's tools already emit is the difference between a
// paste box that gets used and one that does not.
const (
	bundleMarkerPrefix = "==> "
	bundleMarkerSuffix = " <=="
)

// ParseBundle splits `head`-style output back into files.
//
// Text before the first marker is not a file and is dropped; a bundle with no
// marker at all is reported as an error rather than treated as one nameless
// file, because a census anchored to a path nobody wrote is a census nobody
// can act on.
func ParseBundle(text string) ([]InputFile, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("the bundle is empty")
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	var (
		out     []InputFile
		current *InputFile
		body    []string
	)
	flush := func() {
		if current == nil {
			return
		}
		// `head` puts a blank line between files; it belongs to neither.
		for len(body) > 0 && strings.TrimSpace(body[len(body)-1]) == "" {
			body = body[:len(body)-1]
		}
		current.Content = strings.Join(body, "\n")
		out = append(out, *current)
		current = nil
		body = nil
	}

	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if strings.HasPrefix(trimmed, bundleMarkerPrefix) && strings.HasSuffix(trimmed, bundleMarkerSuffix) {
			flush()
			name := trimmed[len(bundleMarkerPrefix) : len(trimmed)-len(bundleMarkerSuffix)]
			current = &InputFile{Path: NormalisePath(name)}
			continue
		}
		if current == nil {
			continue
		}
		body = append(body, line)
	}
	flush()

	if len(out) == 0 {
		return nil, fmt.Errorf(
			"no %sPATH%s marker in the text, so there is nothing to anchor a row to",
			bundleMarkerPrefix, bundleMarkerSuffix)
	}
	return out, nil
}

// FormatBundle writes files back out in the same format, so a round trip is
// exact and the demonstration and the command line can be given the same
// input.
func FormatBundle(files []InputFile) string {
	var b strings.Builder
	for i, f := range files {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(bundleMarkerPrefix)
		b.WriteString(f.Path)
		b.WriteString(bundleMarkerSuffix)
		b.WriteString("\n")
		b.WriteString(f.Content)
		if !strings.HasSuffix(f.Content, "\n") {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// NormalisePath puts a path into the one form every row is anchored with:
// forward slashes, no leading "./", no leading slash, no trailing slash.
func NormalisePath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.ReplaceAll(p, "\\", "/")
	for strings.HasPrefix(p, "./") {
		p = p[2:]
	}
	p = strings.TrimPrefix(p, "/")
	p = strings.TrimSuffix(p, "/")
	return p
}

// FileShape is the kind of file a path names. Nothing is read until the path
// says it is worth reading: a repository is mostly source code, and a census
// that opened every file in it would be slow for no gain.
type FileShape string

const (
	ShapeNone           FileShape = ""
	ShapeNvmrc          FileShape = "nvmrc"
	ShapeNodeVersion    FileShape = "node-version"
	ShapePythonVersion  FileShape = "python-version"
	ShapeGoVersion      FileShape = "go-version"
	ShapeToolVersions   FileShape = "tool-versions"
	ShapeMise           FileShape = "mise"
	ShapePackageJSON    FileShape = "package-json"
	ShapePyProject      FileShape = "pyproject"
	ShapeSetupCfg       FileShape = "setup-cfg"
	ShapeGoMod          FileShape = "go-mod"
	ShapeNetlify        FileShape = "netlify"
	ShapeDockerfile     FileShape = "dockerfile"
	ShapeGitHubWorkflow FileShape = "github-workflow"
)

// ShapeOf classifies a path. It is the whole of this app's "which files count"
// answer, and it is deliberately a short, readable list rather than a pattern
// language: a reader has to be able to see what was looked at and what was
// not, because everything this app says is about the files it read.
func ShapeOf(p string) FileShape {
	p = NormalisePath(p)
	if p == "" {
		return ShapeNone
	}
	base := path.Base(p)
	lower := strings.ToLower(base)

	if isWorkflowPath(p) {
		return ShapeGitHubWorkflow
	}
	switch base {
	case ".nvmrc":
		return ShapeNvmrc
	case ".node-version":
		return ShapeNodeVersion
	case ".python-version":
		return ShapePythonVersion
	case ".go-version":
		return ShapeGoVersion
	case ".tool-versions":
		return ShapeToolVersions
	case "mise.toml", ".mise.toml", "mise.local.toml", ".mise.local.toml":
		return ShapeMise
	case "package.json":
		return ShapePackageJSON
	case "pyproject.toml":
		return ShapePyProject
	case "setup.cfg":
		return ShapeSetupCfg
	case "go.mod":
		return ShapeGoMod
	case "netlify.toml":
		return ShapeNetlify
	}
	// mise also reads .mise/config.toml and .config/mise/config.toml.
	if base == "config.toml" && (strings.Contains(p, ".mise/") || strings.Contains(p, "mise/")) {
		return ShapeMise
	}
	if lower == "dockerfile" || lower == "containerfile" ||
		strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile") {
		return ShapeDockerfile
	}
	return ShapeNone
}

func isWorkflowPath(p string) bool {
	if !strings.Contains(p, ".github/workflows/") {
		return false
	}
	lower := strings.ToLower(p)
	return strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")
}

// IsCandidate reports whether a path is worth reading at all.
func IsCandidate(p string) bool { return ShapeOf(p) != ShapeNone }

// SkippedDirectories are the directory names a walk does not descend into.
//
// They are named rather than guessed at because the census has to say what it
// did not look at. Every one of them holds somebody else's declarations: a
// node_modules tree carries thousands of `engines.node` claims that belong to
// dependencies, and counting them would bury the handful that are the
// repository's own.
var SkippedDirectories = []string{
	".git", ".hg", ".svn",
	"node_modules", "bower_components", "vendor", "third_party",
	".venv", "venv", "env", "site-packages", "__pycache__", ".tox", ".nox",
	"dist", "build", "out", "target", "coverage", ".next", ".nuxt", ".output",
	".terraform", ".gradle", ".idea", ".vscode", "Pods", ".dart_tool",
}

// IsSkippedDirectory reports whether a directory name is one of the above.
func IsSkippedDirectory(name string) bool {
	for _, d := range SkippedDirectories {
		if name == d {
			return true
		}
	}
	return false
}

// SortFiles puts a file list into a stable order, so two censuses over the
// same repository produce the same report in the same order.
func SortFiles(files []InputFile) []InputFile {
	out := make([]InputFile, len(files))
	copy(out, files)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// ValidateBundle checks the text a caller sent before anything reads it.
func ValidateBundle(text string) FieldErrors {
	errs := FieldErrors{}
	if strings.TrimSpace(text) == "" {
		errs.Add("bundle", "there is nothing to take a census of")
		return errs
	}
	if utf8.RuneCountInString(text) > MaxBundleChars {
		errs.Add("bundle", fmt.Sprintf("this app does not read a bundle longer than %d characters", MaxBundleChars))
	}
	return errs
}
