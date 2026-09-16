package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
)

// maxBundleBytes caps how much text one request may carry, before the
// max-file-bytes setting is even consulted. It is the request-size rule, and it
// exists so that a client cannot make the server hold an arbitrary amount of
// text in memory while the settings are read out of the database.
const maxBundleBytes = 4 << 20

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	// The health endpoint counts the catalogue rather than echoing a constant.
	// A server that is listening but has not seeded is not healthy for this
	// app's purposes, and a fixed "ok" would not say so.
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	sites, err := s.store.ListSites(r.Context(), pid, true)
	if err != nil {
		s.writeStoreError(w, r, "ListSites", err)
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Sites: len(sites)})
}

// --- the catalogue ----------------------------------------------------------

func (s *Server) handleListSites(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	includeRetired := r.URL.Query().Get("includeRetired") == "true"

	sites, err := s.store.ListSites(r.Context(), pid, includeRetired)
	if err != nil {
		s.writeStoreError(w, r, "ListSites", err)
		return
	}
	writeJSON(w, http.StatusOK, sitesResponse{Sites: sitesToDTO(sites)})
}

func (s *Server) handleGetSite(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	site, err := s.store.GetSite(r.Context(), pid, r.PathValue("code"))
	if err != nil {
		s.writeStoreError(w, r, "GetSite", err)
		return
	}
	writeJSON(w, http.StatusOK, siteResponse{Site: siteToDTO(site)})
}

func (s *Server) handleUpdateSite(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req siteUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	update, errs := req.toDomain()
	if !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}
	if errs := update.Validate(); !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	site, err := s.store.UpdateSite(r.Context(), pid, r.PathValue("code"), update)
	if err != nil {
		s.writeStoreError(w, r, "UpdateSite", err)
		return
	}
	writeJSON(w, http.StatusOK, siteResponse{Site: siteToDTO(site)})
}

func (s *Server) handleSetSiteActive(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req siteActiveRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	if req.Active == nil {
		writeError(w, http.StatusBadRequest, "active", "this field is required")
		return
	}

	site, err := s.store.SetSiteActive(r.Context(), pid, r.PathValue("code"), *req.Active)
	if err != nil {
		s.writeStoreError(w, r, "SetSiteActive", err)
		return
	}
	writeJSON(w, http.StatusOK, siteResponse{Site: siteToDTO(site)})
}

// --- settings ---------------------------------------------------------------

func (s *Server) handleListSettings(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	settings, err := s.store.ListSettings(r.Context(), pid)
	if err != nil {
		s.writeStoreError(w, r, "ListSettings", err)
		return
	}
	writeJSON(w, http.StatusOK, settingsResponse{Settings: settingsToDTO(settings)})
}

func (s *Server) handleUpdateSetting(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req settingUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	if req.ValueInt == nil {
		writeError(w, http.StatusBadRequest, "valueInt", "this field is required")
		return
	}
	key := r.PathValue("key")
	if errs := domain.ValidateSettingValue(key, *req.ValueInt); !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	setting, err := s.store.UpdateSetting(r.Context(), pid, key, *req.ValueInt)
	if err != nil {
		s.writeStoreError(w, r, "UpdateSetting", err)
		return
	}
	writeJSON(w, http.StatusOK, settingResponse{Setting: settingToDTO(setting)})
}

// --- taking a census --------------------------------------------------------

func (s *Server) handleCensus(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req censusRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	errs := domain.ValidateBundle(req.Bundle)
	if len(req.Bundle) > maxBundleBytes {
		errs.Add("bundle", "this request is larger than the "+strconv.Itoa(maxBundleBytes)+" bytes one request may carry")
	}
	if n := len(req.RootLabel); n > domain.MaxRootLabelChars {
		errs.Add("rootLabel", "the name of what was read must be 200 characters or fewer")
	}
	if !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	census, bad, err := s.census(r, pid, req.RootLabel, req.Bundle)
	if err != nil {
		s.writeStoreError(w, r, "census", err)
		return
	}
	if !bad.OK() {
		writeFieldErrors(w, http.StatusBadRequest, bad)
		return
	}
	writeJSON(w, http.StatusOK, censusResponse{Census: censusToDTO(census)})
}

