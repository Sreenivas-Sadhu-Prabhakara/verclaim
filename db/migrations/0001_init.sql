-- Initial schema.
--
-- Shape rules this file obeys, and every later migration must too:
--   * all column definitions precede all table-level constraints (a table-level
--     constraint followed by a column definition is a parse error, which would
--     abort the rest of the script and make every later constraint test pass
--     vacuously);
--   * every table carries profile_id, and every tenant-scoped foreign key is
--     COMPOSITE. A single-column REFERENCES parent(id) does not enforce
--     tenancy;
--   * every reference-seeded table carries the provenance column verbatim and a
--     natural UNIQUE key that seed files can target;
--   * no BEGIN/COMMIT: the runner owns the transaction.
--
-- Three things SQLite makes the author decide, which a server database decides
-- for you:
--
--   * There is no BIGSERIAL. Every id here is `id INTEGER NOT NULL` with
--     `PRIMARY KEY (id)`, which makes the column an alias for the table's
--     rowid: insert without it (or with NULL) and SQLite assigns the next
--     integer. AUTOINCREMENT is deliberately NOT used. Its only effect is to
--     stop a deleted row's id being reused, and it costs a write to
--     sqlite_sequence on every insert. Nothing in this app deletes a row: a
--     catalogue entry is retired with active = 0 and a saved census is kept.
--   * There is no DATE and no TIMESTAMPTZ. A date is TEXT in strict YYYY-MM-DD
--     and a timestamp is TEXT in ISO-8601 UTC to the second. Both shapes are
--     checked with GLOB, never with LIKE: `_` is a LIKE wildcard but an
--     ordinary character to GLOB, so the familiar `'____-__-__'` form silently
--     matches nothing and the column ends up with no check at all. A GLOB check
--     is only a shape check either way, so the semantic rule (a month is 01 to
--     12, a day is inside that month) is domain.NewDate's, where it can be
--     answered with a 400 instead of a 500.
--   * There is no BOOLEAN. A flag is INTEGER constrained to (0, 1), which is
--     what Go's database/sql binds a bool as and scans a bool back from.
--
-- One thing this file deliberately does NOT constrain: the ecosystem, kind,
-- severity and relation columns hold the app's own vocabularies, and none of
-- them carries an IN (...) CHECK. Those are semantic rules about scales this
-- app defines, and a semantic rule belongs in backend/domain where it can be
-- answered with a message naming the field. A column CHECK would answer it with
-- a driver error, and it would also make the shipped defaults uneditable in
-- ways the interface never asked for.

