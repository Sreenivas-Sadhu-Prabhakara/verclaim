# verclaim

Every place your repository declares a version of Node.js, Python or Go, in one
table: normalised into the same shape, each row stated against one declaration
per comparison group, with identical declarations collapsed into a single row
that carries a file count.

It is one Go binary with two ways to run it. Point it at a directory and it
prints the table; start it with none and it serves a JSON API on localhost. Both
read the same catalogue, out of one SQLite file it makes for you.

Nothing it does reaches a network. It performs no registry lookup and does not
know which versions exist, which are still supported, or which one is newest.
Every answer it gives comes out of the files it was given.

## Run it

```
go run ./backend/cmd/server .
```

One line per row, in the shape editors and scripts already understand, with the
catalogue entry, what the declaration resolves to, how it stands to its group's
anchor, and what it does not settle:

```
node — anchor .nvmrc:1 = 20.11.1 up to 20.11.2 (NODE-NVMRC, dev pin)
.nvmrc:1: agreed     NODE-NVMRC  20.11.1 up to 20.11.2  (dev pin)
package.json:6: conflict   NODE-ENGINES  >= 22.0.0  (consumer claim)
        | engines.node: >=22
        site:        The engines.node range in package.json
        excludes: this site allows >= 22.0.0 and the anchor declares 20.11.1 up to 20.11.2; the two sets share no version
        leaves open: It is a claim made to whoever installs this package. Whether anything ever tested the oldest version in the range is a different question, and this row does not answer it.
```

It exits `0` when every resolved row agrees with its anchor, `1` when a
contradiction or a drift row was found, and `2` when it could not do the job at
all. An undecided row does not change the exit status: it is the program saying
it does not know, and failing a build on that would be pretending a blind spot
is your defect.

It also reads a bundle on standard input, in the format `head` prints:

```
head -n 2000 .nvmrc package.json go.mod .github/workflows/*.yml | go run ./backend/cmd/server -
```

Serve the JSON API instead:

```
go run ./backend/cmd/server
```

The browser interface is built separately, by `scripts/build-web.sh`, which
writes the published page into `docs/`. The binary serves whatever has been
copied into `backend/cmd/server/webdist/`, and what is checked in there is a
placeholder page that says so, so a fresh clone serves the API and nothing else.

There is nothing to install and nothing to start first. The database is a single
file, created on the first run under your own config directory
(`~/Library/Application Support/verclaim/verclaim.db` on macOS,
`~/.config/verclaim/` on Linux); `--db /some/other/path.db` puts it wherever you
like.

The server applies any unapplied migrations, applies the reference seed, and only
then does anything else. A start that cannot migrate or seed exits non-zero
rather than working against a schema it is not sure of.

To save a copy of your data, copy that file while nothing is running. There is no
import and no restore button, so this is a copy you make and keep.

To fill the database with a sample census for a first look:

```
go run ./backend/cmd/server --seed=demo
```

The census it puts there is labelled `DEMO-`, the repository behind it is made up
and does not exist, and the interface keeps a SAMPLE banner up while it is
present. `DEMO-` is reserved: a census you keep yourself is refused if its
reference starts with it, so nothing of yours is ever shown to you as made up.

## The catalogue

`db/seed/reference.sql` is the product. It carries one row per place a version
can be declared — twenty-six of them across three ecosystems — and each row says
where the declaration sits, what kind of assertion it is, how authoritative it
is, and what a row read out of it does **not** settle.

Every row is an **editable default with no citation**. Nothing in the catalogue
quotes a documentation sentence, deliberately: a quotation this app cannot show
you next to the claim is one you would have to take on trust, and a citation
nobody can check is worse than none. What each row carries instead is checkable
by hand — the file shape and the place inside it, a classification you can
disagree with, and a plain statement of the limits of what it tells you.

The kind is what stops this tool inventing conflicts:

| Kind | Class | Example |
|------|-------|---------|
| dev pin | concrete | `.nvmrc`, `.python-version`, a `.tool-versions` line |
| build fact | concrete | a `FROM node:` tag, a `setup-go` step |
| consumer claim | declared range | `engines.node`, `requires-python` |
| language minimum | declared range | the `go` directive in `go.mod` |
| toolchain pin | a named tool | `packageManager`, `toolchain go1.25.13` |

