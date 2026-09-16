package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	sqlitedriver "modernc.org/sqlite"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
)

// SQLite implements domain.Store on top of database/sql and modernc.org/sqlite.
//
// modernc.org/sqlite is a pure-Go translation of SQLite, so nothing here needs
// cgo and the shipped product is one static binary and one file. The database
// is that file: there is no server to install, no port to open and no password
// to keep.
//
// Four rules hold across every statement in this file:
//
//   - Every value is bound as a ? placeholder. No SQL is built by concatenating
//     or formatting a value in, and no identifier comes from input. (SQLite's
//     positional placeholder is ?, not $1; that is the only thing this file
//     borrows from the driver's dialect.)
//   - Every statement filters on profile_id, and every write to a
//     provenance-bearing table sets source = 'user' explicitly in the same
//     statement. The flip is permanent: nothing here ever writes 'seed'. That
//     is what makes the reference seed safe to re-apply on every start.
//   - A date crosses this boundary as the strict YYYY-MM-DD text the domain
//     already parses and prints. SQLite has no date type, so the column is TEXT
//     with a GLOB shape check, and the semantic rule (a month is 01 to 12) is
//     domain.NewDate's, where it can be answered with a 400 rather than a 500.
//   - A timestamp is TEXT in ISO-8601 UTC to the second, written by the Go side
//     or by the column default, and read back through time.Parse.
type SQLite struct {
	db *sql.DB
}

// timestampLayout is the one accepted form for a stored timestamp: ISO-8601,
// UTC, to the second. db/migrations spells the same shape as a GLOB check, and
// db/migrations' column defaults produce it with strftime.
const timestampLayout = "2006-01-02T15:04:05Z"

// nowTimestamp is what every write stores in an updated_at column.
func nowTimestamp() string { return time.Now().UTC().Format(timestampLayout) }

// parseTimestamp reads a stored timestamp back. A column that does not hold the
// shape is an error rather than a zero time: a silently zeroed timestamp is a
// wrong figure presented as a fact.
func parseTimestamp(s string) (time.Time, error) {
	t, err := time.Parse(timestampLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("timestamp %q is not %s: %w", s, timestampLayout, err)
	}
	return t, nil
}

// DSN builds the connection string for a database file.
//
// The three pragmas are not optional, and each one is a defect this stack has
// already paid for somewhere:
//
//   - busy_timeout: a lock that is held is waited for rather than reported as a
//     failure straight away. It is set FIRST, before the other two, because the
//     pragmas are applied in the order they appear and setting journal_mode
//     itself takes a lock: with busy_timeout last, two processes opening the
//     same fresh file race on the WAL conversion and one of them fails its very
//     first ping with SQLITE_BUSY.
//   - foreign_keys(1): SQLite enforces no foreign key at all unless the
//     connection asks it to, and the default is OFF. Without this the composite
//     tenancy keys in db/migrations are decoration.
//   - journal_mode(WAL): a reader does not block the writer, so the interface
//     can read while a save is in flight. WAL is a property of the file, so it
//     survives the connection that set it.
//
// _txlock=immediate makes every explicit transaction begin as BEGIN IMMEDIATE,
// which takes the database's write lock at BEGIN rather than at the first
// write. That is what lets backend/store/migrate.go read the ledger and apply a
// migration as one atomic unit: a second process starting against the same
// fresh file waits for the first to commit and then reads a ledger that already
// names the migration, instead of deciding to apply it too and dying on the
// ledger's UNIQUE constraint. Every transaction this package opens is a write
// transaction, so nothing pays for the stricter lock.
func DSN(path string) string {
	return "file:" + path +
		"?_txlock=immediate" +
		"&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
}

// Open creates the database file's directory if it is missing, connects,
// verifies the connection and returns the store. It does not migrate or seed;
// the caller does that, in that order, so the sequence is visible at the call
// site.
func Open(ctx context.Context, path string) (*SQLite, error) {
	if path == "" {
		return nil, errors.New("no database path")
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create %s: %w", dir, err)
		}
	}
	db, err := sql.Open("sqlite", DSN(path))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// One connection, deliberately.
	//
	// This is a single-user local app with one writer, and SQLite takes a
	// database-wide write lock. A pool of connections here does not buy
	// concurrency, it buys SQLITE_BUSY: two pooled connections that both want to
	// write race for the same lock and one of them loses. Serialising at the
	// pool is the cheap, correct answer, and it also means the per-connection
	// pragmas above are set once and stay set.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := pingWithRetry(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping %s: %w", path, err)
	}
	return &SQLite{db: db}, nil
}

// openBusyRetryFor is how long Open waits out a database another process is
// still setting up. It matches the busy_timeout in DSN, so the two ways of
// waiting for a lock give up after the same interval.
const openBusyRetryFor = 5 * time.Second

