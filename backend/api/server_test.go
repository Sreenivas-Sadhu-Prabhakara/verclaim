package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
)

// quietLogger keeps the expected-failure tests from printing to the test log.
func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newTestServer builds a server over a fresh in-memory store.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	return NewServer(newFakeStore(), WithLogger(quietLogger()))
}

// newTestServerWithStore also hands back the store, for the tests that need to
// look at what the handler wrote or to bend the fixture.
func newTestServerWithStore(t *testing.T) (http.Handler, *fakeStore) {
	t.Helper()
	store := newFakeStore()
	return NewServer(store, WithLogger(quietLogger())), store
}

func do(t *testing.T, srv http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return out
}

// fieldErrors reads the {"errors":{...}} body every non-2xx response carries.
func fieldErrors(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	body := decode[struct {
		Errors map[string]string `json:"errors"`
	}](t, rec)
	if len(body.Errors) == 0 {
		t.Fatalf("an error response carried no field errors: %s", rec.Body.String())
	}
	return body.Errors
}

func requireStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status %d, want %d; body %s", rec.Code, want, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content type %q, want JSON", ct)
	}
}

// --- health and routing ----------------------------------------------------

func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/health", ""), http.StatusOK)
}

func TestUnknownAPIPathIs404JSON(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodGet, "/api/nothing-here", "")
	requireStatus(t, rec, http.StatusNotFound)
	fieldErrors(t, rec)
}

func TestWrongMethodIsRejected(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodDelete, "/api/sites/"+domain.SiteNodeNvmrc, "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, want 405; body %s", rec.Code, rec.Body.String())
	}
}

func TestWebUIIsServedOutsideTheAPI(t *testing.T) {
	store := newFakeStore()
	srv := NewServer(store, WithLogger(quietLogger()), WithWebUI(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte("the web build")); err != nil {
				return
			}
		})))

	rec := do(t, srv, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "the web build" {
		t.Fatalf("the web handler was not reached: %d %s", rec.Code, rec.Body.String())
	}
	// /api/ still belongs to the API, even with a web handler mounted at the
	// root.
	requireStatus(t, do(t, srv, http.MethodGet, "/api/nope", ""), http.StatusNotFound)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// --- the catalogue ----------------------------------------------------------

// The API exposes provenance because the screen has to show it: a reader must
// be able to tell a shipped default from their own judgement.
func TestListSites_ExposesProvenanceAndHidesRetiredEntries(t *testing.T) {
	srv := newTestServer(t)

	active := decode[struct {
		Sites []siteDTO `json:"sites"`
	}](t, do(t, srv, http.MethodGet, "/api/sites", ""))
	for _, s := range active.Sites {
		if !s.Active {
			t.Errorf("%s is retired and was listed by default", s.Code)
		}
		if s.Source != string(domain.SourceSeed) && s.Source != string(domain.SourceUser) {
			t.Errorf("%s carries no usable provenance: %q", s.Code, s.Source)
		}
		if s.LeavesOpen == "" {
			t.Errorf("%s says nothing about what it does not settle", s.Code)
		}
		if s.KindLabel == "" || s.Class == "" {
			t.Errorf("%s does not say what kind of assertion it is", s.Code)
		}
	}

	all := decode[struct {
		Sites []siteDTO `json:"sites"`
	}](t, do(t, srv, http.MethodGet, "/api/sites?includeRetired=true", ""))
	if len(all.Sites) <= len(active.Sites) {
		t.Fatalf("listing with retired entries gave %d, active gave %d", len(all.Sites), len(active.Sites))
	}
}

func TestUpdateSite_HappyPathFlipsProvenance(t *testing.T) {
	srv, store := newTestServerWithStore(t)
	body := `{"ecosystem":"node","kind":"build-fact","title":"my own reading",` +
		`"locator":"wherever I say","leavesOpen":"my own note","anchorRank":7}`
	rec := do(t, srv, http.MethodPut, "/api/sites/"+domain.SiteNodeNvmrc, body)
	requireStatus(t, rec, http.StatusOK)

	got := decode[struct {
		Site siteDTO `json:"site"`
	}](t, rec)
	if got.Site.Source != string(domain.SourceUser) {
		t.Errorf("a write left source %q, want %q", got.Site.Source, domain.SourceUser)
	}
	if got.Site.AnchorRank != 7 || got.Site.Kind != "build-fact" {
		t.Errorf("the edit did not take: %+v", got.Site)
	}
	if store.sites[domain.SiteNodeNvmrc].Source != domain.SourceUser {
		t.Errorf("the store was left at %q", store.sites[domain.SiteNodeNvmrc].Source)
	}
}

func TestUpdateSite_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	cases := []struct {
		name  string
		body  string
		field string
	}{
		{"an ecosystem this app does not know",
			`{"ecosystem":"rust","kind":"dev-pin","title":"t","locator":"l","leavesOpen":"o","anchorRank":1}`,
			"ecosystem"},
		{"a kind this app does not know",
			`{"ecosystem":"node","kind":"guess","title":"t","locator":"l","leavesOpen":"o","anchorRank":1}`,
			"kind"},
		{"an empty title",
			`{"ecosystem":"node","kind":"dev-pin","title":"  ","locator":"l","leavesOpen":"o","anchorRank":1}`,
			"title"},
		{"a rank of zero",
			`{"ecosystem":"node","kind":"dev-pin","title":"t","locator":"l","leavesOpen":"o","anchorRank":0}`,
			"anchorRank"},
		{"a missing field",
			`{"ecosystem":"node","kind":"dev-pin","title":"t","locator":"l","leavesOpen":"o"}`,
			"anchorRank"},
		{"a field name nobody declared",
			`{"ecosystem":"node","kind":"dev-pin","title":"t","locator":"l","leaves_open":"o","anchorRank":1}`,
			"body"},
		{"a body that is not JSON", `not json`, "body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, srv, http.MethodPut, "/api/sites/"+domain.SiteNodeNvmrc, tc.body)
			requireStatus(t, rec, http.StatusBadRequest)
			if _, named := fieldErrors(t, rec)[tc.field]; !named {
				t.Errorf("got %v, want a message on %q", fieldErrors(t, rec), tc.field)
			}
		})
	}
}

