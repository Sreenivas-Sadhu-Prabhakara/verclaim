-- Reference seed: the catalogue this app is.
--
-- Applied on EVERY start, inside its own transaction, after all migrations.
--
-- The provenance rule, which every statement below follows exactly:
--
--   INSERT ... VALUES (..., 'seed')
--   ON CONFLICT (<natural key>) DO UPDATE
--      SET <value columns>
--    WHERE <table>.source = 'seed';
--
-- The WHERE clause is on the TARGET TABLE's source, not EXCLUDED.source. That
-- is what makes a row somebody edited untouchable: any write through the app
-- sets source = 'user', and this statement then never reaches it again.
--
-- The DO UPDATE SET list never assigns source, and never assigns updated_at or
-- active:
--   * source, because a 'seed' row must stay 'seed' and a 'user' row is not
--     reached at all;
--   * updated_at, because it records somebody's edits, and re-applying an
--     unchanged seed must leave every value identical (the idempotency gate
--     compares values row by row, not just counts);
--   * active, because a retired entry must stay retired. The seed must not
--     switch an entry back on that somebody switched off.
--
-- PROVENANCE OF THE CATALOGUE ITSELF.
--
-- Every row below is an EDITABLE DEFAULT WITH NO CITATION, and the explainer
-- says so on the page. Nothing here quotes a documentation sentence, because a
-- quote this app cannot show you next to the claim is a quote you have to take
-- on trust, and a citation nobody can check is worse than none. What each row
-- carries instead is: the file shape and the place inside it, which you can
-- verify by opening the file; a classification, which you can disagree with and
-- change; and a plain statement of what a row read out of that place does NOT
-- settle, which is the part a version checker normally leaves out.
--
-- The anchor ranks are a judgement and nothing more. They say which declaration
-- the rest of a group is stated relative to, they are ordered so that a
-- concrete version outranks a declared range, and a reader whose real authority
-- is the Dockerfile changes one number and every row restates itself.
--
-- census_setting is the other kind of default entirely: four round numbers that
-- keep a census readable and bound what this app will hold in memory. They are
-- drawn from nothing, they are labelled in the interface as editable defaults
-- with no source, and no screen presents them as researched.


INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-NVMRC', 'node', 'dev-pin', 'The .nvmrc file',
        'the whole file',
        'It says which Node a shell that reads .nvmrc will select in this directory. It does not say what any CI job runs, what any container image carries, or what versions the package promises its consumers.', 10, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-VERSION-FILE', 'node', 'dev-pin', 'The .node-version file',
        'the whole file',
        'Several tools read this file and several read .nvmrc instead; a repository carrying both has two answers to the same question, and which one applies depends on the tool a person happens to run.', 12, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-TOOL-VERSIONS', 'node', 'dev-pin', 'A nodejs line in .tool-versions',
        'the nodejs or node entry',
        'It is read by asdf and by mise. A machine running neither selects its Node some other way, and nothing in this file says which way that is.', 14, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-MISE', 'node', 'dev-pin', 'A node entry in a mise [tools] table',
        '[tools] node',
        'Only the [tools] table is read. A version set in an [env] table, in a task, or in a profile this app was not given is not seen, so a repository can select a different Node than this row reports.', 16, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-VOLTA', 'node', 'dev-pin', 'The volta.node pin in package.json',
        'volta.node',
        'Volta pins the Node a shell in this directory uses. It says nothing about CI, containers, or what the published package claims to support.', 18, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-ENGINES', 'node', 'consumer-claim', 'The engines.node range in package.json',
        'engines.node',
        'It is a claim made to whoever installs this package. Whether anything ever tested the oldest version in the range is a different question, and this row does not answer it.', 50, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-PACKAGE-MANAGER', 'node', 'toolchain-pin', 'The packageManager pin in package.json',
        'packageManager',
        'It pins a package manager, not a Node version. Corepack resolves the pin nearest the directory a command is run in, so two package.json files in one repository pinning different versions can both be in force.', 10, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-DOCKER-IMAGE', 'node', 'build-fact', 'A node base image in a Dockerfile',
        'the FROM line',
        'It says which image this stage starts from. Whether that stage is the one that ships, whether a later stage replaces the runtime, and whether the image is ever rebuilt are all outside the file.', 30, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-WORKFLOW', 'node', 'build-fact', 'A node-version input in a GitHub Actions workflow',
        'node-version',
        'It says what one step of one workflow asks for. Whether that workflow runs on the branch that ships, and whether the job it is in is required, are not stated in the file.', 32, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'NODE-NETLIFY', 'node', 'build-fact', 'NODE_VERSION in netlify.toml',
        'NODE_VERSION',
        'It is read by one hosting provider at build time. A value set in that provider''s dashboard instead of in this file overrides it and is not visible here.', 34, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-VERSION-FILE', 'python', 'dev-pin', 'The .python-version file',
        'the whole file',
        'It says which interpreter pyenv or a compatible tool selects in this directory. It says nothing about CI, about containers, or about the range the package claims to support.', 10, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-TOOL-VERSIONS', 'python', 'dev-pin', 'A python line in .tool-versions',
        'the python entry',
        'It is read by asdf and by mise. A machine running neither selects its interpreter some other way, and nothing in this file says which way that is.', 14, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-MISE', 'python', 'dev-pin', 'A python entry in a mise [tools] table',
        '[tools] python',
        'Only the [tools] table is read. A version set in an [env] table, in a task, or in a profile this app was not given is not seen.', 16, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-REQUIRES-PYTHON', 'python', 'consumer-claim', 'requires-python in pyproject.toml',
        '[project] requires-python',
        'It is a claim made to whoever installs this package. Whether any test ever ran on the oldest interpreter in the range is a different question, and this row does not answer it.', 50, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-SETUP-CFG', 'python', 'consumer-claim', 'python_requires in setup.cfg',
        '[options] python_requires',
        'A project that carries both setup.cfg and pyproject.toml has two declared ranges, and which one the installer reads depends on the build backend, which is not stated here.', 52, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-DOCKER-IMAGE', 'python', 'build-fact', 'A python base image in a Dockerfile',
        'the FROM line',
        'It says which image this stage starts from. Whether that stage is the one that ships, and whether the image is ever rebuilt, are outside the file.', 30, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-WORKFLOW', 'python', 'build-fact', 'A python-version input in a GitHub Actions workflow',
        'python-version',
        'It says what one step of one workflow asks for. A workflow that computes its matrix elsewhere resolves this input at run time, and the file cannot say what it will be.', 32, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'PY-NETLIFY', 'python', 'build-fact', 'PYTHON_VERSION in netlify.toml',
        'PYTHON_VERSION',
        'It is read by one hosting provider at build time. A value set in that provider''s dashboard instead of in this file overrides it and is not visible here.', 34, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-VERSION-FILE', 'go', 'dev-pin', 'The .go-version file',
        'the whole file',
        'It says which Go a version manager selects in this directory. The go command itself reads go.mod, not this file, so the two can disagree without either being wrong.', 10, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-TOOL-VERSIONS', 'go', 'dev-pin', 'A golang line in .tool-versions',
        'the golang or go entry',
        'It is read by asdf and by mise, and not by the go command. A build driven by go.mod''s own toolchain line ignores it.', 14, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-MISE', 'go', 'dev-pin', 'A go entry in a mise [tools] table',
        '[tools] go',
        'Only the [tools] table is read, and the go command does not read it at all: go.mod decides which toolchain is fetched.', 16, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-MOD-LANGUAGE', 'go', 'language-minimum', 'The go directive in go.mod',
        'the go directive',
        'It is the language version the source is written against, and the lowest toolchain that will build it. It is not the toolchain that will be used: the toolchain directive and the installed go both outrank it.', 50, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-MOD-TOOLCHAIN', 'go', 'toolchain-pin', 'The toolchain directive in go.mod',
        'the toolchain directive',
        'It names the toolchain the go command fetches when the installed one is older. A machine with a newer Go installed uses that instead, so this row is a floor on the toolchain and not a statement of it.', 10, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-DOCKER-IMAGE', 'go', 'build-fact', 'A golang base image in a Dockerfile',
        'the FROM line',
        'It says which image this stage starts from. A Go binary is usually copied into a second, smaller stage, so the image named here is often the builder and not the thing that ships.', 30, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-WORKFLOW', 'go', 'build-fact', 'A go-version input in a GitHub Actions workflow',
        'go-version',
        'It says what one step of one workflow asks for. setup-go will honour go.mod''s own directives when asked to, and whether it was asked to is not stated in this input.', 32, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';

INSERT INTO version_site (profile_id, code, ecosystem, kind, title, locator_hint, leaves_open, anchor_rank, source)
VALUES (1, 'GO-NETLIFY', 'go', 'build-fact', 'GO_VERSION in netlify.toml',
        'GO_VERSION',
        'It is read by one hosting provider at build time. A value set in that provider''s dashboard instead of in this file overrides it and is not visible here.', 34, 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET ecosystem    = EXCLUDED.ecosystem,
       kind         = EXCLUDED.kind,
       title        = EXCLUDED.title,
       locator_hint = EXCLUDED.locator_hint,
       leaves_open  = EXCLUDED.leaves_open,
       anchor_rank  = EXCLUDED.anchor_rank
 WHERE version_site.source = 'seed';



INSERT INTO census_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_file_bytes', 'Largest file it will read', 'bytes', 400000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE census_setting.source = 'seed';

INSERT INTO census_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_files_per_census', 'Most files one census reads', 'files', 400, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE census_setting.source = 'seed';

INSERT INTO census_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_rows_per_census', 'Most rows one census carries', 'rows', 500, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE census_setting.source = 'seed';

INSERT INTO census_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'excerpt_chars', 'Characters of a declaration quoted back', 'characters', 120, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE census_setting.source = 'seed';
