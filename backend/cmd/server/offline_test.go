package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The offline claim, checked rather than asserted.
//
// The README, the landing page and the explainer all say this program makes no
// request to any network: no registry lookup, no call home, no update check.
// That is the kind of claim that is true on the day it is written and stops
// being true the first time somebody adds a convenience, so it is checked here
// against the shipped source rather than left as a sentence.
//
// What is allowed: this package serves an HTTP listener on localhost, so
// net/http appears here and in backend/api. What is not allowed anywhere is a
// call that OPENS a connection to somewhere else.
var outboundCalls = []*regexp.Regexp{
	regexp.MustCompile(`\bhttp\.Get\(`),
	regexp.MustCompile(`\bhttp\.Post\(`),
	regexp.MustCompile(`\bhttp\.Head\(`),
	regexp.MustCompile(`\bhttp\.PostForm\(`),
	regexp.MustCompile(`\bhttp\.NewRequest\(`),
	regexp.MustCompile(`\bhttp\.DefaultClient\b`),
	regexp.MustCompile(`\bhttp\.Client\{`),
	regexp.MustCompile(`\bnet\.Dial\b`),
	regexp.MustCompile(`\bnet\.LookupHost\b`),
	regexp.MustCompile(`\bexec\.Command\(`),
}

// The packages a request could be made from at all. A shipped file that
// imports one of these without using it is not a problem; a file that calls out
// through one is.
var outboundImports = []string{
	`"net/url"`,
	`"os/exec"`,
}

func TestNothingShippedOpensAnOutboundConnection(t *testing.T) {
	root := moduleRoot(t)

	// The scanner says something true before its silence is read as a verdict:
	// it is shown a planted call first.
	planted := "func f() { resp, err := http.Get(\"https://registry.example\") ; _ = resp ; _ = err }"
	caught := false
	for _, rx := range outboundCalls {
		if rx.MatchString(planted) {
			caught = true
		}
	}
	if !caught {
		t.Fatal("the outbound-call scanner did not see a planted http.Get, so its silence means nothing")
	}
	t.Log("scanner self-test: a planted http.Get was seen")

	var hits []string
	scanned := 0
	err := filepath.WalkDir(filepath.Join(root, "backend"), func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		raw, readErr := os.ReadFile(p) //nolint:gosec // a path from this module's own tree
		if readErr != nil {
			return readErr
		}
		scanned++
		src := stripLineComments(string(raw))
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			rel = p
		}
		for _, rx := range outboundCalls {
			if loc := rx.FindString(src); loc != "" {
				hits = append(hits, rel+": "+loc)
			}
		}
		for _, imp := range outboundImports {
			if strings.Contains(src, imp) {
				hits = append(hits, rel+" imports "+imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk backend/: %v", err)
	}
	if scanned == 0 {
		t.Fatal("no shipped Go file was scanned, so this check proves nothing")
	}
	t.Logf("scanned %d shipped Go file(s) under backend/", scanned)
	for _, h := range hits {
		t.Errorf("this program claims to make no request to any network, and %s", h)
	}
}

// stripLineComments removes // comments so that prose describing a call is not
// read as the call. This file's own comments name http.Get on purpose.
func stripLineComments(src string) string {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// moduleRoot is the directory holding go.mod, found by walking up from this
// package rather than hard-coded, so moving the package does not silently make
// the scan read nothing.
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	for i := 0; i < 8; i++ {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatal("no go.mod above this package, so there is no tree to scan")
	return ""
}
