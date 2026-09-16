#!/usr/bin/env bash
#
# check_explainer.sh — prove that the figures printed in the explainer are the
# figures this program produces.
#
# A page that shows arithmetic is only worth reading while the arithmetic is
# still true. So every figure in explainer/index.html that is meant to be
# reproducible carries a data-repro attribute naming what produces it, and this
# script starts the real server against the demo seed, asks the API for each of
# those things, and compares.
#
# Nothing here re-implements the calculation: every expected value is read back
# out of the running service, so a change in the Go code shows up as a mismatch
# rather than being quietly mirrored.
#
# The data-repro key forms:
#
#   catalogue:active                 how many catalogue entries are in use
#   catalogue:total                  how many the catalogue carries in all
#   site:<code>:kind                 that entry's kind
#   site:<code>:rank                 that entry's anchor rank
#   site:<code>:ecosystem            that entry's ecosystem
#   setting:<key>:value              one operational setting's value
#   census:<ref>:rows                a kept census's row count
#   census:<ref>:files               how many files it read
#   census:<ref>:contradictions      how many rows cannot both hold
#   census:<ref>:drift               how many disagree with their anchor
#   census:<ref>:undecided           how many could not be resolved
#   census:<ref>:r<N>:site           the Nth row's catalogue code
#   census:<ref>:r<N>:at             the Nth row's first anchor, as path:line
#   census:<ref>:r<N>:normalised     the Nth row's resolved set
#   census:<ref>:r<N>:relation       how the Nth row stands to its anchor
#   census:<ref>:r<N>:reason         why the Nth row could not be resolved
#   census:<ref>:r<N>:files          how many files make the Nth row
#
# Usage:
#   scripts/check_explainer.sh [--db PATH]
#
# With no --db it makes a throwaway SQLite file in a temporary directory and
# removes it again, so this needs nothing installed and nothing running. The
# database is migrated, reference-seeded and demo-seeded by the server itself,
# so an empty file (or no file at all) is the expected input.

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"

DB_PATH=""
while [ $# -gt 0 ]; do
  case "$1" in
    --db)   DB_PATH="${2:?--db needs a path}"; shift 2 ;;
    --db=*) DB_PATH="${1#*=}"; shift ;;
    *) echo "check_explainer.sh: unknown argument $1" >&2; exit 2 ;;
  esac
done

PAGE="explainer/index.html"
[ -f "$PAGE" ] || { echo "check_explainer.sh: $PAGE does not exist" >&2; exit 1; }

WORK=$(mktemp -d "${TMPDIR:-/tmp}/check-explainer-XXXXXX")
[ -n "$DB_PATH" ] || DB_PATH="$WORK/explainer.db"
SERVER_PID=""
cleanup() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" >/dev/null 2>&1
  [ -n "$SERVER_PID" ] && wait "$SERVER_PID" >/dev/null 2>&1
  rm -rf "$WORK"
  return 0
}
trap cleanup EXIT

echo "==> building the server"
go build -o "$WORK/server" ./backend/cmd/server

PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')

echo "==> starting it against the demo seed on port $PORT, database $DB_PATH"
"$WORK/server" --addr "127.0.0.1:${PORT}" --db "$DB_PATH" --seed=demo >"$WORK/server.log" 2>&1 &
SERVER_PID=$!

UP=0
for _ in $(seq 1 60); do
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then break; fi
  if curl -fsS "http://127.0.0.1:${PORT}/api/health" >/dev/null 2>&1; then UP=1; break; fi
  sleep 0.5
done
if [ "$UP" != 1 ]; then
  echo "check_explainer.sh: the server never came up" >&2
  sed 's/^/    /' "$WORK/server.log" >&2
  exit 1
fi

echo "==> comparing every data-repro figure on $PAGE"
python3 - "$PAGE" "http://127.0.0.1:${PORT}" <<'PY'
import json, re, sys, urllib.request
from html.parser import HTMLParser

page_path, base = sys.argv[1], sys.argv[2]


def get(path):
    with urllib.request.urlopen(base + path, timeout=15) as resp:
        return json.load(resp)


