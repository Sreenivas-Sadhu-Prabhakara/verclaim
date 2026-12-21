package api

import (
	"strings"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
)

// The shapes that cross the HTTP boundary.
//
// They are separate types from the domain's on purpose: a JSON field name is a
// promise to whoever wrote a client, and it must not change because somebody
// renamed a Go field. Every response carries the provenance of anything
// reference-seeded, because the interface has to be able to show which values
// are still the shipped defaults.

type healthResponse struct {
	Status string `json:"status"`
	Sites  int    `json:"sites"`
}

// --- the catalogue ----------------------------------------------------------

type siteDTO struct {
	Code       string `json:"code"`
	Ecosystem  string `json:"ecosystem"`
	Kind       string `json:"kind"`
	KindLabel  string `json:"kindLabel"`
	Class      string `json:"class"`
	Title      string `json:"title"`
	Locator    string `json:"locator"`
	LeavesOpen string `json:"leavesOpen"`
	AnchorRank int    `json:"anchorRank"`
	Active     bool   `json:"active"`
	// Source is "seed" while the row is still exactly as this app shipped it,
	// and "user" from the first write onwards. The interface renders it, so a
	// reader can tell their own judgement from one that arrived in the box.
	Source string `json:"source"`
	// Recognised is false when the stored ecosystem or kind is not one this
	// app knows. It is reported rather than corrected.
	Recognised bool `json:"recognised"`
}

func siteToDTO(s domain.Site) siteDTO {
	return siteDTO{
		Code:       s.Code,
		Ecosystem:  string(s.Ecosystem),
		Kind:       string(s.Kind),
		KindLabel:  s.Kind.Label(),
		Class:      string(s.Class()),
		Title:      s.Title,
		Locator:    s.Locator,
		LeavesOpen: s.LeavesOpen,
		AnchorRank: s.AnchorRank,
		Active:     s.Active,
		Source:     string(s.Source),
		Recognised: s.Ecosystem.Known() && s.Kind.Known(),
	}
}

func sitesToDTO(sites []domain.Site) []siteDTO {
	out := make([]siteDTO, 0, len(sites))
	for _, s := range sites {
		out = append(out, siteToDTO(s))
	}
	return out
}

type sitesResponse struct {
	Sites []siteDTO `json:"sites"`
}

type siteResponse struct {
	Site siteDTO `json:"site"`
}

// siteUpdateRequest is the body of PUT /api/sites/{code}. Every field is a
// pointer so that a missing field is told apart from a zero one: a request that
// forgot anchorRank must be rejected, not silently given rank zero.
type siteUpdateRequest struct {
	Ecosystem  *string `json:"ecosystem"`
	Kind       *string `json:"kind"`
	Title      *string `json:"title"`
	Locator    *string `json:"locator"`
	LeavesOpen *string `json:"leavesOpen"`
	AnchorRank *int    `json:"anchorRank"`
}

func (r siteUpdateRequest) toDomain() (domain.SiteUpdate, domain.FieldErrors) {
	errs := domain.FieldErrors{}
	if r.Ecosystem == nil {
		errs.Add("ecosystem", "this field is required")
	}
	if r.Kind == nil {
		errs.Add("kind", "this field is required")
	}
	if r.Title == nil {
		errs.Add("title", "this field is required")
	}
	if r.Locator == nil {
		errs.Add("locator", "this field is required")
	}
	if r.LeavesOpen == nil {
		errs.Add("leavesOpen", "this field is required")
	}
	if r.AnchorRank == nil {
		errs.Add("anchorRank", "this field is required")
	}
	if !errs.OK() {
		return domain.SiteUpdate{}, errs
	}
	return domain.SiteUpdate{
		Ecosystem:  domain.Ecosystem(strings.TrimSpace(*r.Ecosystem)),
		Kind:       domain.Kind(strings.TrimSpace(*r.Kind)),
		Title:      strings.TrimSpace(*r.Title),
		Locator:    strings.TrimSpace(*r.Locator),
		LeavesOpen: strings.TrimSpace(*r.LeavesOpen),
		AnchorRank: *r.AnchorRank,
	}, errs
}

type siteActiveRequest struct {
	Active *bool `json:"active"`
}

// --- settings ---------------------------------------------------------------

type settingDTO struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Unit     string `json:"unit"`
	ValueInt int64  `json:"valueInt"`
	Source   string `json:"source"`
}

func settingToDTO(s domain.Setting) settingDTO {
	return settingDTO{
		Key:      s.Key,
		Label:    s.Label,
		Unit:     s.Unit,
		ValueInt: s.ValueInt,
		Source:   string(s.Source),
	}
}

func settingsToDTO(settings []domain.Setting) []settingDTO {
	out := make([]settingDTO, 0, len(settings))
	for _, s := range settings {
		out = append(out, settingToDTO(s))
	}
	return out
}