A toolchain pin is compared only with a pin of the same tool. A concrete version
and a declared range are compared through "does this one fall inside that one",
never through "are these equal". Two concrete versions that differ are drift and
not a conflict: a build matrix runs several on purpose.

Severity is a four-level scale, and the level that fires rarely is level one:

| Level | Meaning |
|-------|---------|
| 1 | two comparable declarations that cannot both hold |
| 2 | two comparable declarations that disagree and can both hold |
| 3 | a declaration whose value cannot be resolved from the files |
| 4 | a declaration that agrees with its group's anchor |

The catalogue is yours. Re-classify an entry, re-rank which file is
authoritative, or switch one off in the interface, and that row is marked as
yours, permanently: a later version can correct an entry you never touched and
will never overwrite one you chose. A detector with no active entry in the
catalogue reports nothing at all, so switching an entry off stops its rows on
the very next census.

## The two seed layers

`db/seed/reference.sql` is applied on every start. Each row it writes is marked
`source = 'seed'`, and the moment you change an entry through the app that row is
marked `source = 'user'` and the seed never touches it again.

`db/seed/demo.sql` is one made-up repository and the census this program produced
for it, applied only under `--seed=demo`. The rows in it are not typed out by
hand: they are the evaluator's own output, and the test suite re-derives them
from the stored bundle on every run.

## Layout

```
backend/domain/     the detectors, the version grammar and the census: no SQL driver, no net/http, no database/sql
backend/store/      SQLite, migrations and seeding
backend/api/        HTTP handlers, request shapes, validation
backend/cmd/server/ flags, wiring, the directory walk, and the command-line mode
db/migrations/      numbered SQL, forward only, applied in one transaction each
db/seed/            reference.sql and demo.sql
app/                the browser interface
explainer/          the page that shows how the comparison is done, in full
docs/               the built demonstration and its landing page
scripts/            verify.sh, test.sh, build-web.sh, check_explainer.sh
```

`scripts/verify.sh` is the gate: Go, Flutter, the built page in a real browser,
the migrations and both seeds against a throwaway SQLite file, and both
reader-facing pages. It prints `ALL VERIFY GREEN` only when every check passes.

## Honest limits

<!-- limits:start -->
- verclaim reads the files you give it and says what each one declares. It cannot tell you which declaration your build actually obeys.
- It resolves a version only where the text is a version. A moving tag, an untagged image, a digest and every workflow expression are reported as undecided with the reason, and nothing here guesses what they will resolve to.
- It reads a GitHub Actions workflow with a line scanner and not a YAML parser, so an input written as a block scalar, or nested somewhere the scanner does not follow, is not seen at all.
- It reads a `package.json` with a JSON parser and stops where the JSON stops. A file that is not valid JSON -- truncated by a `head` or carrying a trailing comma -- yields the declarations before the syntax error and is then named as a file this census only partly read.
- It reads `requires-python` and `python_requires` with Python's own grammar (PEP 440) and an npm range with npm's, so `>3.9` admits 3.9.18 in a `pyproject.toml` and `>18` excludes every 18.x in a `package.json`. A Python specifier PEP 440 does not define, including a bare version with no operator, is reported as unreadable rather than read as npm's.
- It knows the file shapes in its own catalogue and no others, so a repository it finds nothing in is one it read nothing out of, not one that has nothing to find.
- It makes no request to any network. It does not know which versions exist, which are still supported, or which one is newest.
- It does not implement the whole of semantic versioning: a pre-release suffix is dropped and the release part kept, so two pre-releases of one version are not put in order.
- It changes nothing. There is no fix, no rewrite and no pull request: it reads the files and tells you, and the editing is yours.
- Your bundles and your kept censuses live in one SQLite file on your own machine. Nothing here copies it anywhere, so copying that file is your job.
<!-- limits:end -->

## Licence

MIT. See `LICENSE`.