// pingWithRetry pings, and retries while the answer is SQLITE_BUSY.
//
// The retry is not belt-and-braces over the busy_timeout in DSN; it covers a
// case that pragma provably cannot. The first connection to a brand-new file
// runs PRAGMA journal_mode(WAL), which converts the file and needs the
// database's exclusive lock, and SQLite answers that one SQLITE_BUSY straight
// away instead of invoking the busy handler. So two processes started together
// against a path that does not exist yet -- `find . -name '*.ics' | xargs -P4
// -n1 <app>`, or a second instance starting while the first is coming up --
// could have one of them fail its very first ping in a couple of milliseconds
// with a driver error, on a database that was about to be perfectly usable.
// Measured before this retry: 5 first-run failures in 100 concurrent
// invocations against a fresh file.
//
// A ping that fails for any other reason is returned at once: a missing
// directory or a corrupt file is not something waiting fixes.
func pingWithRetry(ctx context.Context, db *sql.DB) error {
	deadline := time.Now().Add(openBusyRetryFor)
	delay := 2 * time.Millisecond
	for {
		err := db.PingContext(ctx)
		if err == nil || !isBusy(err) || time.Now().After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		if delay < 100*time.Millisecond {
			delay *= 2
		}
	}
}

// isBusy reports whether err is SQLITE_BUSY in any of its extended forms. The
// extended codes are the primary code in the low byte plus a reason in the high
// bits, so the low byte is what identifies the family.
func isBusy(err error) bool {
	var sqlErr *sqlitedriver.Error
	if !errors.As(err, &sqlErr) {
		return false
	}
	return sqlErr.Code()&0xff == sqliteBusy
}

// sqliteBusy is SQLITE_BUSY, the primary result code for "the database file is
// locked by another connection".
const sqliteBusy = 5

// New wraps an existing handle. Tests use it; the server uses Open.
func New(db *sql.DB) *SQLite { return &SQLite{db: db} }

// DB exposes the handle for the migration and seed runners.
func (s *SQLite) DB() *sql.DB { return s.db }

// Close releases the handle.
func (s *SQLite) Close() error { return s.db.Close() }

// Version returns the SQLite library version the binary was built against.
//
// It is not decoration: the reference seed's merge rule is written as
// ON CONFLICT ... DO UPDATE ... WHERE, which arrived in SQLite 3.24.0, and the
// RETURNING clauses in this file arrived in 3.35.0. On a library older than
// that the seed would not parse, so the server prints what it actually got.
func (s *SQLite) Version(ctx context.Context) (string, error) {
	var v string
	if err := s.db.QueryRowContext(ctx, `SELECT sqlite_version()`).Scan(&v); err != nil {
		return "", fmt.Errorf("read sqlite_version: %w", err)
	}
	return v, nil
}

// Compile-time proof that the SQLite implementation satisfies the interface the
// domain declared. This is the only place the two meet.
var _ domain.Store = (*SQLite)(nil)

// maxListLimit caps any list query, so a client cannot ask for the whole table.
const maxListLimit = 500

// withTx runs fn inside one transaction and rolls back on any error or panic.
//
// database/sql has no BeginFunc, so this is it: five lines, in one place, so no
// call site has to remember the rollback.
func withTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
				err = fmt.Errorf("rollback after panic: %w", rbErr)
			}
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			return fmt.Errorf("%w (rollback also failed: %v)", err, rbErr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// rowScanner is satisfied by both *sql.Row and *sql.Rows, so one scan helper
// serves the single-row and the many-row queries.
type rowScanner interface {
	Scan(dest ...any) error
}

// wrapNotFound turns "no rows" into the domain's not-found sentinel. A row that
// belongs to another profile produces no rows here, so it is reported as
// missing rather than as forbidden: the caller must not be able to tell the two
// apart.
func wrapNotFound(op string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, domain.ErrNotFound)
	}
	return fmt.Errorf("%s: %w", op, err)
}

// SQLite's extended result codes for the two constraint failures that mean
// "this key is already taken". The primary-key form is listed as well as the
// unique-index form because a natural key declared as the PRIMARY KEY raises
// the other one, and a duplicate that arrives as a 500 instead of a 409 is a
// defect the caller cannot do anything about.
const (
	sqliteConstraintUnique     = 2067
	sqliteConstraintPrimaryKey = 1555
)

// isUniqueViolation reports whether err is a uniqueness failure.
func isUniqueViolation(err error) bool {
	var sqlErr *sqlitedriver.Error
	if !errors.As(err, &sqlErr) {
		return false
	}
	code := sqlErr.Code()
	return code == sqliteConstraintUnique || code == sqliteConstraintPrimaryKey
}
