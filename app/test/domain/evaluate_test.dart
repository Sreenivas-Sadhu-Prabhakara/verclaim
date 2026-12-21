import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/reference_seed.dart';
import 'package:verclaim_app/domain/detect.dart';
import 'package:verclaim_app/domain/evaluate.dart';
import 'package:verclaim_app/domain/models.dart';

/// The census the browser demonstration runs, held to the same properties the
/// Go suite holds its own evaluator to.
Census run(List<InputFile> files) => evaluate(
      files,
      'example',
      referenceSites,
      CensusSettings.from(referenceSettings),
    );

CensusRow rowFor(Census census, String code) =>
    census.rows.firstWhere((r) => r.siteCode == code);

void main() {
  test('a repository where everything agrees produces no conflict and no drift', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '22.9.0\n'),
      const InputFile(
          path: 'package.json', content: '{ "engines": { "node": ">=22" } }\n'),
      const InputFile(path: 'Dockerfile', content: 'FROM node:22.9.0-alpine\n'),
    ]);
    expect(census.countAt(Severity.contradiction), 0);
    expect(census.countAt(Severity.drift), 0);
    expect(census.countAt(Severity.undecided), 0);
    expect(census.rows.length, 3);
    expect(census.nothingDeclared, isFalse);
  });

  test('a concrete version outside a declared range is the contradiction', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '20.11.1\n'),
      const InputFile(
          path: 'package.json', content: '{ "engines": { "node": ">=22" } }\n'),
    ]);
    final row = rowFor(census, siteNodeEngines);
    expect(row.relation, Relation.excludes);
    expect(row.severity, Severity.contradiction);
    expect(row.note, contains('share no version'));
  });

  test('two concrete versions that differ are drift, not a conflict', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '22.9.0\n'),
      const InputFile(
          path: '.github/workflows/ci.yml', content: '          node-version: 20.11.1\n'),
    ]);
    expect(rowFor(census, siteNodeWorkflow).severity, Severity.drift);
    expect(census.countAt(Severity.contradiction), 0);
  });

  test('a go directive is a floor and not an exact version', () {
    final census = run(<InputFile>[
      const InputFile(path: 'go.mod', content: 'module x\n\ngo 1.25.0\n'),
      const InputFile(
          path: '.github/workflows/ci.yml', content: '          go-version: 1.25.1\n'),
    ]);
    final row = rowFor(census, siteGoModLanguage);
    expect(row.normalised, '>= 1.25.0');
    expect(row.severity, Severity.agreed);
  });

  test('a toolchain pin is never compared with the language minimum beside it', () {
    final census = run(<InputFile>[
      const InputFile(
          path: 'go.mod', content: 'module x\n\ngo 1.21.0\n\ntoolchain go1.25.13\n'),
    ]);
    expect(census.countAt(Severity.contradiction), 0);
    expect(census.countAt(Severity.drift), 0);
    expect(rowFor(census, siteGoModLanguage).group,
        isNot(rowFor(census, siteGoModToolchain).group));
  });

  test('identical assertions collapse to one row with a file count', () {
    final census = run(<InputFile>[
      for (final d in <String>['a', 'b', 'c'])
        InputFile(path: '$d/go.mod', content: 'module $d\n\ngo 1.25.0\n'),
    ]);
    final row = rowFor(census, siteGoModLanguage);
    expect(census.rows.where((r) => r.siteCode == siteGoModLanguage).length, 1);
    expect(row.fileCount, 3);
    expect(row.occurrences.length, 3);
    expect(row.at.path, 'a/go.mod');
  });

  test('every undecided reason is reported as its own class, never guessed', () {
    const cases = <String, List<String>>{
      r'${{ matrix.node }}': <String>[siteNodeWorkflow, 'ci-expression'],
    };
    cases.forEach((value, expected) {
      final census = run(<InputFile>[
        InputFile(path: '.github/workflows/a.yml', content: '          node-version: $value\n'),
      ]);
      final row = rowFor(census, expected[0]);
      expect(row.relation, Relation.undecided);
      expect(row.undecidedReason.wire, expected[1]);
      expect(row.normalised, isEmpty, reason: 'an undecided row must not render a version');
    });

    for (final probe in <List<String>>[
      <String>['Dockerfile', 'FROM python\n', sitePythonDockerImage, 'untagged-image'],
      <String>['Dockerfile', 'FROM golang@sha256:abc\n', siteGoDockerImage, 'digest-pinned'],
      <String>['Dockerfile', 'FROM node:\${V}\n', siteNodeDockerImage, 'variable'],
      <String>['.nvmrc', 'lts/*\n', siteNodeNvmrc, 'floating-tag'],
      <String>[
        '.github/workflows/a.yml',
        '          python-version-file: .python-version\n',
        sitePythonWorkflow,
        'points-elsewhere'
      ],
      <String>['.python-version', 'pypy-7.3.16-x86\n', sitePythonVersionFile, 'unreadable'],
    ]) {
      final census = run(<InputFile>[InputFile(path: probe[0], content: probe[1])]);
      final row = rowFor(census, probe[2]);
      expect(row.relation, Relation.undecided, reason: probe[1]);
      expect(row.undecidedReason.wire, probe[3], reason: probe[1]);
      expect(row.normalised, isEmpty, reason: probe[1]);
    }
  });

  test('a repository that declares nothing is neutral, not clean', () {
    final census = run(<InputFile>[
      const InputFile(path: 'README.md', content: '# example\n'),
    ]);
    expect(census.nothingDeclared, isTrue);
    expect(census.filesRead, 0);
  });

  // The same seven documents the Go suite reads, with the same answers. The
  // two JSON readers are written in different languages against different
  // parsers, and this table is where they are held to one another: a file one
  // of them calls whole and the other calls broken is a page that says
  // something the product does not.
  group('how much of a package.json was read', () {
    const cases = <List<Object>>[
      <Object>['a whole document', '{ "engines": { "node": ">=22" } }\n', false, 1],
      <Object>[
        'a document with a byte-order mark',
        '\uFEFF{ "engines": { "node": ">=22" } }\n',
        false,
        1
      ],
      <Object>[
        'a truncated document',
        '{\n  "engines": { "node": ">=22" },\n  "dependencies": {\n',
        true,
        1
      ],
      <Object>['a trailing comma', '{\n  "engines": { "node": ">=22" },\n}\n', true, 1],
      <Object>['a document that is not JSON at all', '{ this is not json\n', true, 0],
      <Object>[
        'two documents in one file',
        '{ "engines": { "node": ">=22" } }\n{}\n',
        true,
        1
      ],
      <Object>['a document that is not an object', '[1, 2, 3]\n', false, 0],
    ];
    for (final c in cases) {
      test(c[0] as String, () {
        final got = detect(InputFile(path: 'package.json', content: c[1] as String));
        expect(got.partlyRead, c[2] as bool);
        expect(got.sites.length, c[3] as int);
      });
    }
  });

  // The README's own bundle recipe truncates a long package.json mid-object.
  // The engines range it carries before the break is a real declaration that a
  // real conflict turns on: it is reported, and the file is named as one this
  // census only read part of.
  test('a truncated package.json still reports what it read', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '20.11.1\n'),
      const InputFile(path: 'package.json', content: '{\n'
          '  "name": "example",\n'
          '  "engines": { "node": ">=22" },\n'
          '  "dependencies": {\n'
          '    "left-pad": "1.0.0",\n'),
    ]);
    final row = rowFor(census, siteNodeEngines);
    expect(row.severity, Severity.contradiction, reason: row.note);
    expect(row.occurrences.first.line, 3);
    expect(census.filesPartlyRead, <String>['package.json']);
  });

  // And when nothing at all could be read out of it, the file is still named.
  // Silence about a file this app could not parse makes a repository that
  // declares a range look like one that declares nothing.
  test('a package.json that is not JSON at all is named, not silently zero', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '20.11.1\n'),
      const InputFile(path: 'package.json', content: '{ this is not json\n'),
    ]);
    expect(census.rows.where((r) => r.siteCode == siteNodeEngines), isEmpty);
    expect(census.filesPartlyRead, <String>['package.json']);
    for (final c in census.coverage) {
      expect(c.text.contains('nothing declares a supported range'), isFalse,
          reason: 'the coverage line states as fact what the unread file might have said');
    }
  });

  test('a byte-order mark is an encoding marker, not content', () {
    final census = run(<InputFile>[
      const InputFile(
          path: 'package.json', content: '\uFEFF{ "engines": { "node": ">=22" } }\n'),
    ]);
    expect(rowFor(census, siteNodeEngines).normalised, '>= 22.0.0');
    expect(census.filesPartlyRead, isEmpty);
  });

  // The coverage line counts PLACES, not distinct values. Rows collapse by
  // value, so five workflow files carrying two values are two rows; a line that
  // counted rows while saying "sites" would tell a reader that one of two build
  // sites is inside the declared range, when four of five files are.
  test('coverage counts sites, not collapsed values', () {
    String workflow(String version) => 'jobs:\n'
        '  test:\n'
        '    steps:\n'
        '      - uses: actions/setup-node@v4\n'
        '        with:\n'
        '          node-version: $version\n';
    final files = <InputFile>[
      const InputFile(
          path: 'package.json', content: '{ "engines": { "node": ">=22" } }\n'),
      InputFile(path: '.github/workflows/legacy.yml', content: workflow('20')),
    ];
    for (final name in <String>['a', 'b', 'c', 'd']) {
      files.add(InputFile(
          path: '.github/workflows/$name.yml', content: workflow('24')));
    }
    final census = run(files);
    final node = census.coverage.first;
    expect(node.buildFactSites, 5);
    expect(node.resolved, 5);
    expect(node.inside, 4);
    expect(node.text, contains('4 of 5 build-fact sites'));
    // And the collapsed row count is deliberately NOT that number, which is the
    // whole reason this test exists.
    expect(census.rows.length, 3);
  });

  test('coverage is one line per ecosystem and names its denominator', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '22.9.0\n'),
      const InputFile(
          path: 'package.json', content: '{ "engines": { "node": ">=22" } }\n'),
      const InputFile(path: 'Dockerfile', content: 'FROM node:22.9.0-alpine\n'),
      const InputFile(
          path: 'pyproject.toml', content: '[project]\nrequires-python = ">=3.10"\n'),
    ]);
    expect(census.coverage.length, 2);
    for (final c in census.coverage) {
      expect(c.text.contains('\n'), isFalse, reason: 'the coverage line is one line');
    }
    expect(census.coverage.first.text, contains('1 of 1'));
  });

  test('every row says what it does not settle', () {
    final census = run(<InputFile>[
      const InputFile(path: '.nvmrc', content: '22.9.0\n'),
      const InputFile(path: 'go.mod', content: 'module x\n\ngo 1.25.0\n'),
    ]);
    expect(census.rows, isNotEmpty);
    for (final row in census.rows) {
      expect(row.leavesOpen.trim(), isNotEmpty, reason: row.siteCode);
      expect(row.note.trim(), isNotEmpty, reason: row.siteCode);
    }
  });

  test('a retired catalogue entry stops its rows', () {
    final retired = referenceSites
        .map((s) => s.code == siteNodeNvmrc ? s.copyWith(active: false) : s)
        .toList();
    final census = evaluate(
      <InputFile>[const InputFile(path: '.nvmrc', content: '22.9.0\n')],
      'example',
      retired,
      const CensusSettings(),
    );
    expect(census.rows, isEmpty);
    expect(census.sitesFound, 1);
    expect(census.sitesWithoutCatalogueEntry, 1);
  });
}