type settingsResponse struct {
	Settings []settingDTO `json:"settings"`
}

type settingResponse struct {
	Setting settingDTO `json:"setting"`
}

type settingUpdateRequest struct {
	ValueInt *int64 `json:"valueInt"`
}

// --- the census -------------------------------------------------------------

type occurrenceDTO struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Locator string `json:"locator"`
}

type rowDTO struct {
	RowNo           int             `json:"rowNo"`
	SiteCode        string          `json:"siteCode"`
	Ecosystem       string          `json:"ecosystem"`
	Kind            string          `json:"kind"`
	KindLabel       string          `json:"kindLabel"`
	Tool            string          `json:"tool"`
	Group           string          `json:"group"`
	RawValue        string          `json:"rawValue"`
	Normalised      string          `json:"normalised"`
	Severity        int             `json:"severity"`
	SeverityLabel   string          `json:"severityLabel"`
	Relation        string          `json:"relation"`
	RelationLabel   string          `json:"relationLabel"`
	UndecidedReason string          `json:"undecidedReason"`
	UndecidedLabel  string          `json:"undecidedLabel"`
	FileCount       int             `json:"fileCount"`
	SiteTitle       string          `json:"siteTitle"`
	LeavesOpen      string          `json:"leavesOpen"`
	Note            string          `json:"note"`
	Occurrences     []occurrenceDTO `json:"occurrences"`
}

func rowToDTO(r domain.Row) rowDTO {
	occ := make([]occurrenceDTO, 0, len(r.Occurrences))
	for _, o := range r.Occurrences {
		occ = append(occ, occurrenceDTO{Path: o.Path, Line: o.Line, Locator: o.Locator})
	}
	out := rowDTO{
		RowNo:         r.RowNo,
		SiteCode:      r.SiteCode,
		Ecosystem:     string(r.Ecosystem),
		Kind:          string(r.Kind),
		KindLabel:     r.Kind.Label(),
		Tool:          r.Tool,
		Group:         r.Group,
		RawValue:      r.RawValue,
		Normalised:    r.Normalised,
		Severity:      int(r.Severity),
		SeverityLabel: r.Severity.Label(),
		Relation:      string(r.Relation),
		RelationLabel: r.Relation.Label(),
		FileCount:     r.FileCount,
		SiteTitle:     r.SiteTitle,
		LeavesOpen:    r.LeavesOpen,
		Note:          r.Note,
		Occurrences:   occ,
	}
	if r.UndecidedReason != "" {
		out.UndecidedReason = string(r.UndecidedReason)
		out.UndecidedLabel = r.UndecidedReason.Label()
	}
	return out
}

func rowsToDTO(rows []domain.Row) []rowDTO {
	out := make([]rowDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToDTO(r))
	}
	return out
}

type coverageDTO struct {
	Ecosystem      string `json:"ecosystem"`
	BuildFactSites int    `json:"buildFactSites"`
	Inside         int    `json:"inside"`
	FloorCount     int    `json:"floorCount"`
	FloorText      string `json:"floorText"`
	Text           string `json:"text"`
}

type anchorDTO struct {
	Group      string `json:"group"`
	Ecosystem  string `json:"ecosystem"`
	SiteCode   string `json:"siteCode"`
	Normalised string `json:"normalised"`
	Kind       string `json:"kind"`
	Path       string `json:"path"`
	Line       int    `json:"line"`
}

