/// The catalogue the browser demonstration carries.
///
/// It is the same corpus as db/seed/reference.sql, because the demonstration
/// has no Go binary behind it. A copy that has drifted from db/seed is a page
/// that says something about a repository the product does not say, which is
/// the one thing a demonstration must never do, so
/// app/test/data/seed_parity_test.dart reads the SQL that ships and holds the
/// list below to it, field by field.
///
/// Every row here is an editable default with no citation. Nothing in it quotes
/// a documentation sentence, because a quote this app cannot show you next to
/// the claim is a quote you have to take on trust.
///
/// Do not hand-edit.
library;

import '../domain/models.dart';

/// The catalogue, in code order.
const List<Site> referenceSites = <Site>[
  Site(
    code: 'GO-DOCKER-IMAGE',
    ecosystem: Ecosystem.go,
    kind: Kind.buildFact,
    title: 'A golang base image in a Dockerfile',
    locator: 'the FROM line',
    leavesOpen:
        'It says which image this stage starts from. A Go binary is usually copied into a second, smaller stage, so the image named here is often the builder and not the thing that ships.',
    anchorRank: 30,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-MISE',
    ecosystem: Ecosystem.go,
    kind: Kind.devPin,
    title: 'A go entry in a mise [tools] table',
    locator: '[tools] go',
    leavesOpen:
        'Only the [tools] table is read, and the go command does not read it at all: go.mod decides which toolchain is fetched.',
    anchorRank: 16,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-MOD-LANGUAGE',
    ecosystem: Ecosystem.go,
    kind: Kind.languageMinimum,
    title: 'The go directive in go.mod',
    locator: 'the go directive',
    leavesOpen:
        'It is the language version the source is written against, and the lowest toolchain that will build it. It is not the toolchain that will be used: the toolchain directive and the installed go both outrank it.',
    anchorRank: 50,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-MOD-TOOLCHAIN',
    ecosystem: Ecosystem.go,
    kind: Kind.toolchainPin,
    title: 'The toolchain directive in go.mod',
    locator: 'the toolchain directive',
    leavesOpen:
        'It names the toolchain the go command fetches when the installed one is older. A machine with a newer Go installed uses that instead, so this row is a floor on the toolchain and not a statement of it.',
    anchorRank: 10,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-NETLIFY',
    ecosystem: Ecosystem.go,
    kind: Kind.buildFact,
    title: 'GO_VERSION in netlify.toml',
    locator: 'GO_VERSION',
    leavesOpen:
        'It is read by one hosting provider at build time. A value set in that provider\'s dashboard instead of in this file overrides it and is not visible here.',
    anchorRank: 34,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-TOOL-VERSIONS',
    ecosystem: Ecosystem.go,
    kind: Kind.devPin,
    title: 'A golang line in .tool-versions',
    locator: 'the golang or go entry',
    leavesOpen:
        'It is read by asdf and by mise, and not by the go command. A build driven by go.mod\'s own toolchain line ignores it.',
    anchorRank: 14,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-VERSION-FILE',
    ecosystem: Ecosystem.go,
    kind: Kind.devPin,
    title: 'The .go-version file',
    locator: 'the whole file',
    leavesOpen:
        'It says which Go a version manager selects in this directory. The go command itself reads go.mod, not this file, so the two can disagree without either being wrong.',
    anchorRank: 10,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'GO-WORKFLOW',
    ecosystem: Ecosystem.go,
    kind: Kind.buildFact,
    title: 'A go-version input in a GitHub Actions workflow',
    locator: 'go-version',
    leavesOpen:
        'It says what one step of one workflow asks for. setup-go will honour go.mod\'s own directives when asked to, and whether it was asked to is not stated in this input.',
    anchorRank: 32,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-DOCKER-IMAGE',
    ecosystem: Ecosystem.node,
    kind: Kind.buildFact,
    title: 'A node base image in a Dockerfile',
    locator: 'the FROM line',
    leavesOpen:
        'It says which image this stage starts from. Whether that stage is the one that ships, whether a later stage replaces the runtime, and whether the image is ever rebuilt are all outside the file.',
    anchorRank: 30,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-ENGINES',
    ecosystem: Ecosystem.node,
    kind: Kind.consumerClaim,
    title: 'The engines.node range in package.json',
    locator: 'engines.node',
    leavesOpen:
        'It is a claim made to whoever installs this package. Whether anything ever tested the oldest version in the range is a different question, and this row does not answer it.',
    anchorRank: 50,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-MISE',
    ecosystem: Ecosystem.node,
    kind: Kind.devPin,
    title: 'A node entry in a mise [tools] table',
    locator: '[tools] node',
    leavesOpen:
        'Only the [tools] table is read. A version set in an [env] table, in a task, or in a profile this app was not given is not seen, so a repository can select a different Node than this row reports.',
    anchorRank: 16,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-NETLIFY',
    ecosystem: Ecosystem.node,
    kind: Kind.buildFact,
    title: 'NODE_VERSION in netlify.toml',
    locator: 'NODE_VERSION',
    leavesOpen:
        'It is read by one hosting provider at build time. A value set in that provider\'s dashboard instead of in this file overrides it and is not visible here.',
    anchorRank: 34,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-NVMRC',
    ecosystem: Ecosystem.node,
    kind: Kind.devPin,
    title: 'The .nvmrc file',
    locator: 'the whole file',
    leavesOpen:
        'It says which Node a shell that reads .nvmrc will select in this directory. It does not say what any CI job runs, what any container image carries, or what versions the package promises its consumers.',
    anchorRank: 10,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-PACKAGE-MANAGER',
    ecosystem: Ecosystem.node,
    kind: Kind.toolchainPin,
    title: 'The packageManager pin in package.json',
    locator: 'packageManager',
    leavesOpen:
        'It pins a package manager, not a Node version. Corepack resolves the pin nearest the directory a command is run in, so two package.json files in one repository pinning different versions can both be in force.',
    anchorRank: 10,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-TOOL-VERSIONS',
    ecosystem: Ecosystem.node,
    kind: Kind.devPin,
    title: 'A nodejs line in .tool-versions',
    locator: 'the nodejs or node entry',
    leavesOpen:
        'It is read by asdf and by mise. A machine running neither selects its Node some other way, and nothing in this file says which way that is.',
    anchorRank: 14,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-VERSION-FILE',
    ecosystem: Ecosystem.node,
    kind: Kind.devPin,
    title: 'The .node-version file',
    locator: 'the whole file',
    leavesOpen:
        'Several tools read this file and several read .nvmrc instead; a repository carrying both has two answers to the same question, and which one applies depends on the tool a person happens to run.',
    anchorRank: 12,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-VOLTA',
    ecosystem: Ecosystem.node,
    kind: Kind.devPin,
    title: 'The volta.node pin in package.json',
    locator: 'volta.node',
    leavesOpen:
        'Volta pins the Node a shell in this directory uses. It says nothing about CI, containers, or what the published package claims to support.',
    anchorRank: 18,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'NODE-WORKFLOW',
    ecosystem: Ecosystem.node,
    kind: Kind.buildFact,
    title: 'A node-version input in a GitHub Actions workflow',
    locator: 'node-version',
    leavesOpen:
        'It says what one step of one workflow asks for. Whether that workflow runs on the branch that ships, and whether the job it is in is required, are not stated in the file.',
    anchorRank: 32,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-DOCKER-IMAGE',
    ecosystem: Ecosystem.python,
    kind: Kind.buildFact,
    title: 'A python base image in a Dockerfile',
    locator: 'the FROM line',
    leavesOpen:
        'It says which image this stage starts from. Whether that stage is the one that ships, and whether the image is ever rebuilt, are outside the file.',
    anchorRank: 30,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-MISE',
    ecosystem: Ecosystem.python,
    kind: Kind.devPin,
    title: 'A python entry in a mise [tools] table',
    locator: '[tools] python',
    leavesOpen:
        'Only the [tools] table is read. A version set in an [env] table, in a task, or in a profile this app was not given is not seen.',
    anchorRank: 16,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-NETLIFY',
    ecosystem: Ecosystem.python,
    kind: Kind.buildFact,
    title: 'PYTHON_VERSION in netlify.toml',
    locator: 'PYTHON_VERSION',
    leavesOpen:
        'It is read by one hosting provider at build time. A value set in that provider\'s dashboard instead of in this file overrides it and is not visible here.',
    anchorRank: 34,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-REQUIRES-PYTHON',
    ecosystem: Ecosystem.python,
    kind: Kind.consumerClaim,
    title: 'requires-python in pyproject.toml',
    locator: '[project] requires-python',
    leavesOpen:
        'It is a claim made to whoever installs this package. Whether any test ever ran on the oldest interpreter in the range is a different question, and this row does not answer it.',
    anchorRank: 50,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-SETUP-CFG',
    ecosystem: Ecosystem.python,
    kind: Kind.consumerClaim,
    title: 'python_requires in setup.cfg',
    locator: '[options] python_requires',
    leavesOpen:
        'A project that carries both setup.cfg and pyproject.toml has two declared ranges, and which one the installer reads depends on the build backend, which is not stated here.',
    anchorRank: 52,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-TOOL-VERSIONS',
    ecosystem: Ecosystem.python,
    kind: Kind.devPin,
    title: 'A python line in .tool-versions',
    locator: 'the python entry',
    leavesOpen:
        'It is read by asdf and by mise. A machine running neither selects its interpreter some other way, and nothing in this file says which way that is.',
    anchorRank: 14,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-VERSION-FILE',
    ecosystem: Ecosystem.python,
    kind: Kind.devPin,
    title: 'The .python-version file',
    locator: 'the whole file',
    leavesOpen:
        'It says which interpreter pyenv or a compatible tool selects in this directory. It says nothing about CI, about containers, or about the range the package claims to support.',
    anchorRank: 10,
    active: true,
    source: Source.seed,
  ),
  Site(
    code: 'PY-WORKFLOW',
    ecosystem: Ecosystem.python,
    kind: Kind.buildFact,
    title: 'A python-version input in a GitHub Actions workflow',
    locator: 'python-version',
    leavesOpen:
        'It says what one step of one workflow asks for. A workflow that computes its matrix elsewhere resolves this input at run time, and the file cannot say what it will be.',
    anchorRank: 32,
    active: true,
    source: Source.seed,
  ),
];

/// The census settings, in key order. Four round numbers that keep a census
/// readable and bound what this app will hold in memory; they are drawn from
/// nothing and the interface labels every one of them an editable default with
/// no source.
const List<Setting> referenceSettings = <Setting>[
  Setting(
    key: 'excerpt_chars',
    label: 'Characters of a declaration quoted back',
    unit: 'characters',
    valueInt: 120,
    source: Source.seed,
  ),
  Setting(
    key: 'max_file_bytes',
    label: 'Largest file it will read',
    unit: 'bytes',
    valueInt: 400000,
    source: Source.seed,
  ),
  Setting(
    key: 'max_files_per_census',
    label: 'Most files one census reads',
    unit: 'files',
    valueInt: 400,
    source: Source.seed,
  ),
  Setting(
    key: 'max_rows_per_census',
    label: 'Most rows one census carries',
    unit: 'rows',
    valueInt: 500,
    source: Source.seed,
  ),
];
