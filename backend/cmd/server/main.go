// Command verclaim takes a census of every place a repository declares a
// version of Node, Python or Go, normalises them into one table, and states
// each row against one declaration per comparison group.
//
// It runs two ways from the same binary and the same catalogue:
//
//	verclaim PATH [PATH ...]   walk the paths and print the census
//	verclaim                   serve the interface on localhost
//
// A PATH may be a directory, which is walked, or a single file. It may also be
// a bundle produced by `head`, fed in on standard input:
//
//	head -n 2000 .nvmrc package.json go.mod | verclaim -
//
// Both modes read the catalogue out of the database, so an entry somebody has
// retired or re-ranked in the interface governs the command line from the next
// run on.
//
// On every start it applies any unapplied migrations, then applies the
// reference seed, and only then does anything else. A start that cannot migrate
// or seed exits non-zero rather than working against a schema it is not sure
// of.
//
// The database is one SQLite file. There is nothing to install and nothing to
// start: point --db at a path, and if it does not exist yet it is created,
// migrated and seeded on the first run.
//
// Nothing here opens a network connection to anything. There is no registry
// lookup, no request to npm or to the Go module proxy, and no check for what
// the latest release of anything is. Every answer comes out of the files it was
// given.
package main

import (
	"bufio"
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/api"
	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/store"
)

// webAssets holds the compiled browser interface. The build script writes the
// web build into this directory before the binary is compiled; the file checked
// in is a placeholder that says so, so the server still builds and runs before
// the interface has ever been built.
//
//go:embed all:webdist
var webAssets embed.FS

const webAssetsDir = "webdist"

// minSQLiteVersion is the oldest library this app's SQL is valid against.
//
// It is not a guess. db/seed/reference.sql is written as
// ON CONFLICT ... DO UPDATE ... WHERE, which arrived in SQLite 3.24.0, and
// backend/store uses RETURNING, which arrived in 3.35.0. On anything older the
// seed would not parse, so the server says which library it actually has.
var minSQLiteVersion = [3]int{3, 35, 0}

// Exit codes. The command-line mode follows the convention every other checker
// a developer already runs follows: nothing found is 0, something found is 1,
// and something went wrong is 2.
//
// What counts as "something found" is stated rather than left to be guessed:
// a contradiction or a drift row exits 1. An undecided row does not, because
// an undecided row is this app saying it does not know, and failing a build on
// that would be this app pretending its own blind spot is your defect. The
// undecided rows are printed either way, and they are printed loudly.
const (
	exitClean    = 0
	exitFindings = 1
	exitError    = 2
)

func main() {
	os.Exit(run())
}

