-- Demo seed: one made-up repository and the census this app produced for it,
-- so a first run, a screenshot and the explainer's worked example have something
-- to show.
--
-- Applied ONLY when the server is started with --seed=demo, after the reference
-- seed. With no --seed=demo these tables stay empty.
--
-- Every row is self-evidently fictional: the reference starts with DEMO-, the
-- repository is called sample-storefront and does not exist, and the interface
-- shows a SAMPLE marker while any of these rows are present. A demo row
-- presented as real is a false claim.
--
-- These rows are source = 'user'. They stand for somebody's own repository, not
-- for shipped defaults, so the reference seed never treats them as its own.
--
-- The rows below are not typed out by hand. They are what backend/domain's
-- evaluator produces for the bundle stored beside them, and TestDemoSeed in
-- backend/store re-derives them from that stored text on every run: if the
-- evaluator changes and this file does not, the suite goes red rather than the
-- sample quietly becoming a fiction about what the app does.
--
-- The catalogue entry's title and what it leaves open are joined out of
-- version_site rather than repeated here, so the sample cannot drift from the
-- corpus that ships.

INSERT INTO census_report (profile_id, reference, title, root_label, taken_on, bundle_text,
                           file_count, row_count, contradiction_count, drift_count,
                           undecided_count, source)
VALUES (1, 'DEMO-0001', 'Sample: a made-up storefront repository', 'sample-storefront',
        '2026-01-12',
        '==> .nvmrc <==
20.11.1

==> .python-version <==
3.12.4

==> package.json <==
{
  "name": "sample-storefront",
  "private": true,
  "packageManager": "pnpm@10.28.1",
  "engines": {
    "node": ">=22"
  }
}

==> web/package.json <==
{
  "name": "sample-storefront-web",
  "packageManager": "pnpm@9.14.2"
}

==> Dockerfile <==
# Sample data: this image is made up.
FROM node:lts-alpine AS build
WORKDIR /app

==> .github/workflows/ci.yml <==
name: sample ci
jobs:
  build:
    steps:
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.node }}
      - uses: actions/setup-python@v5
        with:
          python-version: "3.12"
      - uses: actions/setup-go@v5
        with:
          go-version: 1.25.1

==> go.mod <==
module example.invalid/sample-storefront

go 1.25.0

toolchain go1.25.13

==> tools/go.mod <==
module example.invalid/sample-storefront/tools

go 1.25.0

==> pyproject.toml <==
[project]
name = "sample-storefront-jobs"
requires-python = ">=3.10"
',
        9, 12, 1, 2, 2, 'user')