CREATE TABLE IF NOT EXISTS profiles (
    id          INTEGER NOT NULL,
    name        TEXT    NOT NULL,
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (name),
    CHECK (length(name) BETWEEN 1 AND 60),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The FK target for everything else must exist before anything else. This is
-- the only row any migration is allowed to insert; all other data comes from
-- db/seed/.
--
-- There is no sequence to fast-forward afterwards: an INTEGER PRIMARY KEY takes
-- its next value from max(rowid), so an explicit id = 1 needs no setval.
INSERT INTO profiles (id, name) VALUES (1, 'default')
ON CONFLICT (id) DO NOTHING;

-- The catalogue: one row per place a repository can declare a runtime version.
--
-- This table is the product. The detectors in backend/domain can read a dozen
-- file shapes, but a declaration is reported only if this table carries an
-- active row for it, so retiring a row here stops those rows appearing on the
-- next census with no code change. Changing a row's `kind` changes what it is
-- compared against; changing its `anchor_rank` changes which declaration the
-- rest of its group is stated relative to.
--
-- Reference-seeded, so it carries `source`. A row somebody has edited is
-- theirs: the next version's reference seed updates the rows that are still
-- 'seed' and never touches the rest.
--
-- kind is one of five, and the five are the whole of the "do not compare these"
-- rule:
--   dev-pin           a concrete version a developer's machine is told to use
--   build-fact        a concrete version something actually executes
--   consumer-claim    a range promised to whoever installs or imports this
--   language-minimum  the oldest language version the source is written against
--   toolchain-pin     a named tool pinned to a version
--
-- anchor_rank is CHECKed only for >= 1, not for an upper bound in this column.
-- The upper bound is a semantic rule about a scale this app defines, and it
-- lives in backend/domain.SiteUpdate.Validate where it can name the field.
CREATE TABLE IF NOT EXISTS version_site (
    id            INTEGER NOT NULL,
    profile_id    INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    code          TEXT    NOT NULL,
    ecosystem     TEXT    NOT NULL,
    kind          TEXT    NOT NULL,
    title         TEXT    NOT NULL,
    locator_hint  TEXT    NOT NULL,
    leaves_open   TEXT    NOT NULL,
    anchor_rank   INTEGER NOT NULL,
    active        INTEGER NOT NULL DEFAULT 1,
    source        TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, code),
    CHECK (active IN (0, 1)),
    CHECK (length(code) BETWEEN 1 AND 64),
    CHECK (length(ecosystem) BETWEEN 1 AND 32),
    CHECK (length(kind) BETWEEN 1 AND 32),
    CHECK (length(title) BETWEEN 1 AND 120),
    CHECK (length(locator_hint) BETWEEN 1 AND 120),
    CHECK (length(leaves_open) BETWEEN 1 AND 500),
    CHECK (anchor_rank >= 1),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The census's operational settings, one row per named setting.
--
-- These are not drawn from anywhere and are not presented as if they were. They
-- are round numbers picked so a census stays readable and so this app cannot be
-- made to hold an unbounded amount of text, and the interface labels every one
-- of them an editable default with no source. Reference-seeded, so they carry
-- provenance too.
CREATE TABLE IF NOT EXISTS census_setting (
    id           INTEGER NOT NULL,
    profile_id   INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    setting_key  TEXT    NOT NULL,
    label        TEXT    NOT NULL,
    unit         TEXT    NOT NULL,
    value_int    INTEGER NOT NULL,
    source       TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, setting_key),
    CHECK (length(setting_key) BETWEEN 1 AND 64),
    CHECK (length(label) BETWEEN 1 AND 120),
    CHECK (length(unit) BETWEEN 1 AND 24),
    CHECK (value_int >= 1),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- A saved census: the bundle that was read, kept verbatim, and the counts the
-- run produced. The bundle is kept because a census without the text it was
-- made from cannot be re-derived, and a figure nobody can re-derive is a figure
-- that has to be taken on trust.
CREATE TABLE IF NOT EXISTS census_report (
    id                   INTEGER NOT NULL,
    profile_id           INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    reference            TEXT    NOT NULL,
    title                TEXT    NOT NULL,
    root_label           TEXT    NOT NULL,
    taken_on             TEXT    NOT NULL,
    bundle_text          TEXT    NOT NULL,
    file_count           INTEGER NOT NULL,
    row_count            INTEGER NOT NULL,
    contradiction_count  INTEGER NOT NULL,
    drift_count          INTEGER NOT NULL,
    undecided_count      INTEGER NOT NULL,
    source               TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at           TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at           TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, reference),
    CHECK (length(reference) BETWEEN 1 AND 40),
    CHECK (length(title) BETWEEN 1 AND 120),
    CHECK (length(root_label) BETWEEN 1 AND 200),
    CHECK (length(bundle_text) BETWEEN 1 AND 4000000),
    CHECK (file_count >= 0),
    CHECK (row_count >= 0),
    CHECK (contradiction_count >= 0),
    CHECK (drift_count >= 0),
    CHECK (undecided_count >= 0),
    -- A date is TEXT here, so the column can only check the shape. GLOB, not
    -- LIKE: `_` is not a wildcard to GLOB. Comparing two dates in this form as
    -- text is correct because a fixed-width ISO date sorts in calendar order.
    CHECK (taken_on GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- One row of one saved census: one collapsed assertion.
--
-- The catalogue entry's title, kind, ecosystem and what it leaves open are
-- copied in rather than joined at read time, so a census keeps the words it was
-- produced under. Editing a catalogue entry changes what the NEXT census says,
-- never what an old one said. site_code still points at the catalogue, because
-- the row has to be able to say which entry it is and follow that entry if it
-- is renamed.
CREATE TABLE IF NOT EXISTS census_row (
    id                INTEGER NOT NULL,
    profile_id        INTEGER NOT NULL,
    census_id         INTEGER NOT NULL,
    row_no            INTEGER NOT NULL,
    site_code         TEXT    NOT NULL,
    ecosystem         TEXT    NOT NULL DEFAULT '',
    kind              TEXT    NOT NULL DEFAULT '',
    tool              TEXT    NOT NULL DEFAULT '',
    comparison_group  TEXT    NOT NULL DEFAULT '',
    raw_value         TEXT    NOT NULL DEFAULT '',
    normalised        TEXT    NOT NULL DEFAULT '',
    severity          INTEGER NOT NULL,
    relation          TEXT    NOT NULL DEFAULT '',
    undecided_reason  TEXT    NOT NULL DEFAULT '',
    file_count        INTEGER NOT NULL DEFAULT 0,
    site_title        TEXT    NOT NULL DEFAULT '',
    leaves_open       TEXT    NOT NULL DEFAULT '',
    note              TEXT    NOT NULL DEFAULT '',
    created_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, census_id, row_no),
    FOREIGN KEY (profile_id, census_id) REFERENCES census_report (profile_id, id) ON DELETE CASCADE,
    -- ON UPDATE CASCADE because site_code points at a NAME, not at a surrogate
    -- id, and a name is the thing a later version renames. Without it, a v2
    -- that renames a shipped catalogue code aborts its migration on every
    -- install that has saved a census mentioning that entry, and the server
    -- then refuses to start for good. ON DELETE stays RESTRICT: an entry a
    -- saved census was produced under is retired with active = 0, never
    -- removed underneath it.
    FOREIGN KEY (profile_id, site_code) REFERENCES version_site (profile_id, code)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    CHECK (row_no >= 1),
    CHECK (severity >= 0),
    CHECK (file_count >= 0),
    CHECK (length(site_code) BETWEEN 1 AND 64),
    CHECK (length(ecosystem) <= 32),
    CHECK (length(kind) <= 32),
    CHECK (length(tool) <= 64),
    CHECK (length(comparison_group) <= 128),
    CHECK (length(raw_value) <= 2000),
    CHECK (length(normalised) <= 500),
    CHECK (length(relation) <= 32),
    CHECK (length(undecided_reason) <= 32),
    CHECK (length(site_title) <= 120),
    CHECK (length(leaves_open) <= 500),
    CHECK (length(note) <= 500),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- Every place one collapsed assertion was actually written.
--
-- A row of the census is one assertion however many files make it, and the
-- count alone is not enough to act on: the point of the table is that a reader
-- can open the file. So the places are kept, in file order, rather than folded
-- into a number.
CREATE TABLE IF NOT EXISTS census_occurrence (
    id             INTEGER NOT NULL,
    profile_id     INTEGER NOT NULL,
    row_id         INTEGER NOT NULL,
    occurrence_no  INTEGER NOT NULL,
    path           TEXT    NOT NULL,
    line_no        INTEGER NOT NULL,
    locator        TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, row_id, occurrence_no),
    FOREIGN KEY (profile_id, row_id) REFERENCES census_row (profile_id, id) ON DELETE CASCADE,
    CHECK (occurrence_no >= 1),
    CHECK (line_no >= 0),
    CHECK (length(path) BETWEEN 1 AND 400),
    CHECK (length(locator) <= 120)
);

CREATE INDEX IF NOT EXISTS census_report_profile_date_idx ON census_report (profile_id, taken_on DESC, id DESC);
CREATE INDEX IF NOT EXISTS census_row_site_idx ON census_row (profile_id, site_code);
CREATE INDEX IF NOT EXISTS census_occurrence_row_idx ON census_occurrence (profile_id, row_id, occurrence_no);
