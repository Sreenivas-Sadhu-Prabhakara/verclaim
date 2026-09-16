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