ON CONFLICT (profile_id, reference) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 1, 'NODE-NVMRC', 'node', 'dev-pin', '',
       'node', '20.11.1', '20.11.1 up to 20.11.2', 4, 'anchor',
       '', 1, vs.title, vs.leaves_open, 'every other row in node is stated against this one'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'NODE-NVMRC'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, '.nvmrc', 1, 'the whole file'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 1
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 2, 'NODE-ENGINES', 'node', 'consumer-claim', '',
       'node', '>=22', '>= 22.0.0', 1, 'excludes',
       '', 1, vs.title, vs.leaves_open, 'this site allows >= 22.0.0 and the anchor declares 20.11.1 up to 20.11.2; the two sets share no version'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'NODE-ENGINES'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'package.json', 6, 'engines.node'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 2
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 3, 'NODE-DOCKER-IMAGE', 'node', 'build-fact', '',
       'node', 'lts-alpine', '', 3, 'undecided',
       'floating-tag', 1, vs.title, vs.leaves_open, 'the value reads "lts-alpine", and that is a name that moves, so it is not a version'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'NODE-DOCKER-IMAGE'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'Dockerfile', 2, 'FROM node'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 3
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 4, 'NODE-WORKFLOW', 'node', 'build-fact', '',
       'node', '${{ matrix.node }}', '', 3, 'undecided',
       'ci-expression', 1, vs.title, vs.leaves_open, 'the value reads "${{ matrix.node }}", and that is a CI expression, resolved only when the workflow runs'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'NODE-WORKFLOW'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, '.github/workflows/ci.yml', 7, 'node-version'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 4
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 5, 'NODE-PACKAGE-MANAGER', 'node', 'toolchain-pin', 'pnpm',
       'node/pnpm', 'pnpm@10.28.1', '10.28.1 up to 10.28.2', 4, 'anchor',
       '', 1, vs.title, vs.leaves_open, 'every other row in node/pnpm is stated against this one'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'NODE-PACKAGE-MANAGER'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'package.json', 4, 'packageManager'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 5
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 6, 'NODE-PACKAGE-MANAGER', 'node', 'toolchain-pin', 'pnpm',
       'node/pnpm', 'pnpm@9.14.2', '9.14.2 up to 9.14.3', 2, 'differs',
       '', 1, vs.title, vs.leaves_open, 'this site declares 9.14.2 up to 9.14.3 and the anchor declares 10.28.1 up to 10.28.2; both can hold at once, so this is a difference and not a conflict'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'NODE-PACKAGE-MANAGER'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'web/package.json', 3, 'packageManager'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 6
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 7, 'PY-VERSION-FILE', 'python', 'dev-pin', '',
       'python', '3.12.4', '3.12.4 up to 3.12.5', 4, 'anchor',
       '', 1, vs.title, vs.leaves_open, 'every other row in python is stated against this one'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'PY-VERSION-FILE'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, '.python-version', 1, 'the whole file'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 7
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 8, 'PY-WORKFLOW', 'python', 'build-fact', '',
       'python', '"3.12"', '3.12.0 up to 3.13.0', 2, 'differs',
       '', 1, vs.title, vs.leaves_open, 'this site declares 3.12.0 up to 3.13.0 and the anchor declares 3.12.4 up to 3.12.5; both can hold at once, so this is a difference and not a conflict'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'PY-WORKFLOW'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, '.github/workflows/ci.yml', 10, 'python-version'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 8
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 9, 'PY-REQUIRES-PYTHON', 'python', 'consumer-claim', '',
       'python', '">=3.10"', '>= 3.10.0', 4, 'admits',
       '', 1, vs.title, vs.leaves_open, 'this range is >= 3.10.0, and the anchor''s 3.12.4 up to 3.12.5 is inside it'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'PY-REQUIRES-PYTHON'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'pyproject.toml', 3, '[project] requires-python'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 9
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 10, 'GO-WORKFLOW', 'go', 'build-fact', '',
       'go', '1.25.1', '1.25.1 up to 1.25.2', 4, 'anchor',
       '', 1, vs.title, vs.leaves_open, 'every other row in go is stated against this one'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'GO-WORKFLOW'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, '.github/workflows/ci.yml', 13, 'go-version'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 10
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 11, 'GO-MOD-LANGUAGE', 'go', 'language-minimum', '',
       'go', '1.25.0', '>= 1.25.0', 4, 'admits',
       '', 2, vs.title, vs.leaves_open, 'this range is >= 1.25.0, and the anchor''s 1.25.1 up to 1.25.2 is inside it'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'GO-MOD-LANGUAGE'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'go.mod', 3, 'the go directive'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 11
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 2, 'tools/go.mod', 3, 'the go directive'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 11
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;

INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind, tool,
                        comparison_group, raw_value, normalised, severity, relation,
                        undecided_reason, file_count, site_title, leaves_open, note)
SELECT 1, cr.id, 12, 'GO-MOD-TOOLCHAIN', 'go', 'toolchain-pin', 'go-toolchain',
       'go/go-toolchain', 'go1.25.13', '1.25.13 up to 1.25.14', 4, 'anchor',
       '', 1, vs.title, vs.leaves_open, 'every other row in go/go-toolchain is stated against this one'
  FROM census_report cr, version_site vs
 WHERE cr.profile_id = 1 AND cr.reference = 'DEMO-0001'
   AND vs.profile_id = 1 AND vs.code = 'GO-MOD-TOOLCHAIN'
ON CONFLICT (profile_id, census_id, row_no) DO NOTHING;

INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
SELECT 1, row.id, 1, 'go.mod', 5, 'the toolchain directive'
  FROM census_row row
  JOIN census_report cr ON cr.profile_id = row.profile_id AND cr.id = row.census_id
 WHERE row.profile_id = 1 AND cr.reference = 'DEMO-0001' AND row.row_no = 12
ON CONFLICT (profile_id, row_id, occurrence_no) DO NOTHING;