func TestUpdateSite_UnknownCodeIs404(t *testing.T) {
	srv := newTestServer(t)
	body := `{"ecosystem":"node","kind":"dev-pin","title":"t","locator":"l","leavesOpen":"o","anchorRank":1}`
	requireStatus(t, do(t, srv, http.MethodPut, "/api/sites/NO-SUCH-CODE", body), http.StatusNotFound)
}

func TestSetSiteActive(t *testing.T) {
	srv, store := newTestServerWithStore(t)
	rec := do(t, srv, http.MethodPut, "/api/sites/"+domain.SiteNodeNvmrc+"/active", `{"active":false}`)
	requireStatus(t, rec, http.StatusOK)
	if store.sites[domain.SiteNodeNvmrc].Active {
		t.Errorf("the entry was not retired")
	}
	if store.sites[domain.SiteNodeNvmrc].Source != domain.SourceUser {
		t.Errorf("retiring an entry did not mark it as the reader's own")
	}
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/sites/"+domain.SiteNodeNvmrc+"/active", `{}`), http.StatusBadRequest)
}

// --- settings ---------------------------------------------------------------

func TestSettings(t *testing.T) {
	srv, store := newTestServerWithStore(t)

	listed := decode[struct {
		Settings []settingDTO `json:"settings"`
	}](t, do(t, srv, http.MethodGet, "/api/settings", ""))
	if len(listed.Settings) == 0 {
		t.Fatal("no settings")
	}
	for _, s := range listed.Settings {
		if s.Source == "" {
			t.Errorf("%s carries no provenance", s.Key)
		}
	}

	rec := do(t, srv, http.MethodPut, "/api/settings/"+domain.SettingMaxRows, `{"valueInt":77}`)
	requireStatus(t, rec, http.StatusOK)
	if store.settings[domain.SettingMaxRows].Source != domain.SourceUser {
		t.Errorf("the write did not flip provenance")
	}

	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/"+domain.SettingMaxRows, `{"valueInt":0}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/"+domain.SettingMaxRows, `{}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/no_such_setting", `{"valueInt":5}`), http.StatusNotFound)
}

// --- taking a census ---------------------------------------------------------

const exampleBundle = "==> .nvmrc <==\n20.11.1\n\n" +
	"==> package.json <==\n{ \"engines\": { \"node\": \">=22\" } }\n"

func TestCensus_HappyPath(t *testing.T) {
	srv := newTestServer(t)
	body := `{"rootLabel":"example","bundle":` + jsonString(exampleBundle) + `}`
	rec := do(t, srv, http.MethodPost, "/api/censuses/preview", body)
	requireStatus(t, rec, http.StatusOK)

	got := decode[struct {
		Census censusDTO `json:"census"`
	}](t, rec)
	c := got.Census
	if c.RowCount != 2 {
		t.Fatalf("got %d row(s), want 2: %+v", c.RowCount, c.Rows)
	}
	if c.ContradictionCount != 1 {
		t.Errorf("got %d contradiction(s), want 1", c.ContradictionCount)
	}
	if c.NothingDeclared {
		t.Errorf("two declarations were found and nothingDeclared is true")
	}
	if c.Text == "" {
		t.Errorf("the response carries no rendered report")
	}
	for _, r := range c.Rows {
		if len(r.Occurrences) == 0 {
			t.Errorf("%s is anchored nowhere", r.SiteCode)
		}
		if r.LeavesOpen == "" {
			t.Errorf("%s says nothing about what it does not settle", r.SiteCode)
		}
	}
	if len(c.Coverage) != 1 {
		t.Errorf("got %d coverage line(s), want one per ecosystem present", len(c.Coverage))
	}
}

// A bundle with nothing in it that declares a version is a neutral answer, not
// a clean one, and the response has to be able to say so.
func TestCensus_NothingDeclaredIsNeutral(t *testing.T) {
	srv := newTestServer(t)
	body := `{"rootLabel":"example","bundle":` + jsonString("==> README.md <==\n# hello\n") + `}`
	rec := do(t, srv, http.MethodPost, "/api/censuses/preview", body)
	requireStatus(t, rec, http.StatusOK)
	got := decode[struct {
		Census censusDTO `json:"census"`
	}](t, rec)
	if !got.Census.NothingDeclared || got.Census.RowCount != 0 {
		t.Errorf("got %d row(s), nothingDeclared=%v", got.Census.RowCount, got.Census.NothingDeclared)
	}
}

// A retired catalogue entry stops its rows appearing, through the API as well
// as in the command line.
func TestCensus_ARetiredEntryStopsItsRows(t *testing.T) {
	srv, store := newTestServerWithStore(t)
	site := store.sites[domain.SiteNodeEngines]
	site.Active = false
	store.sites[domain.SiteNodeEngines] = site

	body := `{"rootLabel":"example","bundle":` + jsonString(exampleBundle) + `}`
	rec := do(t, srv, http.MethodPost, "/api/censuses/preview", body)
	requireStatus(t, rec, http.StatusOK)
	got := decode[struct {
		Census censusDTO `json:"census"`
	}](t, rec)
	for _, r := range got.Census.Rows {
		if r.SiteCode == domain.SiteNodeEngines {
			t.Errorf("a retired entry still produced a row")
		}
	}
	if got.Census.SitesWithoutCatalogueEntry != 1 {
		t.Errorf("the census dropped %d site(s) without saying so",
			got.Census.SitesWithoutCatalogueEntry)
	}
}

func TestCensus_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	cases := []struct {
		name  string
		body  string
		field string
	}{
		{"no bundle", `{"rootLabel":"x","bundle":""}`, "bundle"},
		{"text with no marker", `{"rootLabel":"x","bundle":"20.11.1"}`, "bundle"},
		{"a root label over the limit",
			`{"rootLabel":"` + strings.Repeat("x", domain.MaxRootLabelChars+1) + `","bundle":"==> a <==\n1\n"}`,
			"rootLabel"},
		{"a field name nobody declared", `{"root_label":"x","bundle":"==> a <==\n1\n"}`, "body"},
		{"a body that is not JSON", `nope`, "body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, srv, http.MethodPost, "/api/censuses/preview", tc.body)
			requireStatus(t, rec, http.StatusBadRequest)
			if _, named := fieldErrors(t, rec)[tc.field]; !named {
				t.Errorf("got %v, want a message on %q", fieldErrors(t, rec), tc.field)
			}
		})
	}
}

// --- saved censuses ----------------------------------------------------------

func TestSaveAndReadBackACensus(t *testing.T) {
	srv := newTestServer(t)
	body := `{"reference":"REPO-0001","title":"the example repository","rootLabel":"example",` +
		`"takenOn":"2026-02-11","bundle":` + jsonString(exampleBundle) + `}`
	rec := do(t, srv, http.MethodPost, "/api/censuses", body)
	requireStatus(t, rec, http.StatusCreated)

	saved := decode[savedCensusDTO](t, rec)
	if saved.ID == 0 || saved.Reference != "REPO-0001" {
		t.Fatalf("saved badly: %+v", saved)
	}
	if saved.IsSample {
		t.Errorf("a census somebody saved was marked as a sample")
	}
	if saved.Source != string(domain.SourceUser) {
		t.Errorf("a saved census is %q", saved.Source)
	}

	read := decode[savedCensusDTO](t, do(t, srv, http.MethodGet, "/api/censuses/"+itoa(saved.ID), ""))
	if len(read.Rows) != len(saved.Rows) {
		t.Errorf("read back %d row(s), saved %d", len(read.Rows), len(saved.Rows))
	}

	listed := decode[struct {
		Censuses []savedCensusDTO `json:"censuses"`
	}](t, do(t, srv, http.MethodGet, "/api/censuses", ""))
	if len(listed.Censuses) != 1 {
		t.Errorf("the list shows %d census(es)", len(listed.Censuses))
	}

	// The same reference twice is a conflict, not a second row.
	requireStatus(t, do(t, srv, http.MethodPost, "/api/censuses", body), http.StatusConflict)
}

func TestSaveCensus_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	base := `"title":"t","rootLabel":"r","takenOn":"2026-02-11","bundle":` + jsonString(exampleBundle)
	cases := []struct {
		name  string
		body  string
		field string
	}{
		{"no reference", `{"reference":"","` + base[1:] + `}`, "reference"},
		{"the sample marker is reserved", `{"reference":"DEMO-9","` + base[1:] + `}`, "reference"},
		{"the sample marker in lower case too", `{"reference":"demo-9","` + base[1:] + `}`, "reference"},
		{"a date that is not a date", `{"reference":"R","title":"t","rootLabel":"r","takenOn":"2026-13-01","bundle":` +
			jsonString(exampleBundle) + `}`, "takenOn"},
		{"no date at all", `{"reference":"R","title":"t","rootLabel":"r","takenOn":"","bundle":` +
			jsonString(exampleBundle) + `}`, "takenOn"},
		{"no bundle", `{"reference":"R","title":"t","rootLabel":"r","takenOn":"2026-02-11","bundle":""}`, "bundle"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, srv, http.MethodPost, "/api/censuses", tc.body)
			requireStatus(t, rec, http.StatusBadRequest)
			if _, named := fieldErrors(t, rec)[tc.field]; !named {
				t.Errorf("got %v, want a message on %q", fieldErrors(t, rec), tc.field)
			}
		})
	}
}

