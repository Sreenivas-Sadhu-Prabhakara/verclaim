package domain

import (
	"strings"
	"testing"
)

// The bundle format is what `head` prints for more than one file, so a reader
// can produce one with a command they already have. These tests hold it to
// that: the exact bytes head writes have to come back as the files head was
// given.
func TestParseBundle(t *testing.T) {
	text := "==> .nvmrc <==\n22.9.0\n\n==> go.mod <==\nmodule example.com/x\n\ngo 1.25.0\n"
	files, err := ParseBundle(text)
	if err != nil {
		t.Fatalf("ParseBundle: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d file(s), want 2: %+v", len(files), files)
	}
	if files[0].Path != ".nvmrc" || files[0].Content != "22.9.0" {
		t.Errorf("first file = %q / %q", files[0].Path, files[0].Content)
	}
	if files[1].Path != "go.mod" {
		t.Errorf("second file = %q", files[1].Path)
	}
	if !strings.Contains(files[1].Content, "go 1.25.0") {
		t.Errorf("the second file lost its content: %q", files[1].Content)
	}
}

// head writes ./-prefixed paths when it is fed by find, and a row anchored to
// "./.nvmrc" and one anchored to ".nvmrc" would not collapse.
func TestParseBundle_NormalisesPaths(t *testing.T) {
	files, err := ParseBundle("==> ./web/.nvmrc <==\n20\n")
	if err != nil {
		t.Fatalf("ParseBundle: %v", err)
	}
	if files[0].Path != "web/.nvmrc" {
		t.Errorf("path = %q, want %q", files[0].Path, "web/.nvmrc")
	}
}

// Text with no marker is not one nameless file: a row anchored to a path
// nobody wrote is a row nobody can act on.
func TestParseBundle_RefusesTextWithNoMarker(t *testing.T) {
	if _, err := ParseBundle("22.9.0\n"); err == nil {
		t.Errorf("text with no marker was accepted as a bundle")
	}
	if _, err := ParseBundle("   \n"); err == nil {
		t.Errorf("empty text was accepted as a bundle")
	}
}

func TestFormatBundle_RoundTrips(t *testing.T) {
	want := []InputFile{
		{Path: ".nvmrc", Content: "22.9.0\n"},
		{Path: "a/go.mod", Content: "module a\n\ngo 1.25.0\n"},
	}
	got, err := ParseBundle(FormatBundle(want))
	if err != nil {
		t.Fatalf("ParseBundle: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d file(s), want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Path != want[i].Path {
			t.Errorf("file %d path = %q, want %q", i, got[i].Path, want[i].Path)
		}
		if strings.TrimRight(got[i].Content, "\n") != strings.TrimRight(want[i].Content, "\n") {
			t.Errorf("file %d content = %q, want %q", i, got[i].Content, want[i].Content)
		}
	}
}

func TestValidateBundle(t *testing.T) {
	if errs := ValidateBundle(""); errs.OK() {
		t.Errorf("an empty bundle was accepted")
	}
	if errs := ValidateBundle(strings.Repeat("a", MaxBundleChars+1)); errs.OK() {
		t.Errorf("a bundle over the limit was accepted")
	}
	if errs := ValidateBundle("==> .nvmrc <==\n20\n"); !errs.OK() {
		t.Errorf("a usable bundle was rejected: %v", errs)
	}
}

func TestCensusInputValidate(t *testing.T) {
	good := CensusInput{
		Reference: "REPO-2026-01",
		Title:     "the web repository",
		RootLabel: "example/web",
		TakenOn:   mustDate(t, "2026-01-12"),
		Bundle:    "==> .nvmrc <==\n20\n",
	}
	if errs := good.Validate(); !errs.OK() {
		t.Errorf("a usable input was rejected: %v", errs)
	}

	cases := []struct {
		name  string
		edit  func(*CensusInput)
		field string
	}{
		{"no reference", func(in *CensusInput) { in.Reference = "  " }, "reference"},
		{"the sample marker is reserved", func(in *CensusInput) { in.Reference = "DEMO-0001" }, "reference"},
		{"the sample marker in lower case too", func(in *CensusInput) { in.Reference = "demo-0001" }, "reference"},
		{"a reference over the limit", func(in *CensusInput) { in.Reference = strings.Repeat("x", 41) }, "reference"},
		{"no title", func(in *CensusInput) { in.Title = "" }, "title"},
		{"no root label", func(in *CensusInput) { in.RootLabel = "" }, "rootLabel"},
		{"no date", func(in *CensusInput) { in.TakenOn = Date{} }, "takenOn"},
		{"no bundle", func(in *CensusInput) { in.Bundle = "" }, "bundle"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := good
			tc.edit(&in)
			errs := in.Validate()
			if _, named := errs[tc.field]; !named {
				t.Errorf("got %v, want a message on %q", errs, tc.field)
			}
		})
	}
}

