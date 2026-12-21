package domain

import "testing"

// One fixture per detector, with the physical line counted by hand.
//
// Each case asserts the exact catalogue code, the exact line, the exact locator
// and the exact text read out of the file. A detector that finds the right
// declaration on the wrong line is telling the reader something false, and the
// line is the part of a row a reader acts on directly.

type want struct {
	code    string
	line    int
	locator string
	value   string
	tool    string
	forced  UndecidedReason
}

// detectSites is Detect when a case is only about the sites. A case that is
// about how much of the file was read asserts PartlyRead itself.
func detectSites(path, content string) []RawSite {
	return Detect(InputFile{Path: path, Content: content}).Sites
}

func TestDetect(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		content string
		want    []want
	}{
		{
			name: "nvmrc",
			path: ".nvmrc",
			content: lines(
				/* 1 */ "# the version this shop develops against",
				/* 2 */ "20.11.1",
			),
			want: []want{{SiteNodeNvmrc, 2, "the whole file", "20.11.1", "", ""}},
		},
		{
			name:    "node-version file",
			path:    "web/.node-version",
			content: lines("22.9.0"),
			want:    []want{{SiteNodeVersionFile, 1, "the whole file", "22.9.0", "", ""}},
		},
		{
			name:    "python-version file",
			path:    ".python-version",
			content: lines("3.13.1"),
			want:    []want{{SitePythonVersionFile, 1, "the whole file", "3.13.1", "", ""}},
		},
		{
			name:    "go-version file",
			path:    ".go-version",
			content: lines("1.25.1"),
			want:    []want{{SiteGoVersionFile, 1, "the whole file", "1.25.1", "", ""}},
		},
		{
			name: "tool-versions, three tools and a second version on one line",
			path: ".tool-versions",
			content: lines(
				/* 1 */ "# asdf",
				/* 2 */ "nodejs 20.11.1 18.19.0",
				/* 3 */ "python 3.12.1",
				/* 4 */ "golang 1.25.1",
				/* 5 */ "ruby 3.3.0",
			),
			want: []want{
				{SiteNodeToolVersions, 2, "nodejs", "[20.11.1, 18.19.0]", "", ""},
				{SitePythonToolVersions, 3, "python", "3.12.1", "", ""},
				{SiteGoToolVersions, 4, "golang", "1.25.1", "", ""},
			},
		},
		{
			name: "mise tools table, and nothing outside it",
			path: "mise.toml",
			content: lines(
				/* 1 */ "[tools]",
				/* 2 */ "node = \"20\"",
				/* 3 */ "python = { version = \"3.12\" }",
				/* 4 */ "go = \"1.25\"",
				/* 5 */ "",
				/* 6 */ "[env]",
				/* 7 */ "node = \"14\"",
			),
			want: []want{
				{SiteNodeMise, 2, "[tools] node", "\"20\"", "", ""},
				{SitePythonMise, 3, "[tools] python", "\"3.12\"", "", ""},
				{SiteGoMise, 4, "[tools] go", "\"1.25\"", "", ""},
			},
		},
		{
			name: "package.json carries three different kinds of declaration",
			path: "package.json",
			content: lines(
				/* 1 */ "{",
				/* 2 */ "  \"name\": \"example\",",
				/* 3 */ "  \"packageManager\": \"pnpm@10.28.1\",",
				/* 4 */ "  \"engines\": {",
				/* 5 */ "    \"node\": \">=22\"",
				/* 6 */ "  },",
				/* 7 */ "  \"volta\": {",
				/* 8 */ "    \"node\": \"22.9.0\"",
				/* 9 */ "  }",
				/* 10 */ "}",
			),
			want: []want{
				{SiteNodePackageManager, 3, "packageManager", "pnpm@10.28.1", "pnpm", ""},
				{SiteNodeEngines, 5, "engines.node", ">=22", "", ""},
				{SiteNodeVolta, 8, "volta.node", "22.9.0", "", ""},
			},
		},
		{
			name: "pyproject reads requires-python out of the project table only",
			path: "pyproject.toml",
			content: lines(
				/* 1 */ "[build-system]",
				/* 2 */ "requires-python = \">=3.6\"",
				/* 3 */ "",
				/* 4 */ "[project]",
				/* 5 */ "name = \"example\"",
				/* 6 */ "requires-python = \">=3.10\"",
			),
			want: []want{{SitePythonRequires, 6, "[project] requires-python", "\">=3.10\"", "", ""}},
		},
		{
			name: "setup.cfg reads python_requires out of the options section only",
			path: "setup.cfg",
			content: lines(
				/* 1 */ "[metadata]",
				/* 2 */ "name = example",
				/* 3 */ "",
				/* 4 */ "[options]",
				/* 5 */ "python_requires = >=3.8",
			),
			want: []want{{SitePythonSetupCfg, 5, "[options] python_requires", ">=3.8", "", ""}},
		},
		{
			name: "go.mod carries a language minimum and a toolchain pin, and they are different things",
			path: "go.mod",
			content: lines(
				/* 1 */ "module example.com/x",
				/* 2 */ "",
				/* 3 */ "go 1.25.0",
				/* 4 */ "",
				/* 5 */ "toolchain go1.25.13",
				/* 6 */ "",
				/* 7 */ "require example.com/y v1.2.3 // indirect",
			),
			want: []want{
				{SiteGoModLanguage, 3, "the go directive", "1.25.0", "", ""},
				{SiteGoModToolchain, 5, "the toolchain directive", "go1.25.13", ToolGoToolchain, ""},
			},
		},
		{
			name: "netlify build environment",
			path: "netlify.toml",
			content: lines(
				/* 1 */ "[build.environment]",
				/* 2 */ "NODE_VERSION = \"20\"",
				/* 3 */ "PYTHON_VERSION = \"3.8\"",
				/* 4 */ "GO_VERSION = \"1.19\"",
			),
			want: []want{
				{SiteNodeNetlify, 2, "NODE_VERSION", "\"20\"", "", ""},
				{SitePythonNetlify, 3, "PYTHON_VERSION", "\"3.8\"", "", ""},
				{SiteGoNetlify, 4, "GO_VERSION", "\"1.19\"", "", ""},
			},
		},
		{
			name: "a Dockerfile, including the three things a FROM line says that are not versions",
			path: "docker/Dockerfile.ci",
			content: lines(
				/* 1 */ "# syntax=docker/dockerfile:1",
				/* 2 */ "FROM --platform=linux/amd64 golang:1.25-alpine AS build",
				/* 3 */ "FROM python@sha256:2b1f4c9e AS tools",
				/* 4 */ "FROM node AS web",
				/* 5 */ "FROM ghcr.io/example/node:22.9.0 AS run",
				/* 6 */ "FROM redis:7",
			),
			want: []want{
				{SiteGoDockerImage, 2, "FROM golang", "1.25-alpine", "", ""},
				{SitePythonDockerImage, 3, "FROM python", "sha256:2b1f4c9e", "", ReasonDigest},
				{SiteNodeDockerImage, 4, "FROM node", "node", "", ReasonUntagged},
				{SiteNodeDockerImage, 5, "FROM ghcr.io/example/node", "22.9.0", "", ""},
			},
		},
		{
			name: "a workflow, with a value, a matrix list, an expression and a file reference",
			path: ".github/workflows/ci.yml",
			content: lines(
				/* 1 */ "jobs:",
				/* 2 */ "  build:",
				/* 3 */ "    steps:",
				/* 4 */ "      - uses: actions/setup-node@v4",
				/* 5 */ "        with:",
				/* 6 */ "          node-version: 22.9.0  # the one the image has",
				/* 7 */ "      - uses: actions/setup-python@v5",
				/* 8 */ "        with:",
				/* 9 */ "          python-version:",
				/* 10 */ "            - \"3.12\"",
				/* 11 */ "            - \"3.13\"",
				/* 12 */ "      - uses: actions/setup-go@v5",
				/* 13 */ "        with:",
				/* 14 */ "          go-version: ${{ matrix.go }}",
				/* 15 */ "      - uses: actions/setup-node@v4",
				/* 16 */ "        with:",
				/* 17 */ "          node-version-file: .nvmrc",
			),
			want: []want{
				{SiteNodeWorkflow, 6, "node-version", "22.9.0", "", ""},
				{SitePythonWorkflow, 9, "python-version", "[\"3.12\", \"3.13\"]", "", ""},
				{SiteGoWorkflow, 14, "go-version", "${{ matrix.go }}", "", ""},
				{SiteNodeWorkflow, 17, "node-version-file", ".nvmrc", "", ReasonIndirect},
			},
		},
		{
			name:    "a flow list on one line",
			path:    ".github/workflows/matrix.yaml",
			content: lines("        node-version: [18, 20, 22]"),
			want:    []want{{SiteNodeWorkflow, 1, "node-version", "[18, 20, 22]", "", ""}},
		},
		{
			name:    "a file this app does not recognise declares nothing",
			path:    "src/index.js",
			content: lines("const nodeVersion = '20.11.1';"),
			want:    nil,
		},
		{
			name:    "a package.json that is not JSON at all yields no site",
			path:    "package.json",
			content: lines("{ this is not json"),
			want:    nil,
		},
		{
			name: "a package.json truncated after the declaration still yields it",
			path: "package.json",
			content: lines(
				"{",
				"  \"name\": \"example\",",
				"  \"engines\": { \"node\": \">=22\" },",
				"  \"dependencies\": {",
				"    \"left\": \"1.0.0\","),
			want: []want{{code: SiteNodeEngines, line: 3, locator: "engines.node", value: ">=22"}},
		},
		{
			name:    "a byte-order mark is an encoding marker, not content",
			path:    "package.json",
			content: "\ufeff{ \"engines\": { \"node\": \">=22\" } }\n",
			want:    []want{{code: SiteNodeEngines, line: 1, locator: "engines.node", value: ">=22"}},
		},
		{
			name:    "a trailing comma stops the parser after the declaration, not before it",
			path:    "package.json",
			content: lines("{", "  \"engines\": { \"node\": \">=22\" },", "}"),
			want:    []want{{code: SiteNodeEngines, line: 2, locator: "engines.node", value: ">=22"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := detectSites(tc.path, tc.content)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d site(s), want %d: %+v", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				w := tc.want[i]
				g := got[i]
				if g.Code != w.code || g.Line != w.line || g.Locator != w.locator ||
					g.Value != w.value || g.Tool != w.tool || g.ForcedReason != w.forced {
					t.Errorf("site %d:\n got  %s line %d %q = %q tool=%q forced=%q\n want %s line %d %q = %q tool=%q forced=%q",
						i+1, g.Code, g.Line, g.Locator, g.Value, g.Tool, g.ForcedReason,
						w.code, w.line, w.locator, w.value, w.tool, w.forced)
				}
				if g.Path != NormalisePath(tc.path) {
					t.Errorf("site %d anchored to %q, want %q", i+1, g.Path, tc.path)
				}
			}
		})
	}
}

