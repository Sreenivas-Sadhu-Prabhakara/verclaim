package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// SampleReferencePrefix marks a saved census as made up.
//
// db/seed/demo.sql gives every census it inserts this prefix, and the
// interface shows a SAMPLE marker on any census whose reference carries it.
// That only means anything while both directions hold: a made-up census must
// always carry it, and a real one must never be able to. CensusInput.Validate
// enforces the second half, so nobody can save a census of their own
// repository that the interface would then label as fiction. The first half is
// checked against the live demo seed by scripts/verify.sh.
//
// The Flutter side declares the same string in app/lib/domain/models.dart, and
// the gate fails if the two disagree.
const SampleReferencePrefix = "DEMO-"

// Input limits. They restate the column CHECKs, so a rejection names the field
// instead of arriving as a driver error.
const (
	MaxReferenceChars = 40
	MaxTitleChars     = 120
	MaxRootLabelChars = 200
)

// CensusInput is a census somebody asked to keep: which repository, under what
// reference, taken on what date, over what bundle.
type CensusInput struct {
	Reference string
	Title     string
	RootLabel string
	TakenOn   Date
	Bundle    string
}

// Validate checks a save request against the same rules the column constraints
// enforce, plus the two cross-field rules no column constraint can express.
func (in CensusInput) Validate() FieldErrors {
	errs := FieldErrors{}

	ref := strings.TrimSpace(in.Reference)
	switch {
	case ref == "":
		errs.Add("reference", "a reference is needed so the census can be found again")
	case utf8.RuneCountInString(ref) > MaxReferenceChars:
		errs.Add("reference", "the reference must be 40 characters or fewer")
	case strings.HasPrefix(strings.ToUpper(ref), SampleReferencePrefix):
		// The interface labels a census whose reference starts with the marker
		// as sample data. A real census must not be able to wear that label,
		// or the marker stops meaning anything in either direction.
		errs.Add("reference", "a reference starting with "+SampleReferencePrefix+
			" is reserved for the sample censuses, which are made up")
	}

	if n := utf8.RuneCountInString(strings.TrimSpace(in.Title)); n < 1 || n > MaxTitleChars {
		errs.Add("title", "the title must be between 1 and 120 characters")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(in.RootLabel)); n < 1 || n > MaxRootLabelChars {
		errs.Add("rootLabel", "the name of what was read must be between 1 and 200 characters")
	}
	if in.TakenOn.IsZero() {
		errs.Add("takenOn", "the date the census was taken is needed")
	}
	if strings.TrimSpace(in.Bundle) == "" {
		errs.Add("bundle", "there is nothing to take a census of")
	} else if utf8.RuneCountInString(in.Bundle) > MaxBundleChars {
		errs.Add("bundle", fmt.Sprintf(
			"this app does not save a bundle longer than %d characters", MaxBundleChars))
	}
	return errs
}

// SavedCensus is a census that was kept: the bundle it was produced from, and
// the rows that were produced.
type SavedCensus struct {
	ID                 int64
	Reference          string
	Title              string
	RootLabel          string
	TakenOn            Date
	Bundle             string
	FileCount          int
	RowCount           int
	ContradictionCount int
	DriftCount         int
	UndecidedCount     int
	Provenance         Source
	Rows               []Row
}

// IsSample reports whether this census is one of the made-up ones.
func (s SavedCensus) IsSample() bool {
	return strings.HasPrefix(strings.ToUpper(s.Reference), SampleReferencePrefix)
}
