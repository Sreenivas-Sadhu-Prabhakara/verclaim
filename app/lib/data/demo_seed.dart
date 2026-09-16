/// The sample repository the browser demonstration carries.
///
/// It is the same bundle as db/seed/demo.sql, and
/// app/test/data/seed_parity_test.dart reads that file and asserts this app's
/// Dart evaluator produces exactly the rows the Go evaluator produced when the
/// seed was written -- the same codes, the same resolved sets, the same
/// relations, on the same lines.
///
/// It is self-evidently made up: the reference starts with DEMO-, and the
/// repository is called sample-storefront and does not exist.
///
/// Do not hand-edit.
library;

/// The reference the sample census is saved under.
const String demoReference = 'DEMO-0001';

/// The title the sample census is saved under.
const String demoTitle = 'Sample: a made-up storefront repository';

/// What the sample census was taken of.
const String demoRootLabel = 'sample-storefront';

/// The date the sample census was taken.
const String demoTakenOn = '2026-01-12';

/// The bundle the sample census was taken from, in the format `head` prints.
const String demoBundle = '''
==> .nvmrc <==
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
          node-version: \${{ matrix.node }}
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
''';