func TestGetCensus_BadAndMissingIDs(t *testing.T) {
	srv := newTestServer(t)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/censuses/abc", ""), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/censuses/0", ""), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/censuses/9999", ""), http.StatusNotFound)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/censuses?limit=nope", ""), http.StatusBadRequest)
}

// --- the boundary ------------------------------------------------------------

func TestProfileHeader(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/sites", nil)
	req.Header.Set("X-Profile-Id", "not a number")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusBadRequest)
	if _, named := fieldErrors(t, rec)["X-Profile-Id"]; !named {
		t.Errorf("the rejection does not name the header")
	}
}

// A driver error never reaches the client.
func TestStoreFailureIs500WithoutDetail(t *testing.T) {
	store := newFakeStore()
	store.failWith = errors.New("SQLITE_CORRUPT: the database disk image is malformed")
	srv := NewServer(store, WithLogger(quietLogger()))

	rec := do(t, srv, http.MethodGet, "/api/sites", "")
	requireStatus(t, rec, http.StatusInternalServerError)
	if strings.Contains(rec.Body.String(), "SQLITE_CORRUPT") {
		t.Errorf("the driver error reached the client: %s", rec.Body.String())
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	srv := newTestServer(t)
	huge := `{"rootLabel":"` + strings.Repeat("x", maxRequestBytes+16) + `","bundle":"x"}`
	requireStatus(t, do(t, srv, http.MethodPost, "/api/censuses/preview", huge), http.StatusBadRequest)
}

// jsonString quotes a string for embedding in a hand-written request body.
func jsonString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}
