import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/demo_seed.dart';
import 'package:verclaim_app/data/reference_seed.dart';
import 'package:verclaim_app/domain/detect.dart';
import 'package:verclaim_app/domain/evaluate.dart';
import 'package:verclaim_app/domain/models.dart';

/// The parity gate.
///
/// The browser demonstration carries its own copy of the catalogue, its own
/// copy of the sample repository, and its own copy of the whole census. A copy
/// that has drifted from db/seed and from backend/domain is a page that says
/// something about a repository the product does not say, which is the one
/// thing a demonstration must never do.
///
/// So this file reads the SQL that ships and holds the Dart to it: the
/// catalogue field by field, and then the census row by row, against the rows
/// the GO evaluator produced when db/seed/demo.sql was written.

/// db/seed, relative to app/, which is where `flutter test` runs.
File seedFile(String name) => File('../db/seed/$name');

/// Removes `--` comments, which are not part of any statement and which carry
/// apostrophes that would otherwise read as the start of a string.
String stripComments(String sql) {
  final out = StringBuffer();
  var i = 0;
  while (i < sql.length) {
    final c = sql[i];
    if (c == "'") {
      final read = readSqlString(sql, i);
      out.write("'${read.value.replaceAll("'", "''")}'");
      i = read.next;
      continue;
    }
    if (c == '-' && i + 1 < sql.length && sql[i + 1] == '-') {
      final nl = sql.indexOf('\n', i);
      i = nl == -1 ? sql.length : nl;
      continue;
    }
    out.write(c);
    i++;
  }
  return out.toString();
}

/// Unwraps a single-quoted SQL string starting at [start], returning the value
/// with doubled quotes collapsed, and the index after the closing quote.
({String value, int next}) readSqlString(String sql, int start) {
  final buf = StringBuffer();
  var i = start + 1;
  while (i < sql.length) {
    if (sql[i] == "'") {
      if (i + 1 < sql.length && sql[i + 1] == "'") {
        buf.write("'");
        i += 2;
        continue;
      }
      return (value: buf.toString(), next: i + 1);
    }
    buf.write(sql[i]);
    i++;
  }
  return (value: buf.toString(), next: i);
}

/// Every single-quoted string in one statement, in order.
List<String> sqlStrings(String statement) {
  final out = <String>[];
  var i = 0;
  while (i < statement.length) {
    if (statement[i] == "'") {
      final read = readSqlString(statement, i);
      out.add(read.value);
      i = read.next;
      continue;
    }
    i++;
  }
  return out;
}

/// Splits a seed file into its statements, respecting quoted strings.
List<String> sqlStatements(String sql) {
  final out = <String>[];
  final buf = StringBuffer();
  var i = 0;
  while (i < sql.length) {
    if (sql[i] == "'") {
      final read = readSqlString(sql, i);
      buf.write("'${read.value.replaceAll("'", "''")}'");
      i = read.next;
      continue;
    }
    if (sql[i] == ';') {
      out.add(buf.toString());
      buf.clear();
      i++;
      continue;
    }
    buf.write(sql[i]);
    i++;
  }
  if (buf.toString().trim().isNotEmpty) {
    out.add(buf.toString());
  }
  return out;
}

/// The whole-number arguments of a statement, in order, outside every string.
List<int> sqlIntegers(String statement) {
  final stripped = StringBuffer();
  var i = 0;
  while (i < statement.length) {
    if (statement[i] == "'") {
      final read = readSqlString(statement, i);
      stripped.write(' ');
      i = read.next;
      continue;
    }
    stripped.write(statement[i]);
    i++;
  }
  return RegExp(r'(?<![\w.])\d+')
      .allMatches(stripped.toString())
      .map((m) => int.parse(m.group(0)!))
      .toList();
}

void main() {
  group('the catalogue the demonstration carries is the one that ships', () {
    late List<List<String>> sqlSites;
    late List<int> sqlRanks;

    setUpAll(() {
      final sql = stripComments(seedFile('reference.sql').readAsStringSync());
      sqlSites = <List<String>>[];
      sqlRanks = <int>[];
      for (final statement in sqlStatements(sql)) {
        if (!statement.contains('INSERT INTO version_site')) {
          continue;
        }
        sqlSites.add(sqlStrings(statement));
        final rank = RegExp(r",\s*(\d+),\s*'seed'\)").firstMatch(statement);
        expect(rank, isNotNull, reason: 'no anchor rank in $statement');
        sqlRanks.add(int.parse(rank!.group(1)!));
      }
    });

    test('it has the same number of rows', () {
      expect(sqlSites.length, referenceSites.length);
      expect(sqlSites.length, allSiteCodes.length,
          reason: 'every detector must have a catalogue row and no row may have no detector');
    });

    test('every row matches, field by field', () {
      final byCode = <String, Site>{for (final s in referenceSites) s.code: s};
      for (var i = 0; i < sqlSites.length; i++) {
        final values = sqlSites[i];
        final code = values[0];
        final dart = byCode[code];
        expect(dart, isNotNull, reason: 'db/seed/reference.sql ships $code and the Dart copy does not');
        expect(dart!.ecosystem.wire, values[1], reason: '$code ecosystem');
        expect(dart.kind.wire, values[2], reason: '$code kind');
        expect(dart.title, values[3], reason: '$code title');
        expect(dart.locator, values[4], reason: '$code locator');
        expect(dart.leavesOpen, values[5], reason: '$code leavesOpen');
        expect(dart.anchorRank, sqlRanks[i], reason: '$code anchorRank');
        expect(dart.active, isTrue, reason: '$code ships active');
        expect(dart.source, Source.seed, reason: '$code ships as a default');
      }
    });

    test('every detector code has a row, and every row has a detector', () {
      final codes = referenceSites.map((s) => s.code).toSet();
      for (final code in allSiteCodes) {
        expect(codes.contains(code), isTrue, reason: '$code has no catalogue row');
      }
      for (final code in codes) {
        expect(allSiteCodes.contains(code), isTrue, reason: '$code has no detector');
      }
    });

    test('the settings match', () {
      final sql = stripComments(seedFile('reference.sql').readAsStringSync());
      final rows = <List<String>>[];
      final values = <int>[];
      for (final statement in sqlStatements(sql)) {
        if (!statement.contains('INSERT INTO census_setting')) {
          continue;
        }
        rows.add(sqlStrings(statement));
        values.add(int.parse(RegExp(r",\s*(\d+),\s*'seed'\)").firstMatch(statement)!.group(1)!));
      }
      expect(rows.length, referenceSettings.length);
      final byKey = <String, Setting>{for (final s in referenceSettings) s.key: s};
      for (var i = 0; i < rows.length; i++) {
        final key = rows[i][0];
        final dart = byKey[key];
        expect(dart, isNotNull, reason: 'db/seed/reference.sql ships $key and the Dart copy does not');
        expect(dart!.label, rows[i][1], reason: '$key label');
        expect(dart.unit, rows[i][2], reason: '$key unit');
        expect(dart.valueInt, values[i], reason: '$key value');
      }
    });
  });

  group('the sample census the demonstration shows is the one the Go evaluator produced', () {
    late Map<String, String> report;
    late List<Map<String, String>> storedRows;
    late Map<int, List<Occurrence>> storedOccurrences;

    setUpAll(() {
      final sql = stripComments(seedFile('demo.sql').readAsStringSync());
      storedRows = <Map<String, String>>[];
      storedOccurrences = <int, List<Occurrence>>{};
      for (final statement in sqlStatements(sql)) {
        if (statement.contains('INSERT INTO census_report')) {
          final strings = sqlStrings(statement);
          final integers = sqlIntegers(statement);
          report = <String, String>{
            'reference': strings[0],
            'title': strings[1],
            'rootLabel': strings[2],
            'takenOn': strings[3],
            'bundle': strings[4],
            // profile_id is the first integer; the five counts follow.
            'fileCount': '${integers[1]}',
            'rowCount': '${integers[2]}',
            'contradictionCount': '${integers[3]}',
            'driftCount': '${integers[4]}',
            'undecidedCount': '${integers[5]}',
          };
        } else if (statement.contains('INSERT INTO census_row')) {
          final s = sqlStrings(statement);
          final n = sqlIntegers(statement);
          storedRows.add(<String, String>{
            'rowNo': '${n[1]}',
            'siteCode': s[0],
            'ecosystem': s[1],
            'kind': s[2],
            'tool': s[3],
            'group': s[4],
            'rawValue': s[5],
            'normalised': s[6],
            'severity': '${n[2]}',
            'relation': s[7],
            'undecidedReason': s[8],
            'fileCount': '${n[3]}',
            'note': s[9],
          });
        } else if (statement.contains('INSERT INTO census_occurrence')) {
          final s = sqlStrings(statement);
          final n = sqlIntegers(statement);
          // The statement ends with `row.row_no = N`, so the row this
          // occurrence belongs to is the last whole number outside a string.
          final rowNo = n.last;
          storedOccurrences
              .putIfAbsent(rowNo, () => <Occurrence>[])
              .add(Occurrence(path: s[0], line: n[2], locator: s[1]));
        }
      }
    });

    test('the bundle in the Dart copy is the bundle in the SQL', () {
      expect(demoBundle, report['bundle']);
      expect(demoReference, report['reference']);
      expect(demoTitle, report['title']);
      expect(demoRootLabel, report['rootLabel']);
      expect(demoTakenOn, report['takenOn']);
    });

    test('the Dart evaluator produces the same rows the Go evaluator produced', () {
      final files = parseBundle(demoBundle);
      final census = evaluate(
        files,
        demoRootLabel,
        referenceSites,
        CensusSettings.from(referenceSettings),
      );

      expect(census.filesRead, int.parse(report['fileCount']!), reason: 'files read');
      expect(census.rows.length, int.parse(report['rowCount']!), reason: 'row count');
      expect(census.countAt(Severity.contradiction),
          int.parse(report['contradictionCount']!),
          reason: 'contradictions');
      expect(census.countAt(Severity.drift), int.parse(report['driftCount']!),
          reason: 'drift');
      expect(census.countAt(Severity.undecided), int.parse(report['undecidedCount']!),
          reason: 'undecided');

      expect(census.rows.length, storedRows.length);
      for (var i = 0; i < census.rows.length; i++) {
        final got = census.rows[i];
        final want = storedRows[i];
        final where = 'row ${i + 1} (${want['siteCode']})';
        expect(got.rowNo, int.parse(want['rowNo']!), reason: '$where rowNo');
        expect(got.siteCode, want['siteCode'], reason: '$where code');
        expect(got.ecosystem.wire, want['ecosystem'], reason: '$where ecosystem');
        expect(got.kind.wire, want['kind'], reason: '$where kind');
        expect(got.tool, want['tool'], reason: '$where tool');
        expect(got.group, want['group'], reason: '$where group');
        expect(got.rawValue, want['rawValue'], reason: '$where rawValue');
        expect(got.normalised, want['normalised'], reason: '$where normalised');
        expect(got.severity.level, int.parse(want['severity']!), reason: '$where severity');
        expect(got.relation.wire, want['relation'], reason: '$where relation');
        expect(got.undecidedReason.wire, want['undecidedReason'],
            reason: '$where undecided reason');
        expect(got.fileCount, int.parse(want['fileCount']!), reason: '$where file count');
        expect(got.note, want['note'], reason: '$where note');

        final wantOccurrences = storedOccurrences[got.rowNo] ?? <Occurrence>[];
        expect(got.occurrences.length, wantOccurrences.length,
            reason: '$where occurrence count');
        for (var j = 0; j < wantOccurrences.length; j++) {
          expect(got.occurrences[j], wantOccurrences[j], reason: '$where occurrence ${j + 1}');
        }
      }
    });

    test('the sample census shows every level, so the page is not a demonstration '
        'of a product that only ever agrees', () {
      final census = evaluate(
        parseBundle(demoBundle),
        demoRootLabel,
        referenceSites,
        CensusSettings.from(referenceSettings),
      );
      for (final s in allSeverities) {
        expect(census.countAt(s), greaterThan(0),
            reason: 'the sample carries no row at level ${s.level} (${s.label})');
      }
    });

    test('every sample census is marked as made up, in the data', () {
      expect(demoReference.startsWith(sampleReferencePrefix), isTrue);
    });
  });
}