type reasonCountDTO struct {
	Reason string `json:"reason"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
}

type censusDTO struct {
	RootLabel                  string           `json:"rootLabel"`
	FilesOffered               int              `json:"filesOffered"`
	FilesRead                  int              `json:"filesRead"`
	FilesTooLarge              []string         `json:"filesTooLarge"`
	FilesPartlyRead            []string         `json:"filesPartlyRead"`
	FilesBeyondLimit           int              `json:"filesBeyondLimit"`
	SitesFound                 int              `json:"sitesFound"`
	SitesWithoutCatalogueEntry int              `json:"sitesWithoutCatalogueEntry"`
	SitesConsidered            int              `json:"sitesConsidered"`
	RowCount                   int              `json:"rowCount"`
	ContradictionCount         int              `json:"contradictionCount"`
	DriftCount                 int              `json:"driftCount"`
	UndecidedCount             int              `json:"undecidedCount"`
	AgreedCount                int              `json:"agreedCount"`
	NothingDeclared            bool             `json:"nothingDeclared"`
	Truncated                  bool             `json:"truncated"`
	TruncatedAt                int              `json:"truncatedAt"`
	SeveritySummary            string           `json:"severitySummary"`
	Rows                       []rowDTO         `json:"rows"`
	Coverage                   []coverageDTO    `json:"coverage"`
	Anchors                    []anchorDTO      `json:"anchors"`
	UndecidedReasons           []reasonCountDTO `json:"undecidedReasons"`
	Text                       string           `json:"text"`
}

func censusToDTO(c domain.Census) censusDTO {
	tooLarge := c.FilesTooLarge
	if tooLarge == nil {
		tooLarge = []string{}
	}
	partlyRead := c.FilesPartlyRead
	if partlyRead == nil {
		partlyRead = []string{}
	}
	coverage := make([]coverageDTO, 0, len(c.Coverage))
	for _, cov := range c.Coverage {
		coverage = append(coverage, coverageDTO{
			Ecosystem:      string(cov.Ecosystem),
			BuildFactSites: cov.BuildFactSites,
			Inside:         cov.Inside,
			FloorCount:     cov.FloorCount,
			FloorText:      cov.FloorText,
			Text:           cov.Text,
		})
	}
	anchors := make([]anchorDTO, 0, len(c.Anchors))
	for _, a := range c.Anchors {
		anchors = append(anchors, anchorDTO{
			Group:      a.Group,
			Ecosystem:  string(a.Ecosystem),
			SiteCode:   a.SiteCode,
			Normalised: a.Normalised,
			Kind:       string(a.Kind),
			Path:       a.At.Path,
			Line:       a.At.Line,
		})
	}
	reasons := make([]reasonCountDTO, 0, len(c.UndecidedReasons))
	for _, r := range c.UndecidedReasons {
		reasons = append(reasons, reasonCountDTO{
			Reason: string(r.Reason),
			Label:  r.Reason.Label(),
			Count:  r.Count,
		})
	}
	return censusDTO{
		RootLabel:                  c.RootLabel,
		FilesOffered:               c.FilesOffered,
		FilesRead:                  c.FilesRead,
		FilesTooLarge:              tooLarge,
		FilesPartlyRead:            partlyRead,
		FilesBeyondLimit:           c.FilesBeyondLimit,
		SitesFound:                 c.SitesFound,
		SitesWithoutCatalogueEntry: c.SitesWithoutCatalogueEntry,
		SitesConsidered:            c.SitesConsidered,
		RowCount:                   c.Count(),
		ContradictionCount:         c.CountAt(domain.SevContradiction),
		DriftCount:                 c.CountAt(domain.SevDrift),
		UndecidedCount:             c.CountAt(domain.SevUndecided),
		AgreedCount:                c.CountAt(domain.SevAgreed),
		NothingDeclared:            c.NothingDeclared(),
		Truncated:                  c.Truncated,
		TruncatedAt:                c.TruncatedAt,
		SeveritySummary:            c.SeveritySummary(),
		Rows:                       rowsToDTO(c.Rows),
		Coverage:                   coverage,
		Anchors:                    anchors,
		UndecidedReasons:           reasons,
		Text:                       c.Text(domain.TextOptions{Verbose: true}),
	}
}

type censusRequest struct {
	RootLabel string `json:"rootLabel"`
	Bundle    string `json:"bundle"`
}

type censusResponse struct {
	Census censusDTO `json:"census"`
}

// --- saved censuses ---------------------------------------------------------

type savedCensusDTO struct {
	ID                 int64    `json:"id"`
	Reference          string   `json:"reference"`
	Title              string   `json:"title"`
	RootLabel          string   `json:"rootLabel"`
	TakenOn            string   `json:"takenOn"`
	Bundle             string   `json:"bundle"`
	FileCount          int      `json:"fileCount"`
	RowCount           int      `json:"rowCount"`
	ContradictionCount int      `json:"contradictionCount"`
	DriftCount         int      `json:"driftCount"`
	UndecidedCount     int      `json:"undecidedCount"`
	Source             string   `json:"source"`
	IsSample           bool     `json:"isSample"`
	Rows               []rowDTO `json:"rows"`
}

func savedToDTO(s domain.SavedCensus) savedCensusDTO {
	return savedCensusDTO{
		ID:                 s.ID,
		Reference:          s.Reference,
		Title:              s.Title,
		RootLabel:          s.RootLabel,
		TakenOn:            s.TakenOn.String(),
		Bundle:             s.Bundle,
		FileCount:          s.FileCount,
		RowCount:           s.RowCount,
		ContradictionCount: s.ContradictionCount,
		DriftCount:         s.DriftCount,
		UndecidedCount:     s.UndecidedCount,
		Source:             string(s.Provenance),
		IsSample:           s.IsSample(),
		Rows:               rowsToDTO(s.Rows),
	}
}

func savedListToDTO(list []domain.SavedCensus) []savedCensusDTO {
	out := make([]savedCensusDTO, 0, len(list))
	for _, s := range list {
		out = append(out, savedToDTO(s))
	}
	return out
}

type savedListResponse struct {
	Censuses []savedCensusDTO `json:"censuses"`
}

type saveCensusRequest struct {
	Reference string `json:"reference"`
	Title     string `json:"title"`
	RootLabel string `json:"rootLabel"`
	TakenOn   string `json:"takenOn"`
	Bundle    string `json:"bundle"`
}