// census reads the catalogue and the settings and runs the evaluator. It is
// the one place a census is produced, so the interface, the command line and
// the saved censuses cannot disagree about what this app says about a
// repository.
// The second return is the caller's own fault, keyed by field, and the third
// is the server's. Keeping them apart is what stops a bundle nobody could
// parse being reported as a 500.
func (s *Server) census(r *http.Request, pid int64, rootLabel, bundle string) (domain.Census, domain.FieldErrors, error) {
	bad := domain.FieldErrors{}
	sites, err := s.store.ListSites(r.Context(), pid, true)
	if err != nil {
		return domain.Census{}, bad, err
	}
	settings, err := s.store.ListSettings(r.Context(), pid)
	if err != nil {
		return domain.Census{}, bad, err
	}
	files, parseErr := domain.ParseBundle(bundle)
	if parseErr != nil {
		bad.Add("bundle", parseErr.Error())
		return domain.Census{}, bad, nil
	}
	label := strings.TrimSpace(rootLabel)
	if label == "" {
		label = "(pasted bundle)"
	}
	return domain.Evaluate(files, label,
		domain.NewCatalogue(sites), domain.CensusSettingsFrom(settings)), bad, nil
}

// --- saved censuses ---------------------------------------------------------

func (s *Server) handleListCensuses(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "limit", "limit must be a positive whole number")
			return
		}
		limit = parsed
	}

	list, err := s.store.ListCensuses(r.Context(), pid, limit)
	if err != nil {
		s.writeStoreError(w, r, "ListCensuses", err)
		return
	}
	writeJSON(w, http.StatusOK, savedListResponse{Censuses: savedListToDTO(list)})
}

func (s *Server) handleGetCensus(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if parseErr != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id", "the census id must be a positive whole number")
		return
	}

	saved, err := s.store.GetCensus(r.Context(), pid, id)
	if err != nil {
		s.writeStoreError(w, r, "GetCensus", err)
		return
	}
	writeJSON(w, http.StatusOK, savedToDTO(saved))
}

func (s *Server) handleCreateCensus(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req saveCensusRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}

	errs := domain.FieldErrors{}
	takenOn, dateErr := domain.ParseDate(req.TakenOn)
	if dateErr != nil {
		errs.Add("takenOn", dateErr.Error())
	}
	if len(req.Bundle) > maxBundleBytes {
		errs.Add("bundle", "this request is larger than the "+strconv.Itoa(maxBundleBytes)+" bytes one request may carry")
	}

	in := domain.CensusInput{
		Reference: strings.TrimSpace(req.Reference),
		Title:     strings.TrimSpace(req.Title),
		RootLabel: strings.TrimSpace(req.RootLabel),
		TakenOn:   takenOn,
		Bundle:    req.Bundle,
	}
	for field, msg := range in.Validate() {
		// A missing date is already reported above, in the parser's own words;
		// do not also report it as "required".
		if field == "takenOn" && dateErr != nil {
			continue
		}
		errs.Add(field, msg)
	}
	if !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	census, bad, err := s.census(r, pid, in.RootLabel, in.Bundle)
	if err != nil {
		s.writeStoreError(w, r, "census", err)
		return
	}
	if !bad.OK() {
		writeFieldErrors(w, http.StatusBadRequest, bad)
		return
	}
	if census.Truncated {
		writeError(w, http.StatusBadRequest, "bundle",
			"this bundle produced more rows than the limit in the settings, so the table is not the whole one and saving it would be saving a part as if it were all")
		return
	}

	saved, err := s.store.CreateCensus(r.Context(), pid, in, census)
	if err != nil {
		s.writeStoreError(w, r, "CreateCensus", err)
		return
	}
	writeJSON(w, http.StatusCreated, savedToDTO(saved))
}
