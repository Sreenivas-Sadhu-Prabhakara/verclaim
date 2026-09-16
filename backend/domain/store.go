package domain

import "context"

// Store is everything this app needs from persistence, declared here and
// implemented in backend/store. The dependency points inward: this package
// never sees the implementation, so the detectors, the version grammar and the
// census above this line can be tested with no database at all.
//
// Every method takes a context and a profile id first. The profile id is
// always passed, even though one person runs this on one machine, because
// every query filters on it and every foreign key is composite on it -- a
// single-column reference to a parent row does not enforce tenancy, and a
// schema that can be wrong about whose data it returned is a schema worth not
// having.
//
// A row belonging to another profile comes back as ErrNotFound, never as a
// permission error: the caller must not be able to tell the two apart.
//
// Any write through this interface sets the row's source to 'user' and leaves
// it there. There is no method that sets a row back to 'seed'.
type Store interface {
	// ListSites returns the catalogue, ordered by code. Retired entries are
	// included only when includeRetired is true.
	ListSites(ctx context.Context, profileID int64, includeRetired bool) ([]Site, error)

	// GetSite returns one catalogue entry by its code, retired or not.
	GetSite(ctx context.Context, profileID int64, code string) (Site, error)

	// UpdateSite replaces the editable fields of one catalogue entry and marks
	// the row as the user's, permanently.
	UpdateSite(ctx context.Context, profileID int64, code string, in SiteUpdate) (Site, error)

	// SetSiteActive retires or restores one catalogue entry and marks the row
	// as the user's. Retiring is how an entry is taken out of use: deleting it
	// would only invite the next reference seed to put it back.
	SetSiteActive(ctx context.Context, profileID int64, code string, active bool) (Site, error)

	// ListSettings returns the census's operational settings, ordered by key.
	ListSettings(ctx context.Context, profileID int64) ([]Setting, error)

	// UpdateSetting replaces one setting's value and marks the row as the
	// user's.
	UpdateSetting(ctx context.Context, profileID int64, key string, valueInt int64) (Setting, error)

	// ListCensuses returns saved censuses, newest first, without their rows.
	ListCensuses(ctx context.Context, profileID int64, limit int) ([]SavedCensus, error)

	// GetCensus returns one saved census with its rows.
	GetCensus(ctx context.Context, profileID int64, id int64) (SavedCensus, error)

	// CreateCensus saves a census together with the rows it was produced with.
	// The rows are passed in rather than recomputed here: a saved census is a
	// snapshot of what the catalogue said on the day, and recomputing it on
	// read would let an edit to a catalogue entry silently rewrite a census
	// somebody has already acted on.
	CreateCensus(ctx context.Context, profileID int64, in CensusInput, census Census) (SavedCensus, error)
}

// DefaultProfileID is the profile a single-machine install uses. Migration
// 0001 creates it.
const DefaultProfileID int64 = 1
