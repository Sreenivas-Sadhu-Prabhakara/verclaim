package api

import (
	"context"
	"sort"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
)

// fakeStore is an in-memory domain.Store. The handler tests run against it, so
// they need no database at all: that is what declaring the interface in the
// domain buys. The SQLite implementation is tested separately, against a real
// file.
type fakeStore struct {
	sites     map[string]domain.Site
	settings  map[string]domain.Setting
	censuses  map[int64]domain.SavedCensus
	nextID    int64
	byRefence map[string]int64

	// failWith, when set, is returned by every method, so the handlers' 500
	// path can be exercised.
	failWith error
}

var _ domain.Store = (*fakeStore)(nil)

func newFakeStore() *fakeStore {
	f := &fakeStore{
		sites:     map[string]domain.Site{},
		settings:  map[string]domain.Setting{},
		censuses:  map[int64]domain.SavedCensus{},
		byRefence: map[string]int64{},
		nextID:    1,
	}
	// The same classification db/seed/reference.sql ships, so the handler tests
	// and the seed cannot disagree about what a fresh install looks like.
	for _, s := range []domain.Site{
		{ID: 1, Code: domain.SiteNodeNvmrc, Ecosystem: domain.EcosystemNode, Kind: domain.KindDevPin,
			Title: "The .nvmrc file", Locator: "the whole file",
			LeavesOpen: "It says nothing about what any CI job runs.",
			AnchorRank: 10, Active: true, Source: domain.SourceSeed},
		{ID: 2, Code: domain.SiteNodeEngines, Ecosystem: domain.EcosystemNode, Kind: domain.KindConsumerClaim,
			Title: "The engines.node range in package.json", Locator: "engines.node",
			LeavesOpen: "It says nothing about whether anything tested the oldest version in the range.",
			AnchorRank: 50, Active: true, Source: domain.SourceSeed},
		{ID: 3, Code: domain.SiteGoModLanguage, Ecosystem: domain.EcosystemGo, Kind: domain.KindLanguageMinimum,
			Title: "The go directive in go.mod", Locator: "the go directive",
			LeavesOpen: "It is not the toolchain that will be used.",
			AnchorRank: 50, Active: true, Source: domain.SourceSeed},
		{ID: 4, Code: domain.SiteNodeNetlify, Ecosystem: domain.EcosystemNode, Kind: domain.KindBuildFact,
			Title: "NODE_VERSION in netlify.toml", Locator: "NODE_VERSION",
			LeavesOpen: "A value set in the provider's dashboard overrides it.",
			AnchorRank: 34, Active: false, Source: domain.SourceUser},
	} {
		f.sites[s.Code] = s
	}
	for _, s := range []domain.Setting{
		{ID: 1, Key: domain.SettingMaxRows, Label: "Most rows one census carries", Unit: "rows",
			ValueInt: 500, Source: domain.SourceSeed},
		{ID: 2, Key: domain.SettingExcerptChars, Label: "Characters of a declaration quoted back",
			Unit: "characters", ValueInt: 120, Source: domain.SourceSeed},
	} {
		f.settings[s.Key] = s
	}
	return f
}

func (f *fakeStore) ListSites(_ context.Context, _ int64, includeRetired bool) ([]domain.Site, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.Site{}
	for _, s := range f.sites {
		if s.Active || includeRetired {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (f *fakeStore) GetSite(_ context.Context, _ int64, code string) (domain.Site, error) {
	if f.failWith != nil {
		return domain.Site{}, f.failWith
	}
	s, ok := f.sites[code]
	if !ok {
		return domain.Site{}, domain.ErrNotFound
	}
	return s, nil
}

func (f *fakeStore) UpdateSite(_ context.Context, _ int64, code string, in domain.SiteUpdate) (domain.Site, error) {
	if f.failWith != nil {
		return domain.Site{}, f.failWith
	}
	s, ok := f.sites[code]
	if !ok {
		return domain.Site{}, domain.ErrNotFound
	}
	s.Ecosystem = in.Ecosystem
	s.Kind = in.Kind
	s.Title = in.Title
	s.Locator = in.Locator
	s.LeavesOpen = in.LeavesOpen
	s.AnchorRank = in.AnchorRank
	s.Source = domain.SourceUser
	f.sites[code] = s
	return s, nil
}

func (f *fakeStore) SetSiteActive(_ context.Context, _ int64, code string, active bool) (domain.Site, error) {
	if f.failWith != nil {
		return domain.Site{}, f.failWith
	}
	s, ok := f.sites[code]
	if !ok {
		return domain.Site{}, domain.ErrNotFound
	}
	s.Active = active
	s.Source = domain.SourceUser
	f.sites[code] = s
	return s, nil
}

func (f *fakeStore) ListSettings(_ context.Context, _ int64) ([]domain.Setting, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.Setting{}
	for _, s := range f.settings {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (f *fakeStore) UpdateSetting(_ context.Context, _ int64, key string, valueInt int64) (domain.Setting, error) {
	if f.failWith != nil {
		return domain.Setting{}, f.failWith
	}
	s, ok := f.settings[key]
	if !ok {
		return domain.Setting{}, domain.ErrNotFound
	}
	s.ValueInt = valueInt
	s.Source = domain.SourceUser
	f.settings[key] = s
	return s, nil
}

func (f *fakeStore) ListCensuses(_ context.Context, _ int64, limit int) ([]domain.SavedCensus, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := []domain.SavedCensus{}
	for _, c := range f.censuses {
		summary := c
		summary.Rows = nil
		out = append(out, summary)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeStore) GetCensus(_ context.Context, _ int64, id int64) (domain.SavedCensus, error) {
	if f.failWith != nil {
		return domain.SavedCensus{}, f.failWith
	}
	c, ok := f.censuses[id]
	if !ok {
		return domain.SavedCensus{}, domain.ErrNotFound
	}
	return c, nil
}

func (f *fakeStore) CreateCensus(_ context.Context, _ int64, in domain.CensusInput, census domain.Census) (domain.SavedCensus, error) {
	if f.failWith != nil {
		return domain.SavedCensus{}, f.failWith
	}
	if _, taken := f.byRefence[in.Reference]; taken {
		return domain.SavedCensus{}, domain.ErrDuplicate
	}
	id := f.nextID
	f.nextID++
	saved := domain.SavedCensus{
		ID:                 id,
		Reference:          in.Reference,
		Title:              in.Title,
		RootLabel:          in.RootLabel,
		TakenOn:            in.TakenOn,
		Bundle:             in.Bundle,
		FileCount:          census.FilesRead,
		RowCount:           census.Count(),
		ContradictionCount: census.CountAt(domain.SevContradiction),
		DriftCount:         census.CountAt(domain.SevDrift),
		UndecidedCount:     census.CountAt(domain.SevUndecided),
		Provenance:         domain.SourceUser,
		Rows:               census.Rows,
	}
	f.censuses[id] = saved
	f.byRefence[in.Reference] = id
	return saved, nil
}