func run() int {
	var (
		addr     = flag.String("addr", "127.0.0.1:8080", "address to listen on; localhost by default")
		dbPath   = flag.String("db", defaultDBPath(), "path to the SQLite database file; it is created if it does not exist")
		seedMode = flag.String("seed", string(store.SeedNone), "which seeds to apply: none or demo")
	)
	flag.Usage = usage
	flag.Parse()

	if strings.TrimSpace(*dbPath) == "" {
		slog.Error("no database: pass --db with a path to a SQLite file")
		return exitError
	}
	mode, err := store.ParseSeedMode(*seedMode)
	if err != nil {
		slog.Error("bad flag", "err", err)
		return exitError
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	db, err := open(startCtx, *dbPath, mode)
	if err != nil {
		slog.Error("start", "err", err)
		return exitError
	}
	defer db.Close()

	// Paths named on the command line put this in census mode. No paths, and
	// it serves.
	if paths := flag.Args(); len(paths) > 0 {
		code, err := censusPaths(ctx, db, os.Stdout, os.Stdin, paths)
		if err != nil {
			slog.Error("census", "err", err)
			return exitError
		}
		return code
	}

	if err := serve(ctx, db, *addr); err != nil {
		slog.Error("server stopped", "err", err)
		return exitError
	}
	return exitClean
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintf(out, `verclaim: every place a repository declares a runtime version, in one table.

  verclaim PATH [PATH ...]   walk the paths and print the census
  verclaim -                 read a bundle from standard input
  verclaim                   serve the interface on localhost

Node, Python and Go, in one binary and one pass. Each row is stated against one
declaration per comparison group, identical assertions collapse into one row
with a file count, and a value that cannot be resolved from the files -- an
lts/* tag, an untagged image, a ${{ }} expression -- is printed as its own class
with the reason, never guessed at.

A bundle is what head prints for several files:

  head -n 2000 .nvmrc package.json go.mod .github/workflows/*.yml | verclaim -

Exit status: %d when every resolved row agrees with its anchor, %d when a
contradiction or a drift row was found, %d on a failure. An undecided row does
not change the exit status: it is this program saying it does not know.

Flags:
`, exitClean, exitFindings, exitError)
	flag.PrintDefaults()
}

// open connects, migrates and seeds, in that order, and says which SQLite
// library did it.
func open(ctx context.Context, dbPath string, mode store.SeedMode) (*store.SQLite, error) {
	db, err := store.Open(ctx, dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	version, err := db.Version(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	slog.Info("database", "path", dbPath, "engine", "sqlite", "version", version)
	if err := checkSQLiteVersion(version); err != nil {
		db.Close()
		return nil, err
	}

	applied, err := store.Migrate(ctx, db.DB())
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if len(applied) > 0 {
		slog.Info("migrations applied", "versions", applied)
	}

	if err := store.Seed(ctx, db.DB(), mode); err != nil {
		db.Close()
		return nil, fmt.Errorf("seed: %w", err)
	}
	if mode == store.SeedDemo {
		slog.Warn("sample data was applied; every census marked " + domain.SampleReferencePrefix + " is made up")
	}
	return db, nil
}

// censusPaths is the command-line mode.
//
// It reads the paths, takes the census against the catalogue in the database,
// and writes the table. Nothing is saved: a census from the command line is a
// question, not a record. The exit status is the answer to "did anything
// disagree", which is what a script downstream of this wants to branch on.
func censusPaths(ctx context.Context, db *store.SQLite, out io.Writer, in io.Reader, paths []string) (int, error) {
	sites, err := db.ListSites(ctx, domain.DefaultProfileID, true)
	if err != nil {
		return exitError, err
	}
	settings, err := db.ListSettings(ctx, domain.DefaultProfileID)
	if err != nil {
		return exitError, err
	}
	catalogue := domain.NewCatalogue(sites)
	censusSettings := domain.CensusSettingsFrom(settings)

	files, label, err := collect(in, paths, censusSettings.MaxFileBytes)
	if err != nil {
		return exitError, err
	}

	census := domain.Evaluate(files, label, catalogue, censusSettings)
	if _, err := io.WriteString(out, census.Text(domain.TextOptions{Verbose: true})); err != nil {
		return exitError, err
	}
	if census.CountAt(domain.SevContradiction) > 0 || census.CountAt(domain.SevDrift) > 0 {
		return exitFindings, nil
	}
	return exitClean, nil
}

// collect reads the paths into memory. It is the only file I/O this program
// does, and it is deliberately here rather than in backend/domain: the census
// is a pure function of a list of files, which is what makes it testable with
// no filesystem at all.
func collect(in io.Reader, paths []string, maxFileBytes int) ([]domain.InputFile, string, error) {
	var files []domain.InputFile
	labels := make([]string, 0, len(paths))

	for _, p := range paths {
		if p == "-" {
			text, err := readAll(in, maxFileBytes*64)
			if err != nil {
				return nil, "", fmt.Errorf("read standard input: %w", err)
			}
			bundled, err := domain.ParseBundle(text)
			if err != nil {
				return nil, "", err
			}
			files = append(files, bundled...)
			labels = append(labels, "standard input")
			continue
		}

		info, err := os.Stat(p)
		if err != nil {
			return nil, "", fmt.Errorf("read %s: %w", p, err)
		}
		labels = append(labels, p)
		if !info.IsDir() {
			content, readErr := readFileCapped(p, maxFileBytes)
			if readErr != nil {
				return nil, "", readErr
			}
			files = append(files, domain.InputFile{Path: domain.NormalisePath(p), Content: content})
			continue
		}
		walked, err := walkRepository(p, maxFileBytes)
		if err != nil {
			return nil, "", err
		}
		files = append(files, walked...)
	}
	return files, strings.Join(labels, ", "), nil
}

// walkRepository collects the candidate files under root.
//
// It descends into nothing named in domain.SkippedDirectories. Those are
// somebody else's declarations -- a node_modules tree carries thousands of
// engines.node claims belonging to dependencies -- and counting them would bury
// the handful that are this repository's own.
func walkRepository(root string, maxFileBytes int) ([]domain.InputFile, error) {
	var out []domain.InputFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			// A directory that cannot be read is skipped rather than fatal: a
			// census of the rest of the repository is worth more than no
			// census, and the count of files read says how much was seen.
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != root && domain.IsSkippedDirectory(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			rel = p
		}
		rel = domain.NormalisePath(rel)
		if !domain.IsCandidate(rel) {
			return nil
		}
		content, readErr := readFileCapped(p, maxFileBytes)
		if readErr != nil {
			return readErr
		}
		out = append(out, domain.InputFile{Path: rel, Content: content})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return out, nil
}

// readFileCapped reads a file and stops at the limit, keeping what it read.
// The census then reports the file as over the size setting rather than
// pretending it read all of it.
func readFileCapped(p string, maxFileBytes int) (string, error) {
	f, err := os.Open(p) //nolint:gosec // the path came from the command line
	if err != nil {
		return "", fmt.Errorf("read %s: %w", p, err)
	}
	defer f.Close()
	// One byte past the limit, so a file that is exactly at the limit is read
	// whole and one that is over it is detectably over it.
	text, err := readAll(f, maxFileBytes+1)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", p, err)
	}
	return text, nil
}

func readAll(r io.Reader, limit int) (string, error) {
	if limit <= 0 {
		limit = domain.DefaultMaxFileBytes
	}
	var b strings.Builder
	if _, err := io.Copy(&b, io.LimitReader(bufio.NewReader(r), int64(limit))); err != nil {
		return "", err
	}
	return b.String(), nil
}

// serve runs the HTTP API and the browser interface until the context is
// cancelled.
func serve(ctx context.Context, db *store.SQLite, addr string) error {
	web, err := webHandler()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.NewServer(db, api.WithLogger(slog.Default()), api.WithWebUI(web)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// checkSQLiteVersion refuses to run against a library whose SQL this app's
// files are not valid against. It is checked at start rather than assumed,
// because the failure it prevents would otherwise arrive as an unreadable parse
// error in the middle of a seed file.
func checkSQLiteVersion(version string) error {
	got, err := parseSQLiteVersion(version)
	if err != nil {
		return err
	}
	for i := range got {
		if got[i] > minSQLiteVersion[i] {
			return nil
		}
		if got[i] < minSQLiteVersion[i] {
			return fmt.Errorf("this build carries SQLite %s, and the SQL in db/ needs %d.%d.%d or newer",
				version, minSQLiteVersion[0], minSQLiteVersion[1], minSQLiteVersion[2])
		}
	}
	return nil
}

func parseSQLiteVersion(version string) ([3]int, error) {
	var out [3]int
	parts := strings.SplitN(strings.TrimSpace(version), ".", 3)
	if len(parts) != 3 {
		return out, fmt.Errorf("cannot read the SQLite version %q", version)
	}
	for i, p := range parts {
		var n int
		if _, err := fmt.Sscanf(p, "%d", &n); err != nil {
			return out, fmt.Errorf("cannot read the SQLite version %q: %w", version, err)
		}
		out[i] = n
	}
	return out, nil
}

// defaultDBPath is where the database lives when nobody says otherwise: a
// directory named after this program under the user's own config directory,
// which is ~/Library/Application Support on macOS and $XDG_CONFIG_HOME (or
// ~/.config) on Linux.
//
// The name comes from the main module's path rather than from a string typed in
// here, so a copy of this program carries its own name without anyone having to
// remember to change it.
func defaultDBPath() string {
	name := moduleName()
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		// No config directory to speak of: fall back to the working directory
		// rather than inventing an absolute path somewhere the user cannot see.
		return name + ".db"
	}
	return filepath.Join(dir, name, name+".db")
}

// fallbackName is what this program calls itself when the binary carries no
// build information.
const fallbackName = "verclaim"

// moduleName is the last element of the main module's path.
func moduleName() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Path == "" {
		return fallbackName
	}
	parts := strings.Split(info.Main.Path, "/")
	last := parts[len(parts)-1]
	if last == "" {
		return fallbackName
	}
	return last
}

// webHandler serves the embedded browser interface. A path that names no file
// falls back to index.html, so a deep link into the interface loads it rather
// than returning a 404.
func webHandler() (http.Handler, error) {
	assets, err := fs.Sub(webAssets, webAssetsDir)
	if err != nil {
		return nil, fmt.Errorf("read the embedded web build: %w", err)
	}
	files := http.FileServerFS(assets)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		if _, err := fs.Stat(assets, name); err != nil {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		files.ServeHTTP(w, r)
	}), nil
}