// The marker has to hold in both directions or it means nothing: a made-up
// census always carries it, and a real one can never be given it.
func TestSampleReferencePrefix(t *testing.T) {
	saved := SavedCensus{Reference: "DEMO-0001"}
	if !saved.IsSample() {
		t.Errorf("a DEMO- census is not marked as a sample")
	}
	if (SavedCensus{Reference: "REPO-1"}).IsSample() {
		t.Errorf("a real census was marked as a sample")
	}
}

func TestSiteUpdateValidate(t *testing.T) {
	good := SiteUpdate{
		Ecosystem:  EcosystemNode,
		Kind:       KindDevPin,
		Title:      "the .nvmrc file",
		Locator:    "the whole file",
		LeavesOpen: "it says nothing about CI",
		AnchorRank: 10,
	}
	if errs := good.Validate(); !errs.OK() {
		t.Errorf("a usable edit was rejected: %v", errs)
	}
	cases := []struct {
		name  string
		edit  func(*SiteUpdate)
		field string
	}{
		{"an ecosystem this app does not know", func(u *SiteUpdate) { u.Ecosystem = "rust" }, "ecosystem"},
		{"a kind this app does not know", func(u *SiteUpdate) { u.Kind = "guess" }, "kind"},
		{"no title", func(u *SiteUpdate) { u.Title = " " }, "title"},
		{"no locator", func(u *SiteUpdate) { u.Locator = "" }, "locator"},
		{"nothing left open", func(u *SiteUpdate) { u.LeavesOpen = "" }, "leavesOpen"},
		{"rank zero", func(u *SiteUpdate) { u.AnchorRank = 0 }, "anchorRank"},
		{"rank over the top", func(u *SiteUpdate) { u.AnchorRank = MaxAnchorRank + 1 }, "anchorRank"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := good
			tc.edit(&u)
			errs := u.Validate()
			if _, named := errs[tc.field]; !named {
				t.Errorf("got %v, want a message on %q", errs, tc.field)
			}
		})
	}
}

// Character counts, not byte counts: the column constraints use SQL length(),
// which counts characters.
func TestSiteUpdateValidate_CountsCharactersNotBytes(t *testing.T) {
	u := SiteUpdate{
		Ecosystem:  EcosystemGo,
		Kind:       KindBuildFact,
		Title:      strings.Repeat("é", MaxSiteTitleChars),
		Locator:    "x",
		LeavesOpen: "x",
		AnchorRank: 1,
	}
	if errs := u.Validate(); !errs.OK() {
		t.Errorf("a title of exactly %d characters was rejected: %v", MaxSiteTitleChars, errs)
	}
}

func TestValidateSettingValue(t *testing.T) {
	if errs := ValidateSettingValue(SettingMaxRows, 0); errs.OK() {
		t.Errorf("zero was accepted")
	}
	if errs := ValidateSettingValue(SettingMaxFileBytes, MaxBundleChars+1); errs.OK() {
		t.Errorf("a read limit larger than the bundle this app accepts was allowed")
	}
	if errs := ValidateSettingValue(SettingExcerptChars, 120); !errs.OK() {
		t.Errorf("the shipped default was rejected: %v", errs)
	}
}

func TestFieldErrors(t *testing.T) {
	errs := FieldErrors{}
	if !errs.OK() || errs.Err() != nil {
		t.Errorf("an empty FieldErrors is not OK")
	}
	errs.Add("a", "first")
	errs.Add("a", "second")
	errs.Add("b", "other")
	if errs["a"] != "first" {
		t.Errorf("a later message masked an earlier one")
	}
	if got := errs.Error(); got != "a: first; b: other" {
		t.Errorf("Error() = %q", got)
	}
}