// Every code the catalogue ships must be reachable from some detector, and
// every code a detector can produce must be in the catalogue. A catalogue row
// with no detector is a promise nothing keeps; a detector with no catalogue row
// produces a row nobody can explain, re-rank or switch off.
func TestAllSiteCodes_MatchTheConventionAndAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, code := range AllSiteCodes {
		if seen[code] {
			t.Errorf("site code %q is listed twice", code)
		}
		seen[code] = true
		if _, known := catalogueConvention[code]; !known {
			t.Errorf("site code %q has no classification", code)
		}
	}
	for code := range catalogueConvention {
		if !seen[code] {
			t.Errorf("the convention classifies %q, which no detector can produce", code)
		}
	}
}

func TestShapeOf(t *testing.T) {
	cases := map[string]FileShape{
		".nvmrc":                             ShapeNvmrc,
		"web/.nvmrc":                         ShapeNvmrc,
		"./.node-version":                    ShapeNodeVersion,
		".python-version":                    ShapePythonVersion,
		".go-version":                        ShapeGoVersion,
		".tool-versions":                     ShapeToolVersions,
		"mise.toml":                          ShapeMise,
		".mise/config.toml":                  ShapeMise,
		"package.json":                       ShapePackageJSON,
		"pyproject.toml":                     ShapePyProject,
		"setup.cfg":                          ShapeSetupCfg,
		"go.mod":                             ShapeGoMod,
		"netlify.toml":                       ShapeNetlify,
		"Dockerfile":                         ShapeDockerfile,
		"docker/Dockerfile.web":              ShapeDockerfile,
		"build/web.Dockerfile":               ShapeDockerfile,
		"Containerfile":                      ShapeDockerfile,
		".github/workflows/ci.yml":           ShapeGitHubWorkflow,
		".github/workflows/nightly.yaml":     ShapeGitHubWorkflow,
		".github/actions/thing/action.yml":   ShapeNone,
		"README.md":                          ShapeNone,
		"src/main.go":                        ShapeNone,
		"docs/node.js":                       ShapeNone,
		"deploy/kubernetes/deployment.yaml":  ShapeNone,
		"node_modules/left-pad/package.json": ShapePackageJSON,
	}
	for path, want := range cases {
		if got := ShapeOf(path); got != want {
			t.Errorf("ShapeOf(%q) = %q, want %q", path, got, want)
		}
	}
}