class ReproReader(HTMLParser):
    """Collects (key, text) for every element carrying data-repro."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack = []
        self.found = []

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag in ("br", "img", "hr", "meta", "link", "input"):
            return
        self.stack.append({"tag": tag, "key": a.get("data-repro"), "text": []})

    def handle_endtag(self, tag):
        for i in range(len(self.stack) - 1, -1, -1):
            if self.stack[i]["tag"] == tag:
                done = self.stack.pop(i)
                text = "".join(done["text"])
                for parent in self.stack:
                    parent["text"].append(text)
                if done["key"]:
                    self.found.append((done["key"].strip(), " ".join(text.split())))
                break

    def handle_data(self, data):
        if self.stack:
            self.stack[-1]["text"].append(data)


def normalise(value):
    """Compare on the digits: the page prefixes a rupee sign, the API does not."""
    return re.sub(r'[₹\s]', '', value)


sites = {s["code"]: s for s in get("/api/sites?includeRetired=true")["sites"]}
active = [s for s in sites.values() if s["active"]]
settings = {s["key"]: s for s in get("/api/settings")["settings"]}

censuses = {}
for summary in get("/api/censuses?limit=500")["censuses"]:
    censuses[summary["reference"]] = get("/api/censuses/%d" % summary["id"])


def resolve(key):
    """The live figure for one data-repro key, or a reason it has none."""
    parts = key.split(":")

    if parts == ["catalogue", "active"]:
        return str(len(active)), None
    if parts == ["catalogue", "total"]:
        return str(len(sites)), None

    if parts[0] == "site" and len(parts) == 3:
        row = sites.get(parts[1])
        if row is None:
            return None, "no catalogue entry with the code %r" % parts[1]
        field = {
            "kind": "kind",
            "rank": "anchorRank",
            "ecosystem": "ecosystem",
            "title": "title",
            "locator": "locator",
        }.get(parts[2])
        if field is None:
            return None, "unknown catalogue field %r" % parts[2]
        return str(row[field]), None

    if parts[0] == "setting" and len(parts) == 3 and parts[2] == "value":
        row = settings.get(parts[1])
        if row is None:
            return None, "no setting with the key %r" % parts[1]
        return str(row["valueInt"]), None

    if parts[0] == "census" and len(parts) >= 3:
        census = censuses.get(parts[1])
        if census is None:
            return None, "no kept census with the reference %r" % parts[1]
        if len(parts) == 3:
            field = {
                "rows": "rowCount",
                "files": "fileCount",
                "contradictions": "contradictionCount",
                "drift": "driftCount",
                "undecided": "undecidedCount",
                "title": "title",
                "root": "rootLabel",
            }.get(parts[2])
            if field is None:
                return None, "unknown census field %r" % parts[2]
            return str(census[field]), None
        if len(parts) == 4 and re.fullmatch(r"r\d+", parts[2]):
            n = int(parts[2][1:])
            rows = census["rows"]
            if n < 1 or n > len(rows):
                return None, "census %s has no row %d" % (parts[1], n)
            row = rows[n - 1]
            what = parts[3]
            if what == "at":
                occurrences = row["occurrences"]
                if not occurrences:
                    return None, "row %d is anchored nowhere" % n
                return "%s:%d" % (occurrences[0]["path"], occurrences[0]["line"]), None
            field = {
                "site": "siteCode",
                "normalised": "normalised",
                "relation": "relation",
                "reason": "undecidedReason",
                "files": "fileCount",
                "kind": "kind",
                "group": "group",
            }.get(what)
            if field is None:
                return None, "unknown row field %r" % what
            return str(row[field]), None

    return None, "the key names nothing this script knows how to look up"


with open(page_path, encoding="utf-8") as fh:
    reader = ReproReader()
    reader.feed(fh.read())

if not reader.found:
    print("no data-repro figure on the page: nothing has been reproduced")
    sys.exit(1)

bad = 0
for key, shown in reader.found:
    actual, why = resolve(key)
    if why is not None:
        print("FAIL  %-38s  %s" % (key, why))
        bad += 1
    elif normalise(shown) != normalise(actual):
        print("FAIL  %-38s  page says %r, the app produces %r" % (key, shown, actual))
        bad += 1
    else:
        print("ok    %-38s  %s" % (key, shown))

print("--- %d figure(s) checked, %d mismatched" % (len(reader.found), bad))
sys.exit(1 if bad else 0)
PY