// node_modules is a shape this app recognises and a directory it never walks
// into. The two facts live in different places, so both are asserted.
func TestSkippedDirectories(t *testing.T) {
	for _, name := range []string{"node_modules", ".git", "vendor", ".venv", "dist"} {
		if !IsSkippedDirectory(name) {
			t.Errorf("%q should be skipped: it holds somebody else's declarations", name)
		}
	}
	for _, name := range []string{"src", "web", "cmd", "packages"} {
		if IsSkippedDirectory(name) {
			t.Errorf("%q should not be skipped", name)
		}
	}
}

// A file that does not parse to the end says so, and the census is what tells
// the reader. This is the other half of the truncation case above: the row is
// reported, AND the file is reported as one this app stopped reading.
func TestDetect_ReportsThatAFileWasOnlyPartlyRead(t *testing.T) {
	cases := []struct {
		name    string
		content string
		partly  bool
		sites   int
	}{
		{"a whole document", "{ \"engines\": { \"node\": \">=22\" } }\n", false, 1},
		{"a document with a byte-order mark", "\ufeff{ \"engines\": { \"node\": \">=22\" } }\n", false, 1},
		{"a truncated document", "{\n  \"engines\": { \"node\": \">=22\" },\n  \"dependencies\": {\n", true, 1},
		{"a trailing comma", "{\n  \"engines\": { \"node\": \">=22\" },\n}\n", true, 1},
		{"a document that is not JSON at all", "{ this is not json\n", true, 0},
		{"two documents in one file", "{ \"engines\": { \"node\": \">=22\" } }\n{}\n", true, 1},
		{"a document that is not an object", "[1, 2, 3]\n", false, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Detect(InputFile{Path: "package.json", Content: tc.content})
			if got.PartlyRead != tc.partly {
				t.Errorf("PartlyRead = %v, want %v", got.PartlyRead, tc.partly)
			}
			if len(got.Sites) != tc.sites {
				t.Errorf("got %d site(s), want %d: %+v", len(got.Sites), tc.sites, got.Sites)
			}
		})
	}
}
